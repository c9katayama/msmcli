package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

// IntuneCmd groups device management operations.
type IntuneCmd struct {
	ManagedDevice IntuneManagedDeviceCmd `cmd:"" help:"Managed device operations"`
}

type IntuneManagedDeviceCmd struct {
	List   IntuneManagedDeviceListCmd   `cmd:"" help:"List managed devices"`
	Get    IntuneManagedDeviceGetCmd    `cmd:"" help:"Get managed device"`
	Delete IntuneManagedDeviceDeleteCmd `cmd:"" help:"Delete managed device (beta only)"`
	Sync   IntuneManagedDeviceSyncCmd   `cmd:"" help:"Sync managed device"`
	Retire IntuneManagedDeviceRetireCmd `cmd:"" help:"Retire managed device"`
	Wipe   IntuneManagedDeviceWipeCmd   `cmd:"" help:"Wipe managed device"`
}

type IntuneManagedDeviceListCmd struct {
	ListOptions ListOptions `embed:""`
}

func (c *IntuneManagedDeviceListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	return runGraphList(ctx, client, "/deviceManagement/managedDevices", c.ListOptions, globals)
}

type IntuneManagedDeviceGetCmd struct {
	ID     string `help:"Managed device ID" required:""`
	Select string `help:"Select properties (comma-separated)"`
	Expand string `help:"Expand relationships"`
}

func (c *IntuneManagedDeviceGetCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/deviceManagement/managedDevices/%s", url.PathEscape(c.ID))
	opts := ListOptions{Select: c.Select, Expand: c.Expand}
	updated, headers, err := applyListOptions(path, opts)
	if err != nil {
		return err
	}
	return runGraphRequestWithOptions(ctx, client, http.MethodGet, updated, nil, "", headers, globals, false)
}

type IntuneManagedDeviceDeleteCmd struct {
	ID string `help:"Managed device ID" required:""`
}

func (c *IntuneManagedDeviceDeleteCmd) Run(globals *Globals) error {
	if !globals.Beta {
		return errors.New("managed-device delete requires --beta")
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/deviceManagement/managedDevices/%s", url.PathEscape(c.ID))
	return runGraphRequestWithOptions(ctx, client, http.MethodDelete, path, nil, "", nil, globals, true)
}

type IntuneManagedDeviceSyncCmd struct {
	ID string `help:"Managed device ID" required:""`
}

func (c *IntuneManagedDeviceSyncCmd) Run(globals *Globals) error {
	return intuneAction(globals, c.ID, "syncDevice")
}

type IntuneManagedDeviceRetireCmd struct {
	ID string `help:"Managed device ID" required:""`
}

func (c *IntuneManagedDeviceRetireCmd) Run(globals *Globals) error {
	return intuneAction(globals, c.ID, "retire")
}

type IntuneManagedDeviceWipeCmd struct {
	ID string `help:"Managed device ID" required:""`
}

func (c *IntuneManagedDeviceWipeCmd) Run(globals *Globals) error {
	return intuneAction(globals, c.ID, "wipe")
}

func intuneAction(globals *Globals, id string, action string) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/deviceManagement/managedDevices/%s/%s", url.PathEscape(id), action)
	return runGraphRequestWithOptions(ctx, client, http.MethodPost, path, nil, "", nil, globals, true)
}
