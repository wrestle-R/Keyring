package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type testPrompt struct {
	answers  []string
	revealed string
}

func (p *testPrompt) ask(_ context.Context, _ string) (string, error) {
	if len(p.answers) == 0 {
		return "", errDialog
	}
	a := p.answers[0]
	p.answers = p.answers[1:]
	return a, nil
}

func (p *testPrompt) show(_ context.Context, _, value string) error { p.revealed = value; return nil }

func fixture(t *testing.T) (*service, *testPrompt) {
	t.Helper()
	root := t.TempDir()
	db, err := openVault(filepath.Join(root, "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	p := &testPrompt{}
	return &service{db: db, home: root, dialog: p}, p
}

const pass = "test-only-passphrase"
const fake = "fake-example-for-tests"

func TestImport(t *testing.T) {
	s, p := fixture(t)
	if err := os.WriteFile(filepath.Join(s.home, ".npmrc"), []byte("//registry.npmjs.org/:_authToken="+fake+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	p.answers = []string{pass, pass}
	view, err := s.run(t.Context(), Action{Operation: "import-npm", Name: "npm local"})
	if err != nil || len(view.Sources) != 1 || len(view.Entries) != 1 {
		t.Fatal("import", err)
	}
	raw, _ := json.Marshal(view)
	stored, err := os.ReadFile(filepath.Join(s.home, "data", "keyring.db"))
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range [][]byte{stored, raw} {
		if bytes.Contains(b, []byte(fake)) || bytes.Contains(b, []byte(pass)) {
			t.Fatal("plaintext leak")
		}
	}
	p.answers = []string{pass}
	if _, err := s.run(t.Context(), Action{Operation: "show", Name: "npm local"}); err != nil || p.revealed != fake {
		t.Fatal("unlock", err)
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestLifecycle(t *testing.T) {
	s, p := fixture(t)
	run := func(a Action, expect error, answers ...string) View {
		t.Helper()
		p.answers = answers
		v, err := s.run(t.Context(), a)
		if !errors.Is(err, expect) {
			t.Fatalf("%s: %v", a.Operation, err)
		}
		return v
	}
	a := Action{Operation: "add", Name: "home", Provider: "GitHub"}
	run(a, nil, pass, pass, fake)
	snap, _ := s.db.load()
	a.Operation = "delete"
	run(a, errUnlock, "incorrect")
	a.Operation = "edit"
	a.Rename = "work"
	a.Expires = "2099-02-01"
	run(a, nil, pass)
	if err := s.db.save(snap.revision, nil, pass); err != errConflict {
		t.Fatal("lost concurrent update")
	}
	old := providerClient
	defer func() { providerClient = old }()
	providerClient = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://api.github.com/user" || r.Header.Get("Authorization") != "Bearer "+fake {
			t.Fatal("incorrect request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"login":"test-user"}`))}, nil
	})}
	a = Action{Name: "work", Operation: "check"}
	if run(a, nil, pass).Entries[0].Status != "Verified" {
		t.Fatal("not verified")
	}
	a.Operation = "replace"
	if run(a, nil, pass, "another-fake").Entries[0].Checked != "" {
		t.Fatal("stale check")
	}
	a.Operation = "delete"
	if len(run(a, nil, pass).Entries) != 0 {
		t.Fatal("not removed")
	}
}
