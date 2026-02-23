package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/yaman/msmcli/internal/auth"
	"github.com/yaman/msmcli/internal/config"
	"github.com/yaman/msmcli/internal/output"
)

type AuthCmd struct {
	Login    AuthLoginCmd    `cmd:"" help:"Login via device code"`
	Status   AuthStatusCmd   `cmd:"" help:"Show current authentication status"`
	Logout   AuthLogoutCmd   `cmd:"" help:"Remove cached tokens"`
	Profiles AuthProfilesCmd `cmd:"" help:"List configured profiles"`
}

type AuthLoginCmd struct {
	Tenant   string   `help:"Tenant ID, domain, or 'organizations'" default:"organizations"`
	ClientID string   `help:"Entra app (client) ID" required:""`
	Scope    []string `help:"OAuth scopes (repeatable)" name:"scope"`
	Profile  string   `help:"Profile name to save" name:"save-profile"`
}

func (c *AuthLoginCmd) Run(globals *Globals) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	profileName := pickProfileName(c.Profile, globals.Profile, cfg.CurrentProfile)
	if profileName == "" {
		profileName = config.DefaultProfileName
	}

	scopes := normalizeScopes(c.Scope)
	ctx := context.Background()
	tokens, err := auth.Login(ctx, c.Tenant, c.ClientID, scopes, os.Stdout)
	if err != nil {
		return err
	}

	cfg.Profiles[profileName] = config.Profile{
		TenantID: c.Tenant,
		ClientID: c.ClientID,
		Scopes:   scopes,
	}
	cfg.CurrentProfile = profileName
	if err := config.Save(cfg); err != nil {
		return err
	}
	if err := auth.SaveTokens(profileName, tokens); err != nil {
		return err
	}

	fmt.Fprintf(os.Stdout, "Saved profile '%s'. Token expires at %s.\n", profileName, tokens.ExpiresAt.Format(time.RFC3339))
	return nil
}

type AuthStatusCmd struct{}

func (c *AuthStatusCmd) Run(globals *Globals) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	profileName := pickProfileName("", globals.Profile, cfg.CurrentProfile)
	if profileName == "" {
		profileName = config.DefaultProfileName
	}
	profile, ok := cfg.Profiles[profileName]
	if !ok {
		return errors.New("profile not found")
	}
	result := map[string]any{
		"profile": profileName,
		"tenant":  profile.TenantID,
		"client":  profile.ClientID,
		"scopes":  profile.Scopes,
	}
	if tokens, ok, err := auth.LoadTokens(profileName); err == nil && ok {
		result["token_expires_at"] = tokens.ExpiresAt.Format(time.RFC3339)
	}

	data, _ := jsonMarshal(result)
	return output.Print(os.Stdout, globals.Output, data)
}

type AuthLogoutCmd struct {
}

func (c *AuthLogoutCmd) Run(globals *Globals) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	profileName := pickProfileName("", globals.Profile, cfg.CurrentProfile)
	if profileName == "" {
		profileName = config.DefaultProfileName
	}
	if err := auth.DeleteTokens(profileName); err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "Deleted tokens for profile '%s'.\n", profileName)
	return nil
}

type AuthProfilesCmd struct{}

func (c *AuthProfilesCmd) Run(globals *Globals) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	profiles := []map[string]string{}
	for name, profile := range cfg.Profiles {
		profiles = append(profiles, map[string]string{
			"name":   name,
			"tenant": profile.TenantID,
			"client": profile.ClientID,
		})
	}
	result := map[string]any{
		"current":  cfg.CurrentProfile,
		"profiles": profiles,
	}
	data, _ := jsonMarshal(result)
	return output.Print(os.Stdout, globals.Output, data)
}

func pickProfileName(explicit string, global string, current string) string {
	if explicit != "" {
		return explicit
	}
	if global != "" {
		return global
	}
	return current
}

func normalizeScopes(scopes []string) []string {
	if len(scopes) == 0 {
		return auth.DefaultScopes
	}
	set := map[string]bool{}
	for _, scope := range scopes {
		for _, part := range strings.Fields(scope) {
			set[part] = true
		}
	}
	set["offline_access"] = true
	set["openid"] = true
	set["profile"] = true
	result := make([]string, 0, len(set))
	for scope := range set {
		result = append(result, scope)
	}
	return result
}

func jsonMarshal(v any) ([]byte, error) {
	return outputJSONMarshal(v)
}
