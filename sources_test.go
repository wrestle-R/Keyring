package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiscovery(t *testing.T) {
	home := t.TempDir()
	files := map[string]string{
		".npmrc":                                "//registry.npmjs.org/:_authToken=${MY_TOKEN}",
		".config/gh/hosts.yml":                  "github.com:\n    user: example\n",
		".docker/config.json":                   `{"auths":{"registry.example":{"auth":"fake-value"},"https://example.test/private/fake-value":{"auth":"fake-value"}}}`,
		".local/share/com.vercel.cli/auth.json": `{"token":"fake-value"}`,
		".expo/state.json":                      `{"auth":{"sessionSecret":"fake-value"}}`,
	}
	for name, content := range files {
		path := filepath.Join(home, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	result := linked(home)
	if len(result) != 5 {
		t.Fatal("Expected five configured CLI sources")
	}
	data, _ := json.Marshal(result)
	if strings.Contains(string(data), "fake-value") {
		t.Fatal("source discovery leaked a private field")
	}
	if _, err := npmToken(home); err == nil {
		t.Fatal("imported an environment reference")
	}
}
