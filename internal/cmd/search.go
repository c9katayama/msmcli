package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

// SearchCmd groups Microsoft Search operations.
type SearchCmd struct {
	Query SearchQueryCmd `cmd:"" help:"Run a Microsoft Search query"`
}

type SearchQueryCmd struct {
	Body   string   `help:"Request body JSON or @file"`
	Entity []string `help:"Entity types (repeatable)" name:"entity"`
	Query  string   `help:"Query string" name:"q"`
}

func (c *SearchQueryCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}

	payload, err := c.buildPayload()
	if err != nil {
		return err
	}

	return runGraphRequestWithOptions(ctx, client, http.MethodPost, "/search/query", bytes.NewReader(payload), "application/json", nil, globals, false)
}

func (c *SearchQueryCmd) buildPayload() ([]byte, error) {
	if c.Body != "" {
		return readBodyFlag(c.Body)
	}
	if c.Query == "" {
		return nil, errors.New("query is required when --body is not provided")
	}
	entities := c.Entity
	if len(entities) == 0 {
		entities = []string{"driveItem"}
	}

	payload := map[string]any{
		"requests": []map[string]any{
			{
				"entityTypes": entities,
				"query": map[string]any{
					"queryString": c.Query,
				},
			},
		},
	}
	return json.Marshal(payload)
}
