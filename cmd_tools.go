package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"

	commands "go.cadenya.com/cadenya-cli/internal/commands"
)

func toolsCommand() *cli.Command {
	return &cli.Command{
		Name:                      "tools",
		DisableSliceFlagSeparator: true,
		Commands: []*cli.Command{
			{
				Name:                      "list-set-skills",
				DisableSliceFlagSeparator: true,
				Usage:                     "List a tool set's skills",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "tool-set-id", Usage: "Required. Tool set ID. Accepts the canonical `toolset_…` form or the `external_id:<value>` form."},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return."},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response."},
					&cli.StringFlag{Name: "query", Usage: "Free-form search over name and description."},
					&cli.StringSliceFlag{Name: "states", Usage: "Filter by state. Multiple values are OR'd together. When empty, archived skills are left out. (one of: STATE_UNSPECIFIED, STATE_AVAILABLE, STATE_OMITTED, STATE_ARCHIVED)"},
					&cli.StringFlag{Name: "sort-order", Usage: "Sort order for results (asc or desc by creation time)."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 0 {
						return cli.Exit(fmt.Sprintf("unexpected positional arguments: %v", cmd.Args().Slice()), 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					_missing := []string{}
					if !cmd.IsSet("tool-set-id") {
						_missing = append(_missing, "--tool-set-id")
					}
					if len(_missing) > 0 {
						return cli.Exit("required flag(s) not set: "+strings.Join(_missing, ", "), 2)
					}
					for _, _v := range cmd.StringSlice("states") {
						if !isOneOf(_v, []string{"STATE_UNSPECIFIED", "STATE_AVAILABLE", "STATE_OMITTED", "STATE_ARCHIVED"}) {
							return cli.Exit(fmt.Sprintf("--states: invalid value %q (valid: STATE_UNSPECIFIED, STATE_AVAILABLE, STATE_OMITTED, STATE_ARCHIVED)", _v), 2)
						}
					}
					var converted commands.ToolsListSetSkillsConversion
					if err := commands.ConvertToolsListSetSkills(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.ToolSets().Tools().ListSetSkills(ctx, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			{
				Name:                      "retrieve-set-skill",
				DisableSliceFlagSeparator: true,
				Usage:                     "Get a tool set's skill",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "tool-set-id", Usage: "Required. Tool set ID. Accepts the canonical `toolset_…` form or the `external_id:<value>` form."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					_missing := []string{}
					if !cmd.IsSet("tool-set-id") {
						_missing = append(_missing, "--tool-set-id")
					}
					if len(_missing) > 0 {
						return cli.Exit("required flag(s) not set: "+strings.Join(_missing, ", "), 2)
					}
					pos0 := cmd.Args().Get(0) // id
					var converted commands.ToolsRetrieveSetSkillConversion
					if err := commands.ConvertToolsRetrieveSetSkill(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.ToolSets().Tools().RetrieveSetSkill(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "omit-set-skill",
				DisableSliceFlagSeparator: true,
				Usage:                     "Omit a tool set's skill",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "tool-set-id", Usage: "Required. Tool set ID. Accepts the canonical `toolset_…` form or the `external_id:<value>` form."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					_missing := []string{}
					if !cmd.IsSet("tool-set-id") {
						_missing = append(_missing, "--tool-set-id")
					}
					if len(_missing) > 0 {
						return cli.Exit("required flag(s) not set: "+strings.Join(_missing, ", "), 2)
					}
					pos0 := cmd.Args().Get(0) // id
					var converted commands.ToolsOmitSetSkillConversion
					if err := commands.ConvertToolsOmitSetSkill(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.ToolSets().Tools().OmitSetSkill(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "restore-set-skill",
				DisableSliceFlagSeparator: true,
				Usage:                     "Restore a tool set's skill",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "tool-set-id", Usage: "Required. Tool set ID. Accepts the canonical `toolset_…` form or the `external_id:<value>` form."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					_missing := []string{}
					if !cmd.IsSet("tool-set-id") {
						_missing = append(_missing, "--tool-set-id")
					}
					if len(_missing) > 0 {
						return cli.Exit("required flag(s) not set: "+strings.Join(_missing, ", "), 2)
					}
					pos0 := cmd.Args().Get(0) // id
					var converted commands.ToolsRestoreSetSkillConversion
					if err := commands.ConvertToolsRestoreSetSkill(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.ToolSets().Tools().RestoreSetSkill(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "list",
				DisableSliceFlagSeparator: true,
				Usage:                     "List tools",
				ArgsUsage:                 "<tool-set-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return"},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response"},
					&cli.StringFlag{Name: "prefix", Usage: "Filter expression (query param: prefix)"},
					&cli.StringFlag{Name: "query", Usage: "Free-form search query"},
					&cli.StringSliceFlag{Name: "names", Usage: "Filter by tool name (exact match). Multiple values are OR'd together."},
					&cli.StringSliceFlag{Name: "states", Usage: "Filter by tool state. Multiple values are OR'd together. (one of: STATE_UNSPECIFIED, STATE_AVAILABLE, STATE_OMITTED, STATE_ARCHIVED)"},
					&cli.BoolFlag{Name: "requires-approval", Usage: "Filter by approval requirement. Omitted = no filter; true = only tools requiring approval; false = only tools not requiring approval."},
					&cli.StringFlag{Name: "labels", Usage: "Filters by metadata labels. Comma-separated key=value pairs, e.g. \"env=prod,team=ai\". A resource matches only if every pair matches exactly (AND semantics)."},
					&cli.StringFlag{Name: "sort-order", Usage: "Sort order for results (asc or desc by creation time)"},
					&cli.BoolFlag{Name: "include-info", Usage: "When set to true you may use more of your alloted API rate-limit"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<tool-set-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<tool-set-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}, {header: "APPROVAL", path: []string{"spec", "requiresApproval"}}}
					for _, _v := range cmd.StringSlice("states") {
						if !isOneOf(_v, []string{"STATE_UNSPECIFIED", "STATE_AVAILABLE", "STATE_OMITTED", "STATE_ARCHIVED"}) {
							return cli.Exit(fmt.Sprintf("--states: invalid value %q (valid: STATE_UNSPECIFIED, STATE_AVAILABLE, STATE_OMITTED, STATE_ARCHIVED)", _v), 2)
						}
					}
					pos0 := cmd.Args().Get(0) // tool-set-id
					var converted commands.ToolsListConversion
					if err := commands.ConvertToolsList(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.ToolSets().Tools().List(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			{
				Name:                      "create",
				DisableSliceFlagSeparator: true,
				Usage:                     "Create a new tool",
				ArgsUsage:                 "<tool-set-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "metadata", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\")."},
					&cli.StringFlag{Name: "external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system)."},
					&cli.StringSliceFlag{Name: "label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document)."},
					&cli.StringFlag{Name: "spec", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "description", Usage: "Required."},
					&cli.BoolFlag{Name: "requires-approval", Usage: "Required."},
					&cli.StringSliceFlag{Name: "parameter", Usage: "Required. The tool's JSON Schema, as handed to the LLM. Required, but may be the empty object `{}` for a tool that takes no arguments. Requiring it rather than…. KEY=VALUE, KEY:=JSON, or a YAML/JSON document (repeatable)."},
					&cli.StringFlag{Name: "config", Usage: "Required. Configuration for this specific tool. Its transport is derived from the tool set adapter, while details such as endpoint and method are stored on the tool…. One of: http, mcp, openapi, bare; inferred from the arm's flags. Or a YAML/JSON document."},
					&cli.StringFlag{Name: "http", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "config = http"},
					&cli.StringFlag{Name: "http-request-method", Usage: "Required. One of: get, post, put, patch, delete.", Category: "config = http"},
					&cli.StringFlag{Name: "http-path", Usage: "", Category: "config = http"},
					&cli.StringFlag{Name: "http-query", Usage: "", Category: "config = http"},
					&cli.StringSliceFlag{Name: "http-header", Usage: "KEY=VALUE (repeatable; or a document).", Category: "config = http"},
					&cli.StringFlag{Name: "http-request-body-template", Usage: "These are only used when the request method is a POST, PUT, or PATCH.", Category: "config = http"},
					&cli.StringFlag{Name: "http-request-body-content-type", Usage: "", Category: "config = http"},
					&cli.StringFlag{Name: "mcp", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "config = mcp"},
					&cli.StringFlag{Name: "mcp-annotations", Usage: "Tool behavior annotations from the MCP server, captured during sync. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "config = mcp"},
					&cli.StringFlag{Name: "mcp-annotations-title", Usage: "A human-readable title for the tool.", Category: "config = mcp"},
					&cli.BoolFlag{Name: "mcp-annotations-read-only-hint", Usage: "If true, the tool does not modify its environment.", Category: "config = mcp"},
					&cli.BoolFlag{Name: "mcp-annotations-destructive-hint", Usage: "If true, the tool may perform destructive updates to its environment. Only meaningful when read_only_hint is false.", Category: "config = mcp"},
					&cli.BoolFlag{Name: "mcp-annotations-idempotent-hint", Usage: "If true, calling the tool repeatedly with the same arguments has no additional effect. Only meaningful when read_only_hint is false.", Category: "config = mcp"},
					&cli.BoolFlag{Name: "mcp-annotations-open-world-hint", Usage: "If true, the tool may interact with an \"open world\" of external entities (e.g. web search); if false, its domain is closed.", Category: "config = mcp"},
					&cli.StringFlag{Name: "openapi", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "config = openapi"},
					&cli.StringFlag{Name: "openapi-path", Usage: "", Category: "config = openapi"},
					&cli.StringFlag{Name: "openapi-method", Usage: "", Category: "config = openapi"},
					&cli.StringFlag{Name: "bare", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "config = bare"},
					&cli.StringFlag{Name: "bare-always-set-result", Usage: "When set, the tool call's result is recorded immediately as this fixed text instead of parking the call to wait for externally supplied content. The….", Category: "config = bare"},
					&cli.StringFlag{Name: "llm-tool-name", Usage: "The name provided to the LLM, which may differ from the metadata.name on the tool. LLMs have specific length and format requirements, and tool set sources may…."},
					&cli.StringFlag{Name: "actions", Usage: "The tool's own actions. They apply after every rule on the tool set, so they win every conflict; the tool's result transforms run last. Only allowed on tools…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringSliceFlag{Name: "actions-parameter-action", Usage: "Pre-call actions, applied in order. A later action on the same parameter path wins. One YAML/JSON document per occurrence (literal, @path, or -)."},
					&cli.StringSliceFlag{Name: "actions-result-action", Usage: "Post-call actions, applied in order. Result transforms chain: each one reads the previous one's output. Not supported on bare tool sets. One YAML/JSON document per occurrence (literal, @path, or -)."},
					&cli.StringFlag{Name: "actions-widget-argument-exposure", Usage: "Whether matching tools expose their final call arguments in widget events. Unset means no opinion. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.BoolFlag{Name: "actions-widget-argument-exposure-enabled", Usage: ""},
					&cli.StringFlag{Name: "actions-auto-mode", Usage: "Optional automatic approval policy. Unset means no opinion. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringSliceFlag{Name: "actions-auto-mode-question", Usage: "key=value,... over question, threshold (repeatable; or a document)."},
					&cli.StringFlag{Name: "actions-auto-mode-passing-mode", Usage: "One of: all, none, most."},
					&cli.StringFlag{Name: "actions-auto-mode-failure-message", Usage: "Optional guidance returned to the agent when the decision thresholds fail. When empty, a default denial message is used. Client errors never use this message."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<tool-set-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<tool-set-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					_stdinInputs := []string{cmd.String("file"), cmd.String("metadata"), cmd.String("name"), cmd.String("external-id"), cmd.String("spec"), cmd.String("description"), cmd.String("config"), cmd.String("http"), cmd.String("http-path"), cmd.String("http-query"), cmd.String("http-request-body-template"), cmd.String("http-request-body-content-type"), cmd.String("mcp"), cmd.String("mcp-annotations"), cmd.String("mcp-annotations-title"), cmd.String("openapi"), cmd.String("openapi-path"), cmd.String("openapi-method"), cmd.String("bare"), cmd.String("bare-always-set-result"), cmd.String("llm-tool-name"), cmd.String("actions"), cmd.String("actions-widget-argument-exposure"), cmd.String("actions-auto-mode"), cmd.String("actions-auto-mode-failure-message")}
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("parameter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("http-header")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("actions-parameter-action")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("actions-result-action")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("actions-auto-mode-question")...)
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // tool-set-id
					var converted commands.ToolsCreateConversion
					if err := commands.ConvertToolsCreate(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.ToolSets().Tools().Create(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "retrieve",
				DisableSliceFlagSeparator: true,
				Usage:                     "Get a tool by ID",
				ArgsUsage:                 "<tool-set-id> <id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<tool-set-id> <id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<tool-set-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					pos0 := cmd.Args().Get(0) // tool-set-id
					pos1 := cmd.Args().Get(1) // id
					var converted commands.ToolsRetrieveConversion
					if err := commands.ConvertToolsRetrieve(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.ToolSets().Tools().Retrieve(ctx, pos0, pos1, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "delete",
				DisableSliceFlagSeparator: true,
				Usage:                     "Delete a tool",
				ArgsUsage:                 "<tool-set-id> <id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<tool-set-id> <id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<tool-set-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<id> must not be empty", 2)
					}
					_display := displayMode(cmd, "json")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					if _display != "json" && _display != "yaml" {
						return cli.Exit("this command has no displayable response; use --display json", 2)
					}
					pos0 := cmd.Args().Get(0) // tool-set-id
					pos1 := cmd.Args().Get(1) // id
					var converted commands.ToolsDeleteConversion
					if err := commands.ConvertToolsDelete(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					return client.ToolSets().Tools().Delete(ctx, pos0, pos1, &converted.Params)
				},
			},
			{
				Name:                      "update",
				DisableSliceFlagSeparator: true,
				Usage:                     "Update a tool",
				ArgsUsage:                 "<tool-set-id> <id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "metadata", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "name", Usage: "Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\")."},
					&cli.StringFlag{Name: "external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system)."},
					&cli.StringSliceFlag{Name: "label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document)."},
					&cli.StringFlag{Name: "spec", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "description", Usage: ""},
					&cli.BoolFlag{Name: "requires-approval", Usage: ""},
					&cli.StringSliceFlag{Name: "parameter", Usage: "The tool's JSON Schema, as handed to the LLM. Required, but may be the empty object `{}` for a tool that takes no arguments. Requiring it rather than…. KEY=VALUE, KEY:=JSON, or a YAML/JSON document (repeatable)."},
					&cli.StringFlag{Name: "config", Usage: "Configuration for this specific tool. Its transport is derived from the tool set adapter, while details such as endpoint and method are stored on the tool…. One of: http, mcp, openapi, bare; inferred from the arm's flags. Or a YAML/JSON document."},
					&cli.StringFlag{Name: "http", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "config = http"},
					&cli.StringFlag{Name: "http-request-method", Usage: "One of: get, post, put, patch, delete.", Category: "config = http"},
					&cli.StringFlag{Name: "http-path", Usage: "", Category: "config = http"},
					&cli.StringFlag{Name: "http-query", Usage: "", Category: "config = http"},
					&cli.StringSliceFlag{Name: "http-header", Usage: "KEY=VALUE (repeatable; or a document).", Category: "config = http"},
					&cli.StringFlag{Name: "http-request-body-template", Usage: "These are only used when the request method is a POST, PUT, or PATCH.", Category: "config = http"},
					&cli.StringFlag{Name: "http-request-body-content-type", Usage: "", Category: "config = http"},
					&cli.StringFlag{Name: "mcp", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "config = mcp"},
					&cli.StringFlag{Name: "mcp-annotations", Usage: "Tool behavior annotations from the MCP server, captured during sync. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "config = mcp"},
					&cli.StringFlag{Name: "mcp-annotations-title", Usage: "A human-readable title for the tool.", Category: "config = mcp"},
					&cli.BoolFlag{Name: "mcp-annotations-read-only-hint", Usage: "If true, the tool does not modify its environment.", Category: "config = mcp"},
					&cli.BoolFlag{Name: "mcp-annotations-destructive-hint", Usage: "If true, the tool may perform destructive updates to its environment. Only meaningful when read_only_hint is false.", Category: "config = mcp"},
					&cli.BoolFlag{Name: "mcp-annotations-idempotent-hint", Usage: "If true, calling the tool repeatedly with the same arguments has no additional effect. Only meaningful when read_only_hint is false.", Category: "config = mcp"},
					&cli.BoolFlag{Name: "mcp-annotations-open-world-hint", Usage: "If true, the tool may interact with an \"open world\" of external entities (e.g. web search); if false, its domain is closed.", Category: "config = mcp"},
					&cli.StringFlag{Name: "openapi", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "config = openapi"},
					&cli.StringFlag{Name: "openapi-path", Usage: "", Category: "config = openapi"},
					&cli.StringFlag{Name: "openapi-method", Usage: "", Category: "config = openapi"},
					&cli.StringFlag{Name: "bare", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "config = bare"},
					&cli.StringFlag{Name: "bare-always-set-result", Usage: "When set, the tool call's result is recorded immediately as this fixed text instead of parking the call to wait for externally supplied content. The….", Category: "config = bare"},
					&cli.StringFlag{Name: "llm-tool-name", Usage: "The name provided to the LLM, which may differ from the metadata.name on the tool. LLMs have specific length and format requirements, and tool set sources may…."},
					&cli.StringFlag{Name: "actions", Usage: "The tool's own actions. They apply after every rule on the tool set, so they win every conflict; the tool's result transforms run last. Only allowed on tools…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringSliceFlag{Name: "actions-parameter-action", Usage: "Pre-call actions, applied in order. A later action on the same parameter path wins. One YAML/JSON document per occurrence (literal, @path, or -)."},
					&cli.StringSliceFlag{Name: "actions-result-action", Usage: "Post-call actions, applied in order. Result transforms chain: each one reads the previous one's output. Not supported on bare tool sets. One YAML/JSON document per occurrence (literal, @path, or -)."},
					&cli.StringFlag{Name: "actions-widget-argument-exposure", Usage: "Whether matching tools expose their final call arguments in widget events. Unset means no opinion. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.BoolFlag{Name: "actions-widget-argument-exposure-enabled", Usage: ""},
					&cli.StringFlag{Name: "actions-auto-mode", Usage: "Optional automatic approval policy. Unset means no opinion. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringSliceFlag{Name: "actions-auto-mode-question", Usage: "key=value,... over question, threshold (repeatable; or a document)."},
					&cli.StringFlag{Name: "actions-auto-mode-passing-mode", Usage: "One of: all, none, most."},
					&cli.StringFlag{Name: "actions-auto-mode-failure-message", Usage: "Optional guidance returned to the agent when the decision thresholds fail. When empty, a default denial message is used. Client errors never use this message."},
					&cli.StringFlag{Name: "update-mask", Usage: ""},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<tool-set-id> <id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<tool-set-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					_stdinInputs := []string{cmd.String("file"), cmd.String("metadata"), cmd.String("name"), cmd.String("external-id"), cmd.String("spec"), cmd.String("description"), cmd.String("config"), cmd.String("http"), cmd.String("http-path"), cmd.String("http-query"), cmd.String("http-request-body-template"), cmd.String("http-request-body-content-type"), cmd.String("mcp"), cmd.String("mcp-annotations"), cmd.String("mcp-annotations-title"), cmd.String("openapi"), cmd.String("openapi-path"), cmd.String("openapi-method"), cmd.String("bare"), cmd.String("bare-always-set-result"), cmd.String("llm-tool-name"), cmd.String("actions"), cmd.String("actions-widget-argument-exposure"), cmd.String("actions-auto-mode"), cmd.String("actions-auto-mode-failure-message"), cmd.String("update-mask")}
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("parameter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("http-header")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("actions-parameter-action")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("actions-result-action")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("actions-auto-mode-question")...)
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // tool-set-id
					pos1 := cmd.Args().Get(1) // id
					var converted commands.ToolsUpdateConversion
					if err := commands.ConvertToolsUpdate(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.ToolSets().Tools().Update(ctx, pos0, pos1, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "omit",
				DisableSliceFlagSeparator: true,
				Usage:                     "Omit a tool",
				ArgsUsage:                 "<tool-set-id> <id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<tool-set-id> <id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<tool-set-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					pos0 := cmd.Args().Get(0) // tool-set-id
					pos1 := cmd.Args().Get(1) // id
					var converted commands.ToolsOmitConversion
					if err := commands.ConvertToolsOmit(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.ToolSets().Tools().Omit(ctx, pos0, pos1, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "restore",
				DisableSliceFlagSeparator: true,
				Usage:                     "Restore a tool",
				ArgsUsage:                 "<tool-set-id> <id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<tool-set-id> <id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<tool-set-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					pos0 := cmd.Args().Get(0) // tool-set-id
					pos1 := cmd.Args().Get(1) // id
					var converted commands.ToolsRestoreConversion
					if err := commands.ConvertToolsRestore(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.ToolSets().Tools().Restore(ctx, pos0, pos1, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
		},
	}
}
