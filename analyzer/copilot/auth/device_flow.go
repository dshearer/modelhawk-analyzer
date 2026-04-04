package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	GitHubOAuthClientID = "Iv1.b507a08c87ecfe98"
	deviceCodeURL       = "https://github.com/login/device/code"
	accessTokenURL      = "https://github.com/login/oauth/access_token"
)

type deviceCodeResponse struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

type accessTokenResponse struct {
	AccessToken      string `json:"access_token"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

// DeviceLogin runs GitHub device authorization and returns a GitHub token.
func DeviceLogin(ctx context.Context, client *http.Client, in io.Reader, out io.Writer) (string, error) {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	if out == nil {
		out = io.Discard
	}

	device, err := requestDeviceCode(ctx, client)
	if err != nil {
		return "", err
	}
	fmt.Fprintf(out, "Visit: %s\nCode: %s\n", device.VerificationURI, device.UserCode)
	fmt.Fprintln(out, "Waiting for GitHub authorization...")

	expiresAt := time.Now().Add(time.Duration(device.ExpiresIn) * time.Second)
	interval := time.Duration(device.Interval) * time.Second
	if interval < time.Second {
		interval = time.Second
	}

	for time.Now().Before(expiresAt) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}

		token, nextWait, done, err := pollForToken(ctx, client, device.DeviceCode)
		if err != nil {
			return "", err
		}
		if done {
			return token, nil
		}
		if nextWait > 0 {
			interval = nextWait
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return "", ctx.Err()
		case <-timer.C:
		}
	}

	return "", fmt.Errorf("device authorization timed out")
}

func requestDeviceCode(ctx context.Context, client *http.Client) (*deviceCodeResponse, error) {
	body := url.Values{}
	body.Set("client_id", GitHubOAuthClientID)
	body.Set("scope", "read:user")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, deviceCodeURL, strings.NewReader(body.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github device code failed: http %d", resp.StatusCode)
	}

	var payload deviceCodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	if payload.DeviceCode == "" || payload.UserCode == "" || payload.VerificationURI == "" {
		return nil, fmt.Errorf("github device code response missing fields")
	}
	return &payload, nil
}

func pollForToken(ctx context.Context, client *http.Client, deviceCode string) (token string, nextWait time.Duration, done bool, err error) {
	body := url.Values{}
	body.Set("client_id", GitHubOAuthClientID)
	body.Set("device_code", deviceCode)
	body.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, accessTokenURL, strings.NewReader(body.Encode()))
	if err != nil {
		return "", 0, false, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := client.Do(req)
	if err != nil {
		return "", 0, false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", 0, false, fmt.Errorf("github device token poll failed: http %d", resp.StatusCode)
	}

	var payload accessTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", 0, false, err
	}

	if strings.TrimSpace(payload.AccessToken) != "" {
		return payload.AccessToken, 0, true, nil
	}

	switch payload.Error {
	case "authorization_pending":
		return "", 0, false, nil
	case "slow_down":
		return "", 5 * time.Second, false, nil
	case "expired_token":
		return "", 0, false, fmt.Errorf("device code expired")
	case "access_denied":
		return "", 0, false, fmt.Errorf("device authorization denied")
	default:
		if payload.Error != "" {
			return "", 0, false, fmt.Errorf("github token poll failed: %s", payload.Error)
		}
		return "", 0, false, fmt.Errorf("github token poll returned no token")
	}
}
