package keyring

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

var providerClient = &http.Client{
	Timeout:       12 * time.Second,
	Transport:     &http.Transport{DisableKeepAlives: true},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}
var errProvider = errors.New("Provider unavailable. Check your network, permissions or rate limit.")

// Only fixed endpoints. Never forward raw API errors, headers or response bodies.
func providerRequest(ctx context.Context, endpoint, token string, dest any) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if err != nil {
		return false, errProvider
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := providerClient.Do(req)
	if err != nil {
		return false, errProvider
	}
	defer resp.Body.Close()
	if resp.StatusCode == 401 {
		return false, nil
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(dest) != nil {
		return false, errProvider
	}
	return true, nil
}

func checkAccount(ctx context.Context, provider, token string) (string, string, error) {
	var data struct {
		Login    string `json:"login"`
		Username string `json:"username"`
	}
	endpoint := "https://api.github.com/user"
	npm := strings.EqualFold(provider, "npm")
	if npm {
		endpoint = "https://registry.npmjs.org/-/whoami"
	} else if !strings.EqualFold(provider, "GitHub") {
		return "", "", errProvider
	}
	ok, err := providerRequest(ctx, endpoint, token, &data)
	if err != nil {
		return "", "", err
	}
	if !ok {
		return "Rejected", "", nil
	}
	if (npm && data.Username == "") || (!npm && data.Login == "") {
		return "", "", errProvider
	}
	login := data.Login
	if npm {
		login = data.Username
	}
	if !safeAccount.MatchString(login) || strings.Contains(login, token) {
		return "", "", errProvider
	}
	return "Verified", login, nil
}
