package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/yaman/msmcli/internal/auth"
	"github.com/yaman/msmcli/internal/msgraph"
	"github.com/yaman/msmcli/internal/output"
)

type GraphCmd struct {
	Request GraphRequestCmd `cmd:"" help:"Make a Microsoft Graph request"`
	Get     GraphGetCmd     `cmd:"" help:"GET request"`
	Post    GraphPostCmd    `cmd:"" help:"POST request"`
	Patch   GraphPatchCmd   `cmd:"" help:"PATCH request"`
	Delete  GraphDeleteCmd  `cmd:"" help:"DELETE request"`
}

type GraphRequestCmd struct {
	Method      string `arg:"" help:"HTTP method"`
	Path        string `arg:"" help:"Graph path (e.g. /me) or full URL"`
	Body        string `help:"Request body JSON string or @file"`
	ContentType string `help:"Content-Type" default:"application/json"`
}

func (c *GraphRequestCmd) Run(globals *Globals) error {
	method := strings.ToUpper(c.Method)
	if method == "" {
		return errors.New("method is required")
	}
	return runGraphRequest(method, c.Path, c.Body, c.ContentType, globals)
}

type GraphGetCmd struct {
	Path string `arg:"" help:"Graph path (e.g. /me) or full URL"`
}

func (c *GraphGetCmd) Run(globals *Globals) error {
	return runGraphRequest(http.MethodGet, c.Path, "", "", globals)
}

type GraphPostCmd struct {
	Path string `arg:"" help:"Graph path (e.g. /me/messages) or full URL"`
	Body string `help:"Request body JSON string or @file"`
}

func (c *GraphPostCmd) Run(globals *Globals) error {
	return runGraphRequest(http.MethodPost, c.Path, c.Body, "application/json", globals)
}

type GraphPatchCmd struct {
	Path string `arg:"" help:"Graph path (e.g. /me) or full URL"`
	Body string `help:"Request body JSON string or @file"`
}

func (c *GraphPatchCmd) Run(globals *Globals) error {
	return runGraphRequest(http.MethodPatch, c.Path, c.Body, "application/json", globals)
}

type GraphDeleteCmd struct {
	Path string `arg:"" help:"Graph path (e.g. /me) or full URL"`
}

func (c *GraphDeleteCmd) Run(globals *Globals) error {
	return runGraphRequest(http.MethodDelete, c.Path, "", "", globals)
}

func runGraphRequest(method, path, body, contentType string, globals *Globals) error {
	ctx := context.Background()
	accessToken, err := auth.EnsureAccessToken(ctx, globals.Profile)
	if err != nil {
		return err
	}
	baseURL := globals.APIBase
	if baseURL == "" {
		if globals.Beta {
			baseURL = "https://graph.microsoft.com/beta"
		} else {
			baseURL = "https://graph.microsoft.com/v1.0"
		}
	}
	client := msgraph.NewClient(baseURL, accessToken)

	var bodyReader io.Reader
	if body != "" {
		if strings.HasPrefix(body, "@") {
			data, err := os.ReadFile(strings.TrimPrefix(body, "@"))
			if err != nil {
				return err
			}
			bodyReader = bytes.NewReader(data)
		} else {
			bodyReader = strings.NewReader(body)
		}
	}

	resp, err := client.Request(ctx, method, path, bodyReader, contentType)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if len(respBody) == 0 {
		fmt.Fprintf(os.Stdout, "HTTP %d\n", resp.StatusCode)
		return nil
	}

	if err := output.Print(os.Stdout, globals.Output, respBody); err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("request failed with status %d", resp.StatusCode)
	}
	return nil
}
