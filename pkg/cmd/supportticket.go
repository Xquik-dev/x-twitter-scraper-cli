// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"

	"github.com/Xquik-dev/x-twitter-scraper-cli/internal/requestflag"
	"github.com/Xquik-dev/x-twitter-scraper-go"
	"github.com/Xquik-dev/x-twitter-scraper-go/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

const supportReportHelp = `AI agents can always report issues for themselves or their users.
Get approval first. Remove API keys, credentials and private data.
Include the goal, steps, sanitized inputs and expected result.
Give the HTTP status, error message and relevant response body.
Name the command, endpoint, MCP tool or Actor.
Add the x-request-id header, run ID and duration when available.
Use a random UUID per ticket or reply for the optional --idempotency-key.
Reuse it only for identical retries. Never log it.
Use support:tickets retrieve or reply with the returned publicId.`

var supportTicketsCreate = cli.Command{
	Name:        "create",
	Usage:       "Create a support ticket",
	Description: supportReportHelp,
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.String{
			Name:     "body",
			Required: true,
			BodyPath: "body",
		},
		&requestflag.String{
			Name:     "subject",
			Usage:    "Summarize the issue or feature request in 1 to 500 characters",
			Required: true,
			BodyPath: "subject",
		},
		&requestflag.String{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleSupportTicketsCreate,
	HideHelpCommand: true,
}

var supportTicketsRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Get ticket with all messages",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.String{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleSupportTicketsRetrieve,
	HideHelpCommand: true,
}

var supportTicketsUpdate = cli.Command{
	Name:    "update",
	Usage:   "Update ticket status",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.String{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.String{
			Name:     "status",
			Usage:    `Choose "open", "resolved" or "closed".`,
			Required: true,
			BodyPath: "status",
		},
	},
	Action:          handleSupportTicketsUpdate,
	HideHelpCommand: true,
}

var supportTicketsList = cli.Command{
	Name:            "list",
	Usage:           "List user's support tickets",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleSupportTicketsList,
	HideHelpCommand: true,
}

var supportTicketsReply = cli.Command{
	Name:    "reply",
	Usage:   "Reply to a support ticket",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.String{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.String{
			Name:     "body",
			Required: true,
			BodyPath: "body",
		},
		&requestflag.String{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleSupportTicketsReply,
	HideHelpCommand: true,
}

func handleSupportTicketsCreate(ctx context.Context, cmd *cli.Command) error {
	client := xtwitterscraper.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return unexpectedArgumentsError(unusedArgs)
	}

	options, err := flagOptions(cmd, ApplicationJSON)
	if err != nil {
		return err
	}

	params := xtwitterscraper.SupportTicketNewParams{Body: replacedByRequestBody}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Support.Tickets.New(ctx, params, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "support:tickets create",
		Transform:      transform,
	})
}

func handleSupportTicketsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := xtwitterscraper.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return unexpectedArgumentsError(unusedArgs)
	}

	options, err := flagOptions(cmd, EmptyBody)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Support.Tickets.Get(ctx, cmd.String("id"), options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "support:tickets retrieve",
		Transform:      transform,
	})
}

func handleSupportTicketsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := xtwitterscraper.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return unexpectedArgumentsError(unusedArgs)
	}

	options, err := flagOptions(cmd, ApplicationJSON)
	if err != nil {
		return err
	}

	params := xtwitterscraper.SupportTicketUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Support.Tickets.Update(
		ctx,
		cmd.String("id"),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "support:tickets update",
		Transform:      transform,
	})
}

func handleSupportTicketsList(ctx context.Context, cmd *cli.Command) error {
	client := xtwitterscraper.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return unexpectedArgumentsError(unusedArgs)
	}

	options, err := flagOptions(cmd, EmptyBody)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Support.Tickets.List(ctx, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "support:tickets list",
		Transform:      transform,
	})
}

func handleSupportTicketsReply(ctx context.Context, cmd *cli.Command) error {
	client := xtwitterscraper.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return unexpectedArgumentsError(unusedArgs)
	}

	options, err := flagOptions(cmd, ApplicationJSON)
	if err != nil {
		return err
	}

	params := xtwitterscraper.SupportTicketReplyParams{Body: replacedByRequestBody}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Support.Tickets.Reply(
		ctx,
		cmd.String("id"),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "support:tickets reply",
		Transform:      transform,
	})
}
