package cmd

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// ExcelCmd groups Excel operations.
type ExcelCmd struct {
	Workbook ExcelWorkbookCmd `cmd:"" help:"Workbook operations"`
}

// Workbook

type ExcelWorkbookCmd struct {
	Worksheets ExcelWorkbookWorksheetsCmd `cmd:"" help:"Worksheet operations"`
	Range      ExcelWorkbookRangeCmd      `cmd:"" help:"Range operations"`
	Session    ExcelWorkbookSessionCmd    `cmd:"" help:"Workbook session operations"`
}

// Worksheets

type ExcelWorkbookWorksheetsCmd struct {
	List ExcelWorkbookWorksheetsListCmd `cmd:"" help:"List worksheets"`
	Get  ExcelWorkbookWorksheetGetCmd   `cmd:"" help:"Get worksheet"`
	Add  ExcelWorkbookWorksheetAddCmd   `cmd:"" help:"Add worksheet"`
}

type ExcelWorkbookWorksheetsListCmd struct {
	DriveID     string      `help:"Drive ID" required:""`
	ItemID      string      `help:"Item ID" required:""`
	SessionID   string      `help:"Workbook session id"`
	ListOptions ListOptions `embed:""`
}

func (c *ExcelWorkbookWorksheetsListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/drives/%s/items/%s/workbook/worksheets", url.PathEscape(c.DriveID), url.PathEscape(c.ItemID))
	headers := workbookHeaders(c.SessionID)
	return runGraphListWithHeaders(ctx, client, path, c.ListOptions, headers, globals)
}

type ExcelWorkbookWorksheetGetCmd struct {
	DriveID   string `help:"Drive ID" required:""`
	ItemID    string `help:"Item ID" required:""`
	Sheet     string `help:"Worksheet id or name" required:""`
	SessionID string `help:"Workbook session id"`
	Select    string `help:"Select properties (comma-separated)"`
	Expand    string `help:"Expand relationships"`
}

func (c *ExcelWorkbookWorksheetGetCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/drives/%s/items/%s/workbook/worksheets/%s", url.PathEscape(c.DriveID), url.PathEscape(c.ItemID), url.PathEscape(c.Sheet))
	opts := ListOptions{Select: c.Select, Expand: c.Expand}
	updated, headers, err := applyListOptions(path, opts)
	if err != nil {
		return err
	}
	headers = mergeHeaders(headers, workbookHeaders(c.SessionID))
	return runGraphRequestWithOptions(ctx, client, http.MethodGet, updated, nil, "", headers, globals, false)
}

type ExcelWorkbookWorksheetAddCmd struct {
	DriveID   string `help:"Drive ID" required:""`
	ItemID    string `help:"Item ID" required:""`
	Name      string `help:"Worksheet name" required:""`
	SessionID string `help:"Workbook session id"`
}

func (c *ExcelWorkbookWorksheetAddCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	body := fmt.Sprintf("{\"name\":%q}", c.Name)
	path := fmt.Sprintf("/drives/%s/items/%s/workbook/worksheets", url.PathEscape(c.DriveID), url.PathEscape(c.ItemID))
	headers := workbookHeaders(c.SessionID)
	return runGraphRequestWithOptions(ctx, client, http.MethodPost, path, strings.NewReader(body), "application/json", headers, globals, false)
}

// Range

type ExcelWorkbookRangeCmd struct {
	Get    ExcelWorkbookRangeGetCmd    `cmd:"" help:"Get range"`
	Update ExcelWorkbookRangeUpdateCmd `cmd:"" help:"Update range"`
}

type ExcelWorkbookRangeGetCmd struct {
	DriveID   string `help:"Drive ID" required:""`
	ItemID    string `help:"Item ID" required:""`
	Sheet     string `help:"Worksheet id or name" required:""`
	Address   string `help:"Range address (e.g. A1:B2)" required:""`
	SessionID string `help:"Workbook session id"`
}

func (c *ExcelWorkbookRangeGetCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	addr := url.PathEscape(c.Address)
	path := fmt.Sprintf("/drives/%s/items/%s/workbook/worksheets/%s/range(address='%s')", url.PathEscape(c.DriveID), url.PathEscape(c.ItemID), url.PathEscape(c.Sheet), addr)
	headers := workbookHeaders(c.SessionID)
	return runGraphRequestWithOptions(ctx, client, http.MethodGet, path, nil, "", headers, globals, false)
}

type ExcelWorkbookRangeUpdateCmd struct {
	DriveID   string `help:"Drive ID" required:""`
	ItemID    string `help:"Item ID" required:""`
	Sheet     string `help:"Worksheet id or name" required:""`
	Address   string `help:"Range address (e.g. A1:B2)" required:""`
	Body      string `help:"JSON body or @file" required:""`
	SessionID string `help:"Workbook session id"`
}

func (c *ExcelWorkbookRangeUpdateCmd) Run(globals *Globals) error {
	payload, err := readBodyFlag(c.Body)
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(payload)) == 0 {
		return fmt.Errorf("body cannot be empty")
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	addr := url.PathEscape(c.Address)
	path := fmt.Sprintf("/drives/%s/items/%s/workbook/worksheets/%s/range(address='%s')", url.PathEscape(c.DriveID), url.PathEscape(c.ItemID), url.PathEscape(c.Sheet), addr)
	headers := workbookHeaders(c.SessionID)
	return runGraphRequestWithOptions(ctx, client, http.MethodPatch, path, bytes.NewReader(payload), "application/json", headers, globals, false)
}

// Session

type ExcelWorkbookSessionCmd struct {
	Create ExcelWorkbookSessionCreateCmd `cmd:"" help:"Create workbook session"`
}

type ExcelWorkbookSessionCreateCmd struct {
	DriveID string `help:"Drive ID" required:""`
	ItemID  string `help:"Item ID" required:""`
	Persist bool   `help:"Persist changes"`
}

func (c *ExcelWorkbookSessionCreateCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	body := fmt.Sprintf("{\"persistChanges\":%t}", c.Persist)
	path := fmt.Sprintf("/drives/%s/items/%s/workbook/createSession", url.PathEscape(c.DriveID), url.PathEscape(c.ItemID))
	return runGraphRequestWithOptions(ctx, client, http.MethodPost, path, strings.NewReader(body), "application/json", nil, globals, false)
}

func workbookHeaders(sessionID string) map[string]string {
	if sessionID == "" {
		return nil
	}
	return map[string]string{"workbook-session-id": sessionID}
}
