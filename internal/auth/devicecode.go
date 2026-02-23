package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type DeviceCodeResponse struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
	Message         string `json:"message"`
}

type TokenResponse struct {
	TokenType    string `json:"token_type"`
	Scope        string `json:"scope"`
	ExpiresIn    int    `json:"expires_in"`
	ExtExpiresIn int    `json:"ext_expires_in"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type tokenErrorResponse struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

func Login(ctx context.Context, tenant, clientID string, scopes []string, out io.Writer) (TokenSet, error) {
	scopeStr := strings.Join(scopes, " ")
	deviceCodeURL := fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/devicecode", tenant)
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("scope", scopeStr)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, deviceCodeURL, strings.NewReader(form.Encode()))
	if err != nil {
		return TokenSet{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return TokenSet{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return TokenSet{}, readTokenError(resp)
	}

	var dc DeviceCodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&dc); err != nil {
		return TokenSet{}, err
	}

	if dc.Message != "" && out != nil {
		fmt.Fprintln(out, dc.Message)
	}

	if dc.Interval <= 0 {
		dc.Interval = 5
	}

	return pollDeviceCode(ctx, tenant, clientID, dc, out)
}

func pollDeviceCode(ctx context.Context, tenant, clientID string, dc DeviceCodeResponse, out io.Writer) (TokenSet, error) {
	tokenURL := fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", tenant)
	interval := time.Duration(dc.Interval) * time.Second
	deadline := time.Now().Add(time.Duration(dc.ExpiresIn) * time.Second)

	for {
		if time.Now().After(deadline) {
			return TokenSet{}, errors.New("device code expired before authorization completed")
		}

		form := url.Values{}
		form.Set("client_id", clientID)
		form.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")
		form.Set("device_code", dc.DeviceCode)

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
		if err != nil {
			return TokenSet{}, err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return TokenSet{}, err
		}

		var tr TokenResponse
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
				resp.Body.Close()
				return TokenSet{}, err
			}
			resp.Body.Close()
			return TokenSet{
				AccessToken:  tr.AccessToken,
				RefreshToken: tr.RefreshToken,
				ExpiresAt:    time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second),
			}, nil
		}

		var terr tokenErrorResponse
		if err := json.NewDecoder(resp.Body).Decode(&terr); err != nil {
			resp.Body.Close()
			return TokenSet{}, err
		}
		resp.Body.Close()

		switch terr.Error {
		case "authorization_pending":
			// keep polling
		case "slow_down":
			interval += 5 * time.Second
		case "authorization_declined":
			return TokenSet{}, errors.New("authorization declined")
		case "expired_token":
			return TokenSet{}, errors.New("device code expired")
		default:
			return TokenSet{}, fmt.Errorf("token error: %s", terr.ErrorDescription)
		}

		select {
		case <-time.After(interval):
			continue
		case <-ctx.Done():
			return TokenSet{}, ctx.Err()
		}
	}
}

func Refresh(ctx context.Context, tenant, clientID, refreshToken string) (TokenSet, error) {
	tokenURL := fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", tenant)
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refreshToken)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return TokenSet{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return TokenSet{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return TokenSet{}, readTokenError(resp)
	}

	var tr TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return TokenSet{}, err
	}

	return TokenSet{
		AccessToken:  tr.AccessToken,
		RefreshToken: tr.RefreshToken,
		ExpiresAt:    time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second),
	}, nil
}

func readTokenError(resp *http.Response) error {
	var terr tokenErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&terr); err != nil {
		return fmt.Errorf("token request failed with status %s", resp.Status)
	}
	if terr.ErrorDescription != "" {
		return fmt.Errorf("token request failed: %s", terr.ErrorDescription)
	}
	if terr.Error != "" {
		return fmt.Errorf("token request failed: %s", terr.Error)
	}
	return fmt.Errorf("token request failed with status %s", resp.Status)
}
