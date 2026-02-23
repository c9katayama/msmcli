package cmd

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
)

// OneNoteCmd groups OneNote operations.
type OneNoteCmd struct {
	Notebook OneNoteNotebookCmd `cmd:"" help:"Notebook operations"`
	Section  OneNoteSectionCmd  `cmd:"" help:"Section operations"`
	Page     OneNotePageCmd     `cmd:"" help:"Page operations"`
}

// Notebooks

type OneNoteNotebookCmd struct {
	List OneNoteNotebookListCmd `cmd:"" help:"List notebooks"`
}

type OneNoteNotebookListCmd struct {
	ListOptions ListOptions `embed:""`
}

func (c *OneNoteNotebookListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	return runGraphList(ctx, client, "/me/onenote/notebooks", c.ListOptions, globals)
}

// Sections

type OneNoteSectionCmd struct {
	List OneNoteSectionListCmd `cmd:"" help:"List sections in a notebook"`
}

type OneNoteSectionListCmd struct {
	NotebookID  string      `help:"Notebook ID" required:""`
	ListOptions ListOptions `embed:""`
}

func (c *OneNoteSectionListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/me/onenote/notebooks/%s/sections", url.PathEscape(c.NotebookID))
	return runGraphList(ctx, client, path, c.ListOptions, globals)
}

// Pages

type OneNotePageCmd struct {
	List       OneNotePageListCmd       `cmd:"" help:"List pages in a section"`
	Create     OneNotePageCreateCmd     `cmd:"" help:"Create a page in a section"`
	GetContent OneNotePageGetContentCmd `cmd:"" help:"Get page content"`
	Update     OneNotePageUpdateCmd     `cmd:"" help:"Update page content"`
}

type OneNotePageListCmd struct {
	SectionID   string      `help:"Section ID" required:""`
	ListOptions ListOptions `embed:""`
}

func (c *OneNotePageListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/me/onenote/sections/%s/pages", url.PathEscape(c.SectionID))
	return runGraphList(ctx, client, path, c.ListOptions, globals)
}

type OneNotePageCreateCmd struct {
	SectionID string `help:"Section ID" required:""`
	File      string `help:"HTML file path" required:""`
}

func (c *OneNotePageCreateCmd) Run(globals *Globals) error {
	data, err := os.ReadFile(c.File)
	if err != nil {
		return err
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/me/onenote/sections/%s/pages", url.PathEscape(c.SectionID))
	return runGraphRequestWithOptions(ctx, client, http.MethodPost, path, bytes.NewReader(data), "text/html", nil, globals, false)
}

type OneNotePageGetContentCmd struct {
	PageID string `help:"Page ID" required:""`
	Out    string `help:"Output file path (defaults to stdout)"`
}

func (c *OneNotePageGetContentCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/me/onenote/pages/%s/content", url.PathEscape(c.PageID))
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

type OneNotePageUpdateCmd struct {
	PageID string `help:"Page ID" required:""`
	File   string `help:"HTML file path" required:""`
}

func (c *OneNotePageUpdateCmd) Run(globals *Globals) error {
	data, err := os.ReadFile(c.File)
	if err != nil {
		return err
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/me/onenote/pages/%s/content", url.PathEscape(c.PageID))
	return runGraphRequestWithOptions(ctx, client, http.MethodPatch, path, bytes.NewReader(data), "application/xhtml+xml", nil, globals, false)
}
