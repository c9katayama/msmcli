package auth

import (
	"context"
	"errors"
	"time"

	"github.com/yaman/msmcli/internal/config"
)

const (
	DefaultTenant = "organizations"
)

var DefaultScopes = []string{"openid", "profile", "offline_access", "User.Read"}

func EnsureAccessToken(ctx context.Context, profileName string) (string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", err
	}
	if profileName == "" {
		profileName = cfg.CurrentProfile
	}
	profile, ok := cfg.Profiles[profileName]
	if !ok {
		return "", errors.New("profile not found; run auth login")
	}

	tokens, ok, err := LoadTokens(profileName)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", errors.New("no cached token; run auth login")
	}

	if time.Until(tokens.ExpiresAt) > 2*time.Minute {
		return tokens.AccessToken, nil
	}

	refreshed, err := Refresh(ctx, profile.TenantID, profile.ClientID, tokens.RefreshToken)
	if err != nil {
		return "", err
	}
	if err := SaveTokens(profileName, refreshed); err != nil {
		return "", err
	}
	return refreshed.AccessToken, nil
}
