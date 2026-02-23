package cmd

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// OutlookCmd groups Outlook operations.
type OutlookCmd struct {
	Mail     OutlookMailCmd     `cmd:"" help:"Mail operations"`
	Calendar OutlookCalendarCmd `cmd:"" help:"Calendar operations"`
	Contacts OutlookContactsCmd `cmd:"" help:"Contacts operations"`
}

// Mail

type OutlookMailCmd struct {
	List        OutlookMailListCmd        `cmd:"" help:"List messages"`
	Get         OutlookMailGetCmd         `cmd:"" help:"Get message"`
	Send        OutlookMailSendCmd        `cmd:"" help:"Send mail"`
	CreateDraft OutlookMailCreateDraftCmd `cmd:"" help:"Create draft"`
	Delete      OutlookMailDeleteCmd      `cmd:"" help:"Delete message"`
	Move        OutlookMailMoveCmd        `cmd:"" help:"Move message"`
}

type OutlookMailListCmd struct {
	ListOptions ListOptions `embed:""`
}

func (c *OutlookMailListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	return runGraphList(ctx, client, "/me/messages", c.ListOptions, globals)
}

type OutlookMailGetCmd struct {
	MessageID string `help:"Message ID" required:""`
	Select    string `help:"Select properties (comma-separated)"`
	Expand    string `help:"Expand relationships"`
}

func (c *OutlookMailGetCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/me/messages/%s", url.PathEscape(c.MessageID))
	opts := ListOptions{Select: c.Select, Expand: c.Expand}
	updated, headers, err := applyListOptions(path, opts)
	if err != nil {
		return err
	}
	return runGraphRequestWithOptions(ctx, client, http.MethodGet, updated, nil, "", headers, globals, false)
}

type OutlookMailSendCmd struct {
	Body string `help:"JSON body or @file" required:""`
}

