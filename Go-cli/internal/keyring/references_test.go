package keyring

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDesktopInventoryDoesNotReadCLIOrNeedUnlock(t *testing.T) {
	s, p := fixture(t)
	for _, file := range []string{".docker/config.json", ".npmrc", ".config/gh/hosts.yml"} {
		path := filepath.Join(s.dir, file)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("ignored"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	ref := reference{Name: "Release", Account: "example", Saved: "2026-10-01T12:00:00Z", Service: "github.com", Selector: "private-selector"}
	path := filepath.Join(s.dir, "desktop.json")
	raw, _ := json.Marshal([]reference{ref})
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.db.save(0, []Record{{Entry: Entry{Name: "old", Provider: "npm", Updated: "2026-09-01"}, Secret: fake}}, pass); err != nil {
		t.Fatal(err)
	}
	view, err := s.view()
	if err != nil || len(view.Entries) != 1 || view.Entries[0].TokenType != "PAT" || !view.Entries[0].Desktop || view.Entries[0].Issued != "" || view.Entries[0].VerifiedAccount != "" {
		t.Fatal("unexpected inventory", err)
	}
	public, _ := json.Marshal(view)
	if strings.Contains(string(public), "private-selector") || strings.Contains(string(public), fake) {
		t.Fatal("private fields in dashboard")
	}
	old, err := s.legacy()
	if err != nil || len(old.Entries) != 1 {
		t.Fatal("old copy lost")
	}
	if _, err := s.repos(t.Context(), RepoQuery{}); err == nil {
		t.Fatal("accepted unnamed token")
	}
	p.answers = []string{"wrong"}
	if _, err := s.run(t.Context(), Action{Operation: "check", Name: "Release"}); err != errUnlock {
		t.Fatal("expected passphrase check", err)
	}
	if _, err := s.run(t.Context(), Action{Operation: "show", Name: "Release"}); err == nil || p.revealed != "" {
		t.Fatal("desktop secret exposed")
	}
	if _, err := s.db.Exec("INSERT INTO desktop_checks VALUES(?,?,?,?)", ref.key(), "Verified", "real-login", "2026-10-03T12:00:00Z"); err != nil {
		t.Fatal(err)
	}
	view, err = s.view()
	if err != nil || view.Entries[0].VerifiedAccount != "real-login" || view.Entries[0].Account != "example" {
		t.Fatal("identity evidence lost")
	}
}
func TestTokenDatesAndOwner(t *testing.T) {
	s, p := fixture(t)
	issued := "2026-09-12"
	kind := "API key"
	handle := "example"
	p.answers = []string{pass, pass, fake}
	v, err := s.run(t.Context(), Action{Name: "test", Provider: "GitHub", Account: &handle, Issued: &issued, TokenType: &kind, Operation: "add"})
	if err != nil || v.Entries[0].Saved == "" || v.Entries[0].Issued != issued || v.Entries[0].VerifiedAccount != "" {
		t.Fatal("incorrect metadata", err)
	}
	p.answers = []string{pass}
	edited, err := s.run(t.Context(), Action{Name: "test", Operation: "edit", Rename: "test two"})
	if err != nil || edited.Entries[0].Saved != v.Entries[0].Saved || edited.Entries[0].TokenType != kind {
		t.Fatal("metadata lost", err)
	}
	p.answers = []string{pass, "second-fake"}
	replaced, err := s.run(t.Context(), Action{Name: "test two", Operation: "replace"})
	if err != nil || replaced.Entries[0].Issued != "" || replaced.Entries[0].Account != "" || replaced.Entries[0].TokenType != "" {
		t.Fatal("leaked prior identity", err)
	}
}
