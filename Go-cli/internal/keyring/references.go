package keyring

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Local opt-in references to individual GitHub PATs in Secret Service.
// Service selectors are private to this process and never accepted from MCP.
type reference struct {
	Name     string `json:"name"`
	Account  string `json:"account"`
	Purpose  string `json:"purpose"`
	Saved    string `json:"saved"`
	Issued   string `json:"issued,omitempty"`
	Expires  string `json:"expires,omitempty"`
	Service  string `json:"service"`
	Selector string `json:"selector,omitempty"`
}

var errReference = errors.New("Check your local desktop.json token references.")
var safeAccount = regexp.MustCompile(`^[A-Za-z0-9][a-zA-Z0-9._-]{0,63}$`)

func (s *service) readReferences() ([]reference, error) {
	path := filepath.Join(s.dir, "desktop.json")
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 65536 {
		return nil, errReference
	}
	data, err := os.ReadFile(path)
	var refs []reference
	if err != nil || json.Unmarshal(data, &refs) != nil {
		return nil, errReference
	}
	names := map[string]bool{}
	for _, ref := range refs {
		_, dateErr := time.Parse(time.RFC3339, ref.Saved)
		key := strings.ToLower(ref.Name)
		if dateErr != nil || names[key] || !label.MatchString(ref.Name) || !safeAccount.MatchString(ref.Account) || !validDate(ref.Issued) || !validDate(ref.Expires) || len(ref.Purpose) > 200 ||
			(ref.Service != "github.com" && ref.Service != "github") || (ref.Selector != "" && !label.MatchString(ref.Selector)) {
			return nil, errReference
		}
		names[key] = true
	}
	return refs, nil
}

func (r reference) key() string {
	b, _ := json.Marshal(r)
	return string(b)
}

func (s *service) references() ([]Entry, error) {
	refs, err := s.readReferences()
	if err != nil {
		return nil, err
	}
	entries := []Entry{}
	for _, r := range refs {
		e := Entry{Name: r.Name, Provider: "GitHub", Desktop: true, Account: r.Account, Purpose: r.Purpose, Saved: r.Saved, Issued: r.Issued, Expires: r.Expires}
		err = s.db.QueryRow("SELECT status,login,checked FROM desktop_checks WHERE ref=?", r.key()).Scan(&e.Status, &e.VerifiedAccount, &e.Checked)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, errStorage
		}
		entries = append(entries, e)
	}
	return entries, nil
}

func findEntry(entries []Entry, name string) (Entry, bool) {
	for _, e := range entries {
		if strings.EqualFold(e.Name, name) {
			return e, true
		}
	}
	return Entry{}, false
}

func (s *service) matchRef(e Entry) (reference, error) {
	refs, err := s.readReferences()
	if err != nil {
		return reference{}, err
	}
	for _, r := range refs {
		if r.Name == e.Name && r.Account == e.Account && r.Saved == e.Saved {
			return r, nil
		}
	}
	return reference{}, errReference
}

// Call only after the native passphrase dialog and authenticated unlock.
// Desktop values may only travel to a fixed GitHub endpoint.
func (s *service) selectedToken(ctx context.Context, e Entry, records []Record) (string, error) {
	if !e.Desktop {
		for _, r := range records {
			if r.Entry == e {
				return r.Secret, nil
			}
		}
		return "", errConflict
	}
	ref, err := s.matchRef(e)
	if err != nil {
		return "", err
	}
	args := []string{"lookup", "service", ref.Service, "account", ref.Account}
	if ref.Selector != "" {
		args = append(args, "purpose", ref.Selector)
	}
	output, err := exec.CommandContext(ctx, "/usr/bin/secret-tool", args...).Output()
	defer clear(output)
	token := strings.TrimSuffix(string(output), "\n")
	if err != nil || !(strings.HasPrefix(token, "ghp_") || strings.HasPrefix(token, "github_pat_")) {
		return "", errors.New("The selected desktop item is unavailable or is not a GitHub personal access token.")
	}
	return token, nil
}

func (s *service) checkDesktop(ctx context.Context, e Entry, state snapshot) (View, error) {
	if state.revision == 0 {
		return View{}, errors.New("Set up a local passphrase first.")
	}
	pass, err := s.dialog.ask(ctx, "Verify "+e.Name+" ("+e.Account+") at api.github.com. Enter your local passphrase to approve.")
	if err != nil {
		return View{}, err
	}
	if _, err := state.unlock(pass); err != nil {
		return View{}, err
	}
	token, err := s.selectedToken(ctx, e, nil)
	if err != nil {
		return View{}, err
	}
	status, login, err := checkAccount(ctx, "GitHub", token)
	if err != nil {
		return View{}, err
	}
	ref, err := s.matchRef(e)
	if err != nil {
		return View{}, err
	}
	if _, err = s.db.Exec("INSERT OR REPLACE INTO desktop_checks(ref,status,login,checked) VALUES(?,?,?,?)", ref.key(), status, login, time.Now().UTC().Format(time.RFC3339)); err != nil {
		return View{}, errStorage
	}
	v, err := s.view()
	v.Message = e.Name + " · " + status
	return v, err
}

// Version 0.1 didn't record the origin of npm entries. Retain them for
// local recovery without advertising possible CLI sessions as personal tokens.
func isLegacy(e Entry) bool { return strings.EqualFold(e.Provider, "npm") && e.Saved == "" }

func (s *service) legacy() (View, error) {
	state, err := s.db.load()
	return View{Entries: slices.DeleteFunc(state.entries, func(e Entry) bool { return !isLegacy(e) }), Initialized: state.revision > 0}, err
}
