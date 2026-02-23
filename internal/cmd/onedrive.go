package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/yaman/msmcli/internal/output"
)

const uploadChunkSize = 10 * 1024 * 1024

// OneDriveCmd groups OneDrive operations.
type OneDriveCmd struct {
	Drives OneDriveDrivesCmd `cmd:"" help:"Drive operations"`
	Drive  OneDriveDriveCmd  `cmd:"" help:"Single drive operations"`
	Item   OneDriveItemCmd   `cmd:"" help:"Drive item operations"`
}

// Drives

type OneDriveDrivesCmd struct {
	List OneDriveDrivesListCmd `cmd:"" help:"List drives for the signed-in user"`
}

type OneDriveDrivesListCmd struct {
	ListOptions ListOptions `embed:""`
}

func (c *OneDriveDrivesListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	return runGraphList(ctx, client, "/me/drives", c.ListOptions, globals)
}

// Drive

type OneDriveDriveCmd struct {
	Get OneDriveDriveGetCmd `cmd:"" help:"Get a drive by ID"`
}

type OneDriveDriveGetCmd struct {
	DriveID string `help:"Drive ID" required:""`
}

func (c *OneDriveDriveGetCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/drives/%s", url.PathEscape(c.DriveID))
	return runGraphRequestWithOptions(ctx, client, http.MethodGet, path, nil, "", nil, globals, false)
}

// Items

type OneDriveItemCmd struct {
	Get         OneDriveItemGetCmd         `cmd:"" help:"Get a drive item"`
	List        OneDriveItemListCmd        `cmd:"" help:"List child items"`
	ListRoot    OneDriveItemListRootCmd    `cmd:"" help:"List root items"`
	Upload      OneDriveItemUploadCmd      `cmd:"" help:"Upload a small file (<=250MB)"`
	UploadLarge OneDriveItemUploadLargeCmd `cmd:"" help:"Upload a large file via upload session"`
	Download    OneDriveItemDownloadCmd    `cmd:"" help:"Download a file"`
	Delete      OneDriveItemDeleteCmd      `cmd:"" help:"Delete a drive item"`
	Mkdir       OneDriveItemMkdirCmd       `cmd:"" help:"Create a folder"`
	ShareLink   OneDriveItemShareLinkCmd   `cmd:"" help:"Create a sharing link"`
	Invite      OneDriveItemInviteCmd      `cmd:"" help:"Invite users to an item"`
}

type OneDriveItemGetCmd struct {
	DriveID string `help:"Drive ID" required:""`
	ItemID  string `help:"Item ID" required:""`
	Expand  string `help:"Expand relationships"`
	Select  string `help:"Select properties (comma-separated)"`
}

func (c *OneDriveItemGetCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/drives/%s/items/%s", url.PathEscape(c.DriveID), url.PathEscape(c.ItemID))
	opts := ListOptions{Select: c.Select, Expand: c.Expand}
	updated, headers, err := applyListOptions(path, opts)
	if err != nil {
		return err
	}
	return runGraphRequestWithOptions(ctx, client, http.MethodGet, updated, nil, "", headers, globals, false)
}

type OneDriveItemListCmd struct {
	DriveID     string      `help:"Drive ID" required:""`
	ItemID      string      `help:"Parent item ID" required:""`
	ListOptions ListOptions `embed:""`
}

func (c *OneDriveItemListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/drives/%s/items/%s/children", url.PathEscape(c.DriveID), url.PathEscape(c.ItemID))
	return runGraphList(ctx, client, path, c.ListOptions, globals)
}

type OneDriveItemListRootCmd struct {
	DriveID     string      `help:"Drive ID" required:""`
	ListOptions ListOptions `embed:""`
}

func (c *OneDriveItemListRootCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/drives/%s/root/children", url.PathEscape(c.DriveID))
	return runGraphList(ctx, client, path, c.ListOptions, globals)
}

