package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// SharePointCmd groups SharePoint operations.
type SharePointCmd struct {
	Site  SharePointSiteCmd  `cmd:"" help:"Site operations"`
	List  SharePointListCmd  `cmd:"" help:"List operations"`
	Drive SharePointDriveCmd `cmd:"" help:"Document library operations"`
}

// Sites

type SharePointSiteCmd struct {
	Get          SharePointSiteGetCmd          `cmd:"" help:"Get site by ID"`
	GetByPath    SharePointSiteGetByPathCmd    `cmd:"" help:"Get site by hostname and path"`
	ListSubsites SharePointSiteListSubsitesCmd `cmd:"" help:"List subsites"`
}

type SharePointSiteGetCmd struct {
	SiteID string `help:"Site ID" required:""`
	Select string `help:"Select properties (comma-separated)"`
	Expand string `help:"Expand relationships"`
}

func (c *SharePointSiteGetCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/sites/%s", url.PathEscape(c.SiteID))
	opts := ListOptions{Select: c.Select, Expand: c.Expand}
	updated, headers, err := applyListOptions(path, opts)
	if err != nil {
		return err
	}
	return runGraphRequestWithOptions(ctx, client, http.MethodGet, updated, nil, "", headers, globals, false)
}

type SharePointSiteGetByPathCmd struct {
	Hostname string `help:"Hostname (e.g. contoso.sharepoint.com)" required:""`
	Path     string `help:"Site path (e.g. /sites/Engineering)" required:""`
	Select   string `help:"Select properties (comma-separated)"`
	Expand   string `help:"Expand relationships"`
}

func (c *SharePointSiteGetByPathCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	cleanPath := c.Path
	if len(cleanPath) > 0 && cleanPath[0] != '/' {
		cleanPath = "/" + cleanPath
	}
	path := fmt.Sprintf("/sites/%s:%s", c.Hostname, cleanPath)
	opts := ListOptions{Select: c.Select, Expand: c.Expand}
	updated, headers, err := applyListOptions(path, opts)
	if err != nil {
		return err
	}
	return runGraphRequestWithOptions(ctx, client, http.MethodGet, updated, nil, "", headers, globals, false)
}

type SharePointSiteListSubsitesCmd struct {
	SiteID      string      `help:"Site ID" required:""`
	ListOptions ListOptions `embed:""`
}

func (c *SharePointSiteListSubsitesCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/sites/%s/sites", url.PathEscape(c.SiteID))
	return runGraphList(ctx, client, path, c.ListOptions, globals)
}

// Lists

type SharePointListCmd struct {
	List SharePointListListCmd `cmd:"" help:"List lists"`
	Get  SharePointListGetCmd  `cmd:"" help:"Get list"`
	Item SharePointListItemCmd `cmd:"" help:"List item operations"`
}

type SharePointListListCmd struct {
	SiteID      string      `help:"Site ID" required:""`
	ListOptions ListOptions `embed:""`
}

func (c *SharePointListListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/sites/%s/lists", url.PathEscape(c.SiteID))
	return runGraphList(ctx, client, path, c.ListOptions, globals)
}

type SharePointListGetCmd struct {
	SiteID string `help:"Site ID" required:""`
	ListID string `help:"List ID" required:""`
	Select string `help:"Select properties (comma-separated)"`
	Expand string `help:"Expand relationships"`
}

func (c *SharePointListGetCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/sites/%s/lists/%s", url.PathEscape(c.SiteID), url.PathEscape(c.ListID))
	opts := ListOptions{Select: c.Select, Expand: c.Expand}
	updated, headers, err := applyListOptions(path, opts)
	if err != nil {
		return err
	}
	return runGraphRequestWithOptions(ctx, client, http.MethodGet, updated, nil, "", headers, globals, false)
}

// List Items

type SharePointListItemCmd struct {
	List   SharePointListItemListCmd   `cmd:"" help:"List list items"`
	Get    SharePointListItemGetCmd    `cmd:"" help:"Get list item"`
	Create SharePointListItemCreateCmd `cmd:"" help:"Create list item"`
	Update SharePointListItemUpdateCmd `cmd:"" help:"Update list item"`
}

