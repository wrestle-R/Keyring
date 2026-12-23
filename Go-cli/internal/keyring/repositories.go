package keyring

import (
	"context"
	"errors"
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
	Name string `json:"name" jsonschema:"Exact GitHub personal access token name"`
}

func (s *service) repos(ctx context.Context, q RepoQuery) (Repos, error) {
	result := Repos{Names: []string{}}
	var rows []struct {
		Name string `json:"full_name"`
	}
	if !label.MatchString(q.Name) {
		return result, errors.New("Choose a named GitHub token.")
	}
	if !s.guard.TryLock() {
		return result, errBusy
	}
	defer s.guard.Unlock()
	state, err := s.db.load()
	if err != nil {
		return result, err
	}
	if state.revision == 0 {
		return result, errors.New("Set up a local passphrase first.")
	}
	refs, err := s.references()
	if err != nil {
		return result, err
	}
	e, found := findEntry(append(slices.Clone(state.entries), refs...), q.Name)
	if !found || !strings.EqualFold(e.Provider, "GitHub") {
		return result, errors.New("Saved GitHub key not found.")
	}
	if e.Expires != "" && e.Expires < time.Now().Format(time.DateOnly) {
		return result, errors.New("This key has expired.")
	}
	if _, ok := findEntry(refs, e.Name); ok && !e.Desktop {
		return result, errReference
	}
	if e.Status == "Rejected" {
		return result, errors.New("GitHub rejected this token. Verify it again before use.")
	}
	if e.VerifiedAccount != "" && e.Account != "" && !strings.EqualFold(e.Account, e.VerifiedAccount) {
		return result, errors.New("Account mismatch. Check the selected token.")
	}
	password, err := s.dialog.ask(ctx, "Use "+e.Name+" at api.github.com and share up to 30 repository names with the agent. Enter your passphrase to approve.")
	if err != nil {
		return result, err
	}
	records, err := state.unlock(password)
	if err != nil {
		return result, err
	}
	token, err := s.selectedToken(ctx, e, records)
	if err != nil {
		return result, err
	}
	ok, err := providerRequest(ctx, "https://api.github.com"+repoPath, token, &rows)
	if err != nil || !ok {
		return result, errProvider
	}
	for _, r := range rows {
		if repoName.MatchString(r.Name) {
			result.Names = append(result.Names, r.Name)
		}
	}
	return result, nil
}
