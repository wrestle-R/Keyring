package keyring

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestNpmVerification(t *testing.T) {
	old := providerClient
	defer func() { providerClient = old }()
	for _, tc := range []struct {
		code int
		want string
	}{
		{200, "Verified"}, {401, "Rejected"}, {302, ""}, {429, ""},
	} {
		providerClient = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.String() != "https://registry.npmjs.org/-/whoami" || r.Method != "GET" {
				t.Fatal("wrong verification endpoint")
			}
			return &http.Response{StatusCode: tc.code, Body: io.NopCloser(strings.NewReader(`{"username":"private","message":"fake-value"}`))}, nil
		})}
		got, _, err := checkAccount(t.Context(), "npm", fake)
		if got != tc.want || (err != nil) != (tc.want == "") {
			t.Fatal("wrong result", tc.code)
		}
		if err != nil && strings.Contains(err.Error(), "fake-value") {
			t.Fatal("leaked upstream body")
		}
	}
}

func TestRepoFiltering(t *testing.T) {
	s, p := fixture(t)
	p.answers = []string{pass, pass, fake, pass}
	if _, err := s.run(t.Context(), Action{Operation: "add", Name: "home", Provider: "GitHub"}); err != nil {
		t.Fatal(err)
	}
	old := providerClient
	defer func() { providerClient = old }()
	providerClient = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://api.github.com"+repoPath {
			t.Fatal("unexpected endpoint")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`[{"full_name":"demo/repo","other":"private"},{"full_name":"https://example.com/"}]`))}, nil
	})}
	r, err := s.repos(t.Context(), RepoQuery{Name: "home"})
	if err != nil || len(r.Names) != 1 || r.Names[0] != "demo/repo" {
		t.Fatal("repository filter failed", err)
	}
}
