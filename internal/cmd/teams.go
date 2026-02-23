package cmd

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// TeamsCmd groups Microsoft Teams operations.
type TeamsCmd struct {
	Joined  TeamsJoinedCmd  `cmd:"" help:"Joined teams"`
	Team    TeamsTeamCmd    `cmd:"" help:"Team operations"`
	Channel TeamsChannelCmd `cmd:"" help:"Channel operations"`
	Message TeamsMessageCmd `cmd:"" help:"Channel message operations"`
	Chat    TeamsChatCmd    `cmd:"" help:"Chat operations"`
}

// Joined

type TeamsJoinedCmd struct {
	List TeamsJoinedListCmd `cmd:"" help:"List teams the user has joined"`
}

type TeamsJoinedListCmd struct {
	ListOptions ListOptions `embed:""`
}

func (c *TeamsJoinedListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	return runGraphList(ctx, client, "/me/joinedTeams", c.ListOptions, globals)
}

// Team

type TeamsTeamCmd struct {
	Get TeamsTeamGetCmd `cmd:"" help:"Get team"`
}

type TeamsTeamGetCmd struct {
	TeamID string `help:"Team ID" required:""`
	Select string `help:"Select properties (comma-separated)"`
	Expand string `help:"Expand relationships"`
}

func (c *TeamsTeamGetCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/teams/%s", url.PathEscape(c.TeamID))
	opts := ListOptions{Select: c.Select, Expand: c.Expand}
	updated, headers, err := applyListOptions(path, opts)
	if err != nil {
		return err
	}
	return runGraphRequestWithOptions(ctx, client, http.MethodGet, updated, nil, "", headers, globals, false)
}

// Channel

type TeamsChannelCmd struct {
	List        TeamsChannelListCmd        `cmd:"" help:"List channels"`
	Get         TeamsChannelGetCmd         `cmd:"" help:"Get channel"`
	Create      TeamsChannelCreateCmd      `cmd:"" help:"Create channel"`
	FilesFolder TeamsChannelFilesFolderCmd `cmd:"" help:"Get channel files folder"`
}

type TeamsChannelListCmd struct {
	TeamID      string      `help:"Team ID" required:""`
	ListOptions ListOptions `embed:""`
}

func (c *TeamsChannelListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/teams/%s/channels", url.PathEscape(c.TeamID))
	return runGraphList(ctx, client, path, c.ListOptions, globals)
}

type TeamsChannelGetCmd struct {
	TeamID    string `help:"Team ID" required:""`
	ChannelID string `help:"Channel ID" required:""`
	Select    string `help:"Select properties (comma-separated)"`
	Expand    string `help:"Expand relationships"`
}

func (c *TeamsChannelGetCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/teams/%s/channels/%s", url.PathEscape(c.TeamID), url.PathEscape(c.ChannelID))
	opts := ListOptions{Select: c.Select, Expand: c.Expand}
	updated, headers, err := applyListOptions(path, opts)
	if err != nil {
		return err
	}
	return runGraphRequestWithOptions(ctx, client, http.MethodGet, updated, nil, "", headers, globals, false)
}

type TeamsChannelCreateCmd struct {
	TeamID string `help:"Team ID" required:""`
	Body   string `help:"JSON body or @file" required:""`
}

func (c *TeamsChannelCreateCmd) Run(globals *Globals) error {
	payload, err := readBodyFlag(c.Body)
	if err != nil {
		return err
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/teams/%s/channels", url.PathEscape(c.TeamID))
	return runGraphRequestWithOptions(ctx, client, http.MethodPost, path, bytes.NewReader(payload), "application/json", nil, globals, false)
}

type TeamsChannelFilesFolderCmd struct {
	TeamID    string `help:"Team ID" required:""`
	ChannelID string `help:"Channel ID" required:""`
}

func (c *TeamsChannelFilesFolderCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/teams/%s/channels/%s/filesFolder", url.PathEscape(c.TeamID), url.PathEscape(c.ChannelID))
	return runGraphRequestWithOptions(ctx, client, http.MethodGet, path, nil, "", nil, globals, false)
}

// Channel messages

type TeamsMessageCmd struct {
	List        TeamsMessageListCmd        `cmd:"" help:"List channel messages"`
	ListReplies TeamsMessageListRepliesCmd `cmd:"" help:"List message replies"`
	Send        TeamsMessageSendCmd        `cmd:"" help:"Send channel message"`
}

type TeamsMessageListCmd struct {
	TeamID      string      `help:"Team ID" required:""`
	ChannelID   string      `help:"Channel ID" required:""`
	ListOptions ListOptions `embed:""`
}

func (c *TeamsMessageListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/teams/%s/channels/%s/messages", url.PathEscape(c.TeamID), url.PathEscape(c.ChannelID))
	return runGraphList(ctx, client, path, c.ListOptions, globals)
}

type TeamsMessageListRepliesCmd struct {
	TeamID      string      `help:"Team ID" required:""`
	ChannelID   string      `help:"Channel ID" required:""`
	MessageID   string      `help:"Message ID" required:""`
	ListOptions ListOptions `embed:""`
}

func (c *TeamsMessageListRepliesCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/teams/%s/channels/%s/messages/%s/replies", url.PathEscape(c.TeamID), url.PathEscape(c.ChannelID), url.PathEscape(c.MessageID))
	return runGraphList(ctx, client, path, c.ListOptions, globals)
}

type TeamsMessageSendCmd struct {
	TeamID    string `help:"Team ID" required:""`
	ChannelID string `help:"Channel ID" required:""`
	Body      string `help:"JSON body or @file" required:""`
}

func (c *TeamsMessageSendCmd) Run(globals *Globals) error {
	payload, err := readBodyFlag(c.Body)
	if err != nil {
		return err
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/teams/%s/channels/%s/messages", url.PathEscape(c.TeamID), url.PathEscape(c.ChannelID))
	return runGraphRequestWithOptions(ctx, client, http.MethodPost, path, bytes.NewReader(payload), "application/json", nil, globals, false)
}

// Chats

type TeamsChatCmd struct {
	Message TeamsChatMessageCmd `cmd:"" help:"Chat message operations"`
}

type TeamsChatMessageCmd struct {
	List TeamsChatMessageListCmd `cmd:"" help:"List chat messages"`
	Send TeamsChatMessageSendCmd `cmd:"" help:"Send chat message"`
}

type TeamsChatMessageListCmd struct {
	ChatID      string      `help:"Chat ID" required:""`
	ListOptions ListOptions `embed:""`
}

func (c *TeamsChatMessageListCmd) Run(globals *Globals) error {
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/chats/%s/messages", url.PathEscape(c.ChatID))
	return runGraphList(ctx, client, path, c.ListOptions, globals)
}

type TeamsChatMessageSendCmd struct {
	ChatID string `help:"Chat ID" required:""`
	Body   string `help:"JSON body or @file" required:""`
}

func (c *TeamsChatMessageSendCmd) Run(globals *Globals) error {
	payload, err := readBodyFlag(c.Body)
	if err != nil {
		return err
	}
	ctx := context.Background()
	client, err := graphClientFromGlobals(ctx, globals)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/chats/%s/messages", url.PathEscape(c.ChatID))
	return runGraphRequestWithOptions(ctx, client, http.MethodPost, path, bytes.NewReader(payload), "application/json", nil, globals, false)
}