func (c *OutlookMailSendCmd) Run(globals *Globals) error {
	payload, err := readBodyFlag(c.Body)
	if err != nil {
		return err
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	return runGraphRequestWithOptions(ctx, client, http.MethodPost, "/me/sendMail", bytes.NewReader(payload), "application/json", nil, globals, true)
}

type OutlookMailCreateDraftCmd struct {
	Body string `help:"JSON body or @file" required:""`
}

func (c *OutlookMailCreateDraftCmd) Run(globals *Globals) error {
	payload, err := readBodyFlag(c.Body)
	if err != nil {
		return err
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	return runGraphRequestWithOptions(ctx, client, http.MethodPost, "/me/messages", bytes.NewReader(payload), "application/json", nil, globals, false)
}

type OutlookMailDeleteCmd struct {
	MessageID string `help:"Message ID" required:""`
}

func (c *OutlookMailDeleteCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/me/messages/%s", url.PathEscape(c.MessageID))
	return runGraphRequestWithOptions(ctx, client, http.MethodDelete, path, nil, "", nil, globals, true)
}

type OutlookMailMoveCmd struct {
	MessageID string `help:"Message ID" required:""`
	FolderID  string `help:"Destination folder ID" required:""`
}

func (c *OutlookMailMoveCmd) Run(globals *Globals) error {
	body := fmt.Sprintf("{\"destinationId\":%q}", c.FolderID)
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/me/messages/%s/move", url.PathEscape(c.MessageID))
	return runGraphRequestWithOptions(ctx, client, http.MethodPost, path, bytes.NewReader([]byte(body)), "application/json", nil, globals, false)
}

// Calendar

type OutlookCalendarCmd struct {
	List   OutlookCalendarListCmd   `cmd:"" help:"List events"`
	View   OutlookCalendarViewCmd   `cmd:"" help:"Calendar view"`
	Get    OutlookCalendarGetCmd    `cmd:"" help:"Get event"`
	Create OutlookCalendarCreateCmd `cmd:"" help:"Create event"`
	Update OutlookCalendarUpdateCmd `cmd:"" help:"Update event"`
}

type OutlookCalendarListCmd struct {
	ListOptions ListOptions `embed:""`
}

func (c *OutlookCalendarListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	return runGraphList(ctx, client, "/me/events", c.ListOptions, globals)
}

type OutlookCalendarViewCmd struct {
	Start       string      `help:"Start date-time (RFC3339)" required:""`
	End         string      `help:"End date-time (RFC3339)" required:""`
	ListOptions ListOptions `embed:""`
}

func (c *OutlookCalendarViewCmd) Run(globals *Globals) error {
	if _, err := time.Parse(time.RFC3339, c.Start); err != nil {
		return fmt.Errorf("invalid start datetime: %w", err)
	}
	if _, err := time.Parse(time.RFC3339, c.End); err != nil {
		return fmt.Errorf("invalid end datetime: %w", err)
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	params := url.Values{}
	params.Set("startDateTime", c.Start)
	params.Set("endDateTime", c.End)
	path, err := addQueryParams("/me/calendar/calendarView", params)
	if err != nil {
		return err
	}
	return runGraphList(ctx, client, path, c.ListOptions, globals)
}

type OutlookCalendarGetCmd struct {
	EventID string `help:"Event ID" required:""`
	Select  string `help:"Select properties (comma-separated)"`
	Expand  string `help:"Expand relationships"`
}

func (c *OutlookCalendarGetCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/me/events/%s", url.PathEscape(c.EventID))
	opts := ListOptions{Select: c.Select, Expand: c.Expand}
	updated, headers, err := applyListOptions(path, opts)
	if err != nil {
		return err
	}
	return runGraphRequestWithOptions(ctx, client, http.MethodGet, updated, nil, "", headers, globals, false)
}

type OutlookCalendarCreateCmd struct {
	Body string `help:"JSON body or @file" required:""`
}

func (c *OutlookCalendarCreateCmd) Run(globals *Globals) error {
	payload, err := readBodyFlag(c.Body)
	if err != nil {
		return err
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	return runGraphRequestWithOptions(ctx, client, http.MethodPost, "/me/events", bytes.NewReader(payload), "application/json", nil, globals, false)
}

type OutlookCalendarUpdateCmd struct {
	EventID string `help:"Event ID" required:""`
	Body    string `help:"JSON body or @file" required:""`
}

func (c *OutlookCalendarUpdateCmd) Run(globals *Globals) error {
	payload, err := readBodyFlag(c.Body)
	if err != nil {
		return err
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/me/events/%s", url.PathEscape(c.EventID))
	return runGraphRequestWithOptions(ctx, client, http.MethodPatch, path, bytes.NewReader(payload), "application/json", nil, globals, false)
}

// Contacts

type OutlookContactsCmd struct {
	List   OutlookContactsListCmd   `cmd:"" help:"List contacts"`
	Get    OutlookContactsGetCmd    `cmd:"" help:"Get contact"`
	Create OutlookContactsCreateCmd `cmd:"" help:"Create contact"`
	Update OutlookContactsUpdateCmd `cmd:"" help:"Update contact"`
}

type OutlookContactsListCmd struct {
	ListOptions ListOptions `embed:""`
}

func (c *OutlookContactsListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	return runGraphList(ctx, client, "/me/contacts", c.ListOptions, globals)
}

type OutlookContactsGetCmd struct {
	ContactID string `help:"Contact ID" required:""`
	Select    string `help:"Select properties (comma-separated)"`
	Expand    string `help:"Expand relationships"`
}

func (c *OutlookContactsGetCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/me/contacts/%s", url.PathEscape(c.ContactID))
	opts := ListOptions{Select: c.Select, Expand: c.Expand}
	updated, headers, err := applyListOptions(path, opts)
	if err != nil {
		return err
	}
	return runGraphRequestWithOptions(ctx, client, http.MethodGet, updated, nil, "", headers, globals, false)
}

type OutlookContactsCreateCmd struct {
	Body string `help:"JSON body or @file" required:""`
}

func (c *OutlookContactsCreateCmd) Run(globals *Globals) error {
	payload, err := readBodyFlag(c.Body)
	if err != nil {
		return err
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	return runGraphRequestWithOptions(ctx, client, http.MethodPost, "/me/contacts", bytes.NewReader(payload), "application/json", nil, globals, false)
}

type OutlookContactsUpdateCmd struct {
	ContactID string `help:"Contact ID" required:""`
	Body      string `help:"JSON body or @file" required:""`
}

func (c *OutlookContactsUpdateCmd) Run(globals *Globals) error {
	payload, err := readBodyFlag(c.Body)
	if err != nil {
		return err
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/me/contacts/%s", url.PathEscape(c.ContactID))
	return runGraphRequestWithOptions(ctx, client, http.MethodPatch, path, bytes.NewReader(payload), "application/json", nil, globals, false)
}
