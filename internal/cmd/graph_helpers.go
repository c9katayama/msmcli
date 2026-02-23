package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/yaman/msmcli/internal/auth"
	"github.com/yaman/msmcli/internal/msgraph"
	"github.com/yaman/msmcli/internal/output"
)

type ListOptions struct {
	Top    int    `help:"Max items to return"`
	Select string `help:"Select properties (comma-separated)"`
	Filter string `help:"OData filter"`
	Search string `help:"Search query"`
	Expand string `help:"Expand relationships"`
	All    bool   `help:"Follow @odata.nextLink to fetch all pages"`
}

func graphClientFromGlobals(ctx context.Context, globals *Globals) (*msgraph.Client, error) {
	accessToken, err := auth.EnsureAccessToken(ctx, globals.Profile)
	if err != nil {
		return nil, err
	}
	baseURL := globals.APIBase
	if baseURL == "" {
		if globals.Beta {
			baseURL = "https://graph.microsoft.com/beta"
		} else {
			baseURL = "https://graph.microsoft.com/v1.0"
		}
	}
	return msgraph.NewClient(baseURL, accessToken), nil
}

func readBodyFlag(body string) ([]byte, error) {
	if body == "" {
		return nil, nil
	}
	if strings.HasPrefix(body, "@") {
		return os.ReadFile(strings.TrimPrefix(body, "@"))
	}
	return []byte(body), nil
}

func addQueryParams(path string, values url.Values) (string, error) {
	if len(values) == 0 {
		return path, nil
	}
	u, err := url.Parse(path)
	if err != nil {
		return "", err
	}
	q := u.Query()
	for key, vals := range values {
		for _, val := range vals {
			q.Add(key, val)
		}
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func applyListOptions(path string, opts ListOptions) (string, map[string]string, error) {
	values := url.Values{}
	if opts.Top > 0 {
		values.Set("$top", fmt.Sprintf("%d", opts.Top))
	}
	if opts.Select != "" {
		values.Set("$select", opts.Select)
	}
	if opts.Filter != "" {
		values.Set("$filter", opts.Filter)
	}
	if opts.Search != "" {
		values.Set("$search", fmt.Sprintf("\"%s\"", opts.Search))
	}
	if opts.Expand != "" {
		values.Set("$expand", opts.Expand)
	}

	updatedPath, err := addQueryParams(path, values)
	if err != nil {
		return "", nil, err
	}
	headers := map[string]string{}
	if opts.Search != "" {
		headers["ConsistencyLevel"] = "eventual"
	}
	return updatedPath, headers, nil
}

func graphRequest(ctx context.Context, client *msgraph.Client, method, path string, body io.Reader, contentType string, headers map[string]string) (int, []byte, error) {
	resp, err := client.RequestWithHeaders(ctx, method, path, body, contentType, headers)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, data, nil
}

func runGraphRequestWithOptions(ctx context.Context, client *msgraph.Client, method, path string, body io.Reader, contentType string, headers map[string]string, globals *Globals, allowEmpty bool) error {
	status, data, err := graphRequest(ctx, client, method, path, body, contentType, headers)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		if allowEmpty {
			return nil
		}
		return fmt.Errorf("request failed with status %d", status)
	}
	if err := output.Print(os.Stdout, globals.Output, data); err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("request failed with status %d", status)
	}
	return nil
}

func runGraphList(ctx context.Context, client *msgraph.Client, path string, opts ListOptions, globals *Globals) error {
	return runGraphListWithHeaders(ctx, client, path, opts, nil, globals)
}

func runGraphListWithHeaders(ctx context.Context, client *msgraph.Client, path string, opts ListOptions, extraHeaders map[string]string, globals *Globals) error {
	updatedPath, headers, err := applyListOptions(path, opts)
	if err != nil {
		return err
	}
	headers = mergeHeaders(headers, extraHeaders)
	if !opts.All {
		return runGraphRequestWithOptions(ctx, client, "GET", updatedPath, nil, "", headers, globals, false)
	}
	items := make([]any, 0)
	nextPath := updatedPath
	for {
		status, data, err := graphRequest(ctx, client, "GET", nextPath, nil, "", headers)
		if err != nil {
			return err
		}
		if status < 200 || status >= 300 {
			if len(data) == 0 {
				return fmt.Errorf("request failed with status %d", status)
			}
			if err := output.Print(os.Stdout, globals.Output, data); err != nil {
				return err
			}
			return fmt.Errorf("request failed with status %d", status)
		}
		if len(data) == 0 {
			return errors.New("empty response while paging")
		}
		var payload map[string]any
		if err := json.Unmarshal(data, &payload); err != nil {
			return err
		}
		value, ok := payload["value"].([]any)
		if !ok {
			return errors.New("response missing 'value' array for paging")
		}
		items = append(items, value...)
		nextLink, _ := payload["@odata.nextLink"].(string)
		if nextLink == "" {
			break
		}
		nextPath = nextLink
	}

	result := map[string]any{"value": items}
	combined, err := json.Marshal(result)
	if err != nil {
		return err
	}
	return output.Print(os.Stdout, globals.Output, combined)
}

func mergeHeaders(base map[string]string, extra map[string]string) map[string]string {
	if base == nil && extra == nil {
		return nil
	}
	if base == nil {
		base = map[string]string{}
	}
	for key, value := range extra {
		base[key] = value
	}
	return base
}

func jsonFromFields(fields string) ([]byte, error) {
	data, err := readBodyFlag(fields)
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, errors.New("fields cannot be empty")
	}
	return data, nil
}