type SharePointListItemListCmd struct {
	SiteID      string      `help:"Site ID" required:""`
	ListID      string      `help:"List ID" required:""`
	ListOptions ListOptions `embed:""`
}

func (c *SharePointListItemListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/sites/%s/lists/%s/items", url.PathEscape(c.SiteID), url.PathEscape(c.ListID))
	return runGraphList(ctx, client, path, c.ListOptions, globals)
}

type SharePointListItemGetCmd struct {
	SiteID string `help:"Site ID" required:""`
	ListID string `help:"List ID" required:""`
	ItemID string `help:"Item ID" required:""`
	Select string `help:"Select properties (comma-separated)"`
	Expand string `help:"Expand relationships"`
}

func (c *SharePointListItemGetCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/sites/%s/lists/%s/items/%s", url.PathEscape(c.SiteID), url.PathEscape(c.ListID), url.PathEscape(c.ItemID))
	opts := ListOptions{Select: c.Select, Expand: c.Expand}
	updated, headers, err := applyListOptions(path, opts)
	if err != nil {
		return err
	}
	return runGraphRequestWithOptions(ctx, client, http.MethodGet, updated, nil, "", headers, globals, false)
}

type SharePointListItemCreateCmd struct {
	SiteID string `help:"Site ID" required:""`
	ListID string `help:"List ID" required:""`
	Fields string `help:"Fields JSON or @file" required:""`
}

func (c *SharePointListItemCreateCmd) Run(globals *Globals) error {
	fields, err := jsonFromFields(c.Fields)
	if err != nil {
		return err
	}
	body := map[string]any{}
	if err := json.Unmarshal(fields, &body); err != nil {
		return fmt.Errorf("fields must be a JSON object: %w", err)
	}
	payload, err := json.Marshal(map[string]any{"fields": body})
	if err != nil {
		return err
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/sites/%s/lists/%s/items", url.PathEscape(c.SiteID), url.PathEscape(c.ListID))
	return runGraphRequestWithOptions(ctx, client, http.MethodPost, path, bytes.NewReader(payload), "application/json", nil, globals, false)
}

type SharePointListItemUpdateCmd struct {
	SiteID string `help:"Site ID" required:""`
	ListID string `help:"List ID" required:""`
	ItemID string `help:"Item ID" required:""`
	Fields string `help:"Fields JSON or @file" required:""`
}

func (c *SharePointListItemUpdateCmd) Run(globals *Globals) error {
	fields, err := jsonFromFields(c.Fields)
	if err != nil {
		return err
	}
	if !json.Valid(fields) {
		return fmt.Errorf("fields must be valid JSON")
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/sites/%s/lists/%s/items/%s/fields", url.PathEscape(c.SiteID), url.PathEscape(c.ListID), url.PathEscape(c.ItemID))
	return runGraphRequestWithOptions(ctx, client, http.MethodPatch, path, bytes.NewReader(fields), "application/json", nil, globals, false)
}

// Drives

type SharePointDriveCmd struct {
	List       SharePointDriveListCmd       `cmd:"" help:"List document libraries"`
	GetDefault SharePointDriveGetDefaultCmd `cmd:"" help:"Get default document library"`
}

type SharePointDriveListCmd struct {
	SiteID      string      `help:"Site ID" required:""`
	ListOptions ListOptions `embed:""`
}

func (c *SharePointDriveListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/sites/%s/drives", url.PathEscape(c.SiteID))
	return runGraphList(ctx, client, path, c.ListOptions, globals)
}

type SharePointDriveGetDefaultCmd struct {
	SiteID string `help:"Site ID" required:""`
}

func (c *SharePointDriveGetDefaultCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/sites/%s/drive", url.PathEscape(c.SiteID))
	return runGraphRequestWithOptions(ctx, client, http.MethodGet, path, nil, "", nil, globals, false)
}
