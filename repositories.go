package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"
)

const repoPath = "/user/repos?sort=updated&per_page=30"

var repoName = regexp.MustCompile(`^[a-zA-Z0-9-]+/[a-zA-Z0-9._-]+$`)

type Repos struct {
	Names []string `json:"names"`
}

type RepoQuery struct {
	Name string `json:"name,omitempty" jsonschema:"Saved GitHub alias. Omit to use the linked GitHub CLI account."`
}

func (s *service) repos(ctx context.Context, q RepoQuery) (Repos, error) {
	result := Repos{Names: []string{}}
	var rows []struct {
		Name string `json:"full_name"`
	}
	if q.Name == "" {
		// Use the installed CLI in its own home directory. No caller-provided arguments.
		bounded, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		cmd := exec.CommandContext(bounded, "/usr/bin/gh", "api", "--hostname", "github.com", repoPath, "--jq", "map({full_name})")
		cmd.Dir = s.home
		cmd.Env = []string{"HOME=" + s.home, "PATH=/usr/bin:/bin", "GH_PROMPT_DISABLED=1"}
		// The Linux keychain may require the user's session bus.
		for _, key := range []string{"DBUS_SESSION_BUS_ADDRESS", "XDG_RUNTIME_DIR"} {
			if val := os.Getenv(key); val != "" {
				cmd.Env = append(cmd.Env, key+"="+val)
			}
		}
		b, err := cmd.Output()
		if err != nil || json.Unmarshal(b, &rows) != nil {
			return result, errProvider
		}
	} else {
		if !s.guard.TryLock() {
			return result, errors.New("Finish the open Keyring dialog first.")
		}
		defer s.guard.Unlock()
		snap, err := s.db.load()
		if err != nil {
			return result, err
		}
		i := slices.IndexFunc(snap.entries, func(e Entry) bool {
			return strings.EqualFold(e.Name, q.Name) && strings.EqualFold(e.Provider, "GitHub")
		})
		if i < 0 || !label.MatchString(q.Name) {
			return result, errors.New("Saved GitHub key not found.")
		}
		if d := snap.entries[i].Expires; d != "" && d < time.Now().Format(time.DateOnly) {
			return result, errors.New("This key has expired.")
		}
		password, err := s.dialog.ask(ctx, "Send "+q.Name+" to api.github.com and share up to 30 repository names with the agent. Enter your passphrase to approve.")
		if err != nil {
			return result, err
		}
		records, err := snap.unlock(password)
		if err != nil {
			return result, err
		}
		ok, err := providerRequest(ctx, "https://api.github.com"+repoPath, records[i].Secret, &rows)
		if err != nil || !ok {
			return result, errProvider
		}
	}
	for _, r := range rows {
		if repoName.MatchString(r.Name) {
			result.Names = append(result.Names, r.Name)
		}
	}
	return result, nil
}