type OneDriveItemUploadCmd struct {
	DriveID  string `help:"Drive ID" required:""`
	ParentID string `help:"Parent item ID" required:""`
	Name     string `help:"File name" required:""`
	File     string `help:"Path to file" required:""`
}

func (c *OneDriveItemUploadCmd) Run(globals *Globals) error {
	info, err := os.Stat(c.File)
	if err != nil {
		return err
	}
	if info.Size() > 250*1024*1024 {
		return errors.New("file is larger than 250MB; use item upload-large")
	}
	content, err := os.ReadFile(c.File)
	if err != nil {
		return err
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	name := url.PathEscape(c.Name)
	path := fmt.Sprintf("/drives/%s/items/%s:/%s:/content", url.PathEscape(c.DriveID), url.PathEscape(c.ParentID), name)
	return runGraphRequestWithOptions(ctx, client, http.MethodPut, path, bytes.NewReader(content), "application/octet-stream", nil, globals, false)
}

type OneDriveItemUploadLargeCmd struct {
	DriveID  string `help:"Drive ID" required:""`
	ParentID string `help:"Parent item ID" required:""`
	Name     string `help:"File name" required:""`
	File     string `help:"Path to file" required:""`
}

func (c *OneDriveItemUploadLargeCmd) Run(globals *Globals) error {
	file, err := os.Open(c.File)
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if info.Size() == 0 {
		return errors.New("file is empty")
	}

	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}

	name := url.PathEscape(c.Name)
	path := fmt.Sprintf("/drives/%s/items/%s:/%s:/createUploadSession", url.PathEscape(c.DriveID), url.PathEscape(c.ParentID), name)
	body := map[string]any{
		"item": map[string]any{
			"@microsoft.graph.conflictBehavior": "rename",
			"name":                              c.Name,
		},
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	status, data, err := graphRequest(ctx, client, http.MethodPost, path, bytes.NewReader(payload), "application/json", nil)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return graphError(status, data, globals)
	}

	var session struct {
		UploadURL string `json:"uploadUrl"`
	}
	if err := json.Unmarshal(data, &session); err != nil {
		return err
	}
	if session.UploadURL == "" {
		return errors.New("upload session missing uploadUrl")
	}

	return uploadLargeFile(session.UploadURL, file, info.Size(), globals)
}

type OneDriveItemDownloadCmd struct {
	DriveID string `help:"Drive ID" required:""`
	ItemID  string `help:"Item ID" required:""`
	Out     string `help:"Output file path (defaults to stdout)"`
}

func (c *OneDriveItemDownloadCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/drives/%s/items/%s/content", url.PathEscape(c.DriveID), url.PathEscape(c.ItemID))
	headers := map[string]string{"Accept": "*/*"}
	resp, err := client.RequestWithHeaders(ctx, http.MethodGet, path, nil, "", headers)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(resp.Body)
		return graphError(resp.StatusCode, data, globals)
	}
	var out io.Writer
	if c.Out == "" {
		out = os.Stdout
	} else {
		if err := os.MkdirAll(filepath.Dir(c.Out), 0o700); err != nil {
			return err
		}
		file, err := os.Create(c.Out)
		if err != nil {
			return err
		}
		defer file.Close()
		out = file
	}
	_, err = io.Copy(out, resp.Body)
	return err
}

type OneDriveItemDeleteCmd struct {
	DriveID string `help:"Drive ID" required:""`
	ItemID  string `help:"Item ID" required:""`
}

func (c *OneDriveItemDeleteCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/drives/%s/items/%s", url.PathEscape(c.DriveID), url.PathEscape(c.ItemID))
	return runGraphRequestWithOptions(ctx, client, http.MethodDelete, path, nil, "", nil, globals, true)
}

type OneDriveItemMkdirCmd struct {
	DriveID  string `help:"Drive ID" required:""`
	ParentID string `help:"Parent item ID" required:""`
	Name     string `help:"Folder name" required:""`
}

