package main

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

type service struct {
	db     *vault
	home   string
	dialog desktop
	guard  sync.Mutex
}

type View struct {
	Initialized bool    `json:"initialized"`
	Entries     []Entry `json:"entries"`
	Sources     []Entry `json:"sources"`
	Message     string  `json:"message,omitempty"`
}

type Action struct {
	Operation string `json:"operation" jsonschema:"setup, add, edit, replace, delete, show, check or import-npm"`
	Name      string `json:"name,omitempty" jsonschema:"Public credential alias only. Never pass a secret."`
	Provider  string `json:"provider,omitempty" jsonschema:"Provider name for add. GitHub and npm support account checks."`
	Expires   string `json:"expires,omitempty" jsonschema:"YYYY-MM-DD or empty for no expiry when adding or editing"`
	Rename    string `json:"rename,omitempty" jsonschema:"Optional new alias when editing"`
}

var label = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9 _.-]{0,63}$`)
var errInput = errors.New("Use a short public name or provider with letters, numbers, spaces, dots, dashes or underscores.")

func validDate(date string) bool {
	if date == "" {
		return true
	}
	_, err := time.Parse(time.DateOnly, date)
	return err == nil
}

func (s *service) view() (View, error) {
	state, err := s.db.load()
	if err != nil {
		return View{}, err
	}
	return View{Initialized: state.revision > 0, Entries: state.entries, Sources: linked(s.home)}, nil
}

func (s *service) run(ctx context.Context, a Action) (View, error) {
	if !s.guard.TryLock() {
		return View{}, errors.New("Finish the open Keyring dialog first.")
	}
	defer s.guard.Unlock()
	state, err := s.db.load()
	if err != nil {
		return View{}, err
	}
	a.Name = strings.TrimSpace(a.Name)
	a.Provider = strings.TrimSpace(a.Provider)
	a.Rename = strings.TrimSpace(a.Rename)
	if a.Operation == "import-npm" {
		a.Provider = "npm"
	}
	if a.Operation != "setup" && !label.MatchString(a.Name) {
		return View{}, errInput
	}
	if a.Rename != "" && !label.MatchString(a.Rename) {
		return View{}, errInput
	}
	if !validDate(a.Expires) {
		return View{}, errors.New("Choose a valid expiration date.")
	}
	i := slices.IndexFunc(state.entries, func(e Entry) bool { return strings.EqualFold(e.Name, a.Name) })
	action := ""
	msg := ""
	switch a.Operation {
	case "setup":
		if state.revision != 0 {
			return View{}, errors.New("Keyring is already initialized.")
		}
		msg = "Vault ready."
	case "add", "import-npm":
		if !label.MatchString(a.Provider) {
			return View{}, errInput
		}
		if i >= 0 {
			return View{}, errors.New("That name is in use. Choose another or replace the existing token.")
		}
		action = "Add " + a.Name + " (" + a.Provider + ")"
		if a.Operation == "import-npm" {
			action = "Copy the local npm registry token into " + a.Name
		}
		msg = "Credential saved."
	case "replace", "edit", "delete", "show", "check":
		if i < 0 {
			return View{}, errors.New("Credential not found. Refresh and try again.")
		}
		e := state.entries[i]
		if !label.MatchString(e.Name) || !label.MatchString(e.Provider) {
			return View{}, errStorage
		}
		action = map[string]string{"replace": "Replace token for", "edit": "Edit", "delete": "Permanently remove local copy of", "show": "Reveal on this desktop", "check": "Send token to api.github.com to verify"}[a.Operation] + " " + e.Name + " (" + e.Provider + ")"
		if a.Operation == "check" {
			if strings.EqualFold(e.Provider, "npm") {
				action = "Send token to registry.npmjs.org to verify " + e.Name + " (npm)"
			} else if !strings.EqualFold(e.Provider, "GitHub") {
				return View{}, errors.New("Verification supports GitHub and npm.")
			}
			if e.Expires != "" && e.Expires < time.Now().Format(time.DateOnly) {
				return View{}, errors.New("This credential has expired.")
			}
		}
		if a.Operation == "edit" {
			if a.Rename == "" {
				a.Rename = e.Name
			}
			for j, other := range state.entries {
				if i != j && strings.EqualFold(a.Rename, other.Name) {
					return View{}, errors.New("That name is already in use.")
				}
			}
			action += " to " + a.Rename + " (expiry " + expiryLabel(a.Expires) + ")"
		}
	default:
		return View{}, errors.New("Unknown Keyring operation.")
	}
	var pass string
	if state.revision == 0 {
		pass, err = newPassword(ctx, s.dialog, action)
	} else {
		pass, err = s.dialog.ask(ctx, fmt.Sprintf("%s\nEnter your local vault passphrase to approve.", action))
	}
	if err != nil {
		return View{}, err
	}
	records, err := state.unlock(pass)
	if err != nil {
		return View{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	switch a.Operation {
	case "add", "replace", "import-npm":
		var token string
		if a.Operation == "import-npm" {
			token, err = npmToken(s.home)
		} else {
			token, err = s.dialog.ask(ctx, "Enter the new token for "+a.Name+". Only paste the token here.")
		}
		if err != nil {
			return View{}, err
		}
		if token == "" || len(token) > 16384 || strings.ContainsAny(token, " \n\r\t\x00") || token == pass {
			return View{}, errors.New("Enter a nonempty token without whitespace, different from the passphrase.")
		}
		for _, r := range records {
			if r.Secret == token {
				return View{}, errors.New("This token is already saved.")
			}
		}
		if i < 0 {
			records = append(records, Record{Entry: Entry{Name: a.Name, Provider: a.Provider, Expires: a.Expires, Updated: now}, Secret: token})
		} else {
			r := &records[i]
			r.Secret = token
			r.Checked = ""
			r.Status = ""
			r.Updated = now
			msg = "Token replaced. Check the expiry date."
		}
	case "show":
		if err = s.dialog.show(ctx, records[i].Name, records[i].Secret); err != nil {
			return View{}, err
		}
		return s.view()
	case "check":
		status, err := checkAccount(ctx, records[i].Provider, records[i].Secret)
		if err != nil {
			return View{}, err
		}
		records[i].Status = status
		records[i].Checked = now
		msg = records[i].Provider + " authentication: " + status
	case "edit":
		records[i].Name = a.Rename
		records[i].Expires = a.Expires
		records[i].Updated = now
		msg = "Details updated."
	case "delete":
		records = slices.Delete(records, i, i+1)
		msg = "Local copy removed. The provider token remains active."
	}
	if err := ctx.Err(); err != nil {
		return View{}, err
	}
	if err = s.db.save(state.revision, records, pass); err != nil {
		return View{}, err
	}
	v, err := s.view()
	v.Message = msg
	return v, err
}

func expiryLabel(date string) string {
	if date == "" {
		return "Never"
	}
	return date
}
