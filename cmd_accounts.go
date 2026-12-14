package main

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func accountsCommand() *cli.Command {
	return &cli.Command{
		Name:                      "accounts",
		DisableSliceFlagSeparator: true,
		Commands: []*cli.Command{
			{
				Name:                      "retrieve",
				DisableSliceFlagSeparator: true,
				Usage:                     "Retrieves the current account for the token accessing the API",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 0 {
						return cli.Exit(fmt.Sprintf("unexpected positional arguments: %v", cmd.Args().Slice()), 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Accounts().Retrieve(ctx)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "clear-remote-secret-cache",
				DisableSliceFlagSeparator: true,
				Usage:                     "Clears cached remote secret values for the account",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 0 {
						return cli.Exit(fmt.Sprintf("unexpected positional arguments: %v", cmd.Args().Slice()), 2)
					}
					_display := displayMode(cmd, "json")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					if _display != "json" && _display != "yaml" {
						return cli.Exit("this command has no displayable response; use --display json", 2)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					return client.Accounts().ClearRemoteSecretCache(ctx)
				},
			},
			{
				Name:                      "rotate-challenge-token",
				DisableSliceFlagSeparator: true,
				Usage:                     "Rotates the challenge token for the account",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 0 {
						return cli.Exit(fmt.Sprintf("unexpected positional arguments: %v", cmd.Args().Slice()), 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					if _display != "json" && _display != "yaml" {
						return cli.Exit("no display columns apply to this command; use --display json or yaml", 2)
					}
					_columns := []displayColumn(nil)
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Accounts().RotateChallengeToken(ctx)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "rotate-webhook-signing-key",
				DisableSliceFlagSeparator: true,
				Usage:                     "Rotates the webhook signing key for the account",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 0 {
						return cli.Exit(fmt.Sprintf("unexpected positional arguments: %v", cmd.Args().Slice()), 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					if _display != "json" && _display != "yaml" {
						return cli.Exit("no display columns apply to this command; use --display json or yaml", 2)
					}
					_columns := []displayColumn(nil)
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Accounts().RotateWebhookSigningKey(ctx)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
		},
	}
}