func (c *OneDriveItemMkdirCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	body := map[string]any{
		"name":                              c.Name,
		"folder":                            map[string]any{},
		"@microsoft.graph.conflictBehavior": "rename",
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/drives/%s/items/%s/children", url.PathEscape(c.DriveID), url.PathEscape(c.ParentID))
	return runGraphRequestWithOptions(ctx, client, http.MethodPost, path, bytes.NewReader(payload), "application/json", nil, globals, false)
}

type OneDriveItemShareLinkCmd struct {
	DriveID string `help:"Drive ID" required:""`
	ItemID  string `help:"Item ID" required:""`
	Type    string `help:"Link type (view|edit|embed)" required:""`
	Scope   string `help:"Link scope (anonymous|organization)" required:""`
}

func (c *OneDriveItemShareLinkCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	body := map[string]any{
		"type":  c.Type,
		"scope": c.Scope,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/drives/%s/items/%s/createLink", url.PathEscape(c.DriveID), url.PathEscape(c.ItemID))
	return runGraphRequestWithOptions(ctx, client, http.MethodPost, path, bytes.NewReader(payload), "application/json", nil, globals, false)
}

type OneDriveItemInviteCmd struct {
	DriveID    string `help:"Drive ID" required:""`
	ItemID     string `help:"Item ID" required:""`
	Recipients string `help:"Comma-separated email addresses" required:""`
	Roles      string `help:"Comma-separated roles (read|write)" required:""`
}

func (c *OneDriveItemInviteCmd) Run(globals *Globals) error {
	recipients := strings.Split(c.Recipients, ",")
	roles := strings.Split(c.Roles, ",")
	payload := map[string]any{
		"recipients": buildRecipients(recipients),
		"roles":      compactStrings(roles),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/drives/%s/items/%s/invite", url.PathEscape(c.DriveID), url.PathEscape(c.ItemID))
	return runGraphRequestWithOptions(ctx, client, http.MethodPost, path, bytes.NewReader(data), "application/json", nil, globals, false)
}

func uploadLargeFile(uploadURL string, file *os.File, size int64, globals *Globals) error {
	client := http.DefaultClient
	var offset int64
	for offset < size {
		chunkSize := int64(uploadChunkSize)
		if size-offset < chunkSize {
			chunkSize = size - offset
		}
		section := io.NewSectionReader(file, offset, chunkSize)
		req, err := http.NewRequest(http.MethodPut, uploadURL, section)
		if err != nil {
			return err
		}
		req.ContentLength = chunkSize
		req.Header.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", offset, offset+chunkSize-1, size))
		req.Header.Set("Content-Type", "application/octet-stream")

		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return err
		}
		if resp.StatusCode == http.StatusAccepted {
			var progress struct {
				NextExpectedRanges []string `json:"nextExpectedRanges"`
			}
			if err := json.Unmarshal(data, &progress); err != nil {
				return err
			}
			if len(progress.NextExpectedRanges) > 0 {
				next := parseRangeStart(progress.NextExpectedRanges[0])
				if next == 0 && offset != 0 {
					offset += chunkSize
				} else {
					offset = next
				}
				continue
			}
			offset += chunkSize
			continue
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if len(data) > 0 {
				return output.Print(os.Stdout, globals.Output, data)
			}
			return nil
		}
		return graphError(resp.StatusCode, data, globals)
	}
	return nil
}

func parseRangeStart(rng string) int64 {
	parts := strings.Split(rng, "-")
	if len(parts) == 0 {
		return 0
	}
	val, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0
	}
	return val
}

func buildRecipients(emails []string) []map[string]string {
	result := make([]map[string]string, 0, len(emails))
	for _, email := range emails {
		trimmed := strings.TrimSpace(email)
		if trimmed == "" {
			continue
		}
		result = append(result, map[string]string{"email": trimmed})
	}
	return result
}

func compactStrings(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		result = append(result, trimmed)
	}
	return result
}

func graphError(status int, data []byte, globals *Globals) error {
	if len(data) > 0 {
		_ = output.Print(os.Stdout, globals.Output, data)
	}
	return fmt.Errorf("request failed with status %d", status)
}
