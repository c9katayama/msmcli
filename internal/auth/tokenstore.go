package auth

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/yaman/msmcli/internal/config"
)

type TokenSet struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type tokenFile struct {
	Tokens map[string]TokenSet `json:"tokens"`
}

func tokenPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "msmcli", "tokens.json"), nil
}

func loadTokenFile() (tokenFile, error) {
	path, err := tokenPath()
	if err != nil {
		return tokenFile{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return tokenFile{Tokens: map[string]TokenSet{}}, nil
		}
		return tokenFile{}, err
	}
	var tf tokenFile
	if err := json.Unmarshal(data, &tf); err != nil {
		return tokenFile{}, err
	}
	if tf.Tokens == nil {
		tf.Tokens = map[string]TokenSet{}
	}
	return tf, nil
}

func saveTokenFile(tf tokenFile) error {
	if _, err := config.EnsureDir(); err != nil {
		return err
	}
	path, err := tokenPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(tf, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func LoadTokens(profile string) (TokenSet, bool, error) {
	tf, err := loadTokenFile()
	if err != nil {
		return TokenSet{}, false, err
	}
	tokens, ok := tf.Tokens[profile]
	return tokens, ok, nil
}

func SaveTokens(profile string, tokens TokenSet) error {
	tf, err := loadTokenFile()
	if err != nil {
		return err
	}
	tf.Tokens[profile] = tokens
	return saveTokenFile(tf)
}

func DeleteTokens(profile string) error {
	tf, err := loadTokenFile()
	if err != nil {
		return err
	}
	delete(tf.Tokens, profile)
	return saveTokenFile(tf)
}
