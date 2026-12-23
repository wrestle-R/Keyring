package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Restrict discovery to explicit CLI locations. No project files, shell history,
// browser data, chat logs, arbitrary URLs or credential helper commands.
func localFile(home, rel string) []byte {
	p := filepath.Join(home, rel)
	info, err := os.Lstat(p)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return nil
	}
	b, _ := os.ReadFile(p)
	return b
}

func npmToken(home string) (string, error) {
	raw := localFile(home, ".npmrc")
	defer clear(raw)
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	token := ""
	for scanner.Scan() {
		k, v, ok := strings.Cut(scanner.Text(), "=")
		if ok && strings.TrimSpace(k) == "//registry.npmjs.org/:_authToken" {
			token = strings.Trim(strings.TrimSpace(v), "\"'")
		}
	}
	if scanner.Err() != nil || token == "" || strings.ContainsAny(token, "$ \r\n\t") {
		return "", errors.New("No literal npm registry token available.")
	}
	return token, nil
}

var registryName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9.-]{0,99}(:[0-9]{1,5})?$`)

func linked(home string) []Entry {
	result := []Entry{}
	add := func(name, provider, source string) {
		result = append(result, Entry{Name: name, Provider: provider, Source: source, Status: "Linked"})
	}
	hosts := localFile(home, ".config/gh/hosts.yml")
	if bytes.HasPrefix(hosts, []byte("github.com:")) || bytes.Contains(hosts, []byte("\ngithub.com:")) {
		add("GitHub CLI", "GitHub", "gh")
	}
	clear(hosts)
	if _, err := npmToken(home); err == nil {
		add("npm registry", "npm", "npm")
	}
	data := localFile(home, ".local/share/com.vercel.cli/auth.json")
	var auth struct {
		Token json.RawMessage `json:"token"`
	}
	if json.Unmarshal(data, &auth) == nil && len(auth.Token) > 2 && string(auth.Token) != "null" {
		add("Vercel CLI", "Vercel", "vercel")
	}
	clear(data)
	data = localFile(home, ".expo/state.json")
	var expo struct {
		Auth struct{ SessionSecret string }
	}
	if json.Unmarshal(data, &expo) == nil && expo.Auth.SessionSecret != "" {
		add("Expo CLI", "Expo", "expo")
	}
	clear(data)
	data = localFile(home, ".docker/config.json")
	var docker struct {
		Auths map[string]json.RawMessage `json:"auths"`
	}
	if json.Unmarshal(data, &docker) == nil {
		names := []string{}
		for host := range docker.Auths {
			if host == "https://index.docker.io/v1/" {
				host = "Docker Hub"
			}
			if host != "Docker Hub" && !registryName.MatchString(host) {
				host = "Docker registry"
			}
			names = append(names, host)
		}
		slices.Sort(names)
		for _, host := range names {
			add(host, "Docker", "docker")
		}
	}
	clear(data)
	return result
}
