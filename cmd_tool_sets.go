package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"

	commands "go.cadenya.com/cadenya-cli/internal/commands"
)

func toolSetsCommand() *cli.Command {
	return &cli.Command{
		Name:                      "tool-sets",
		DisableSliceFlagSeparator: true,
		Commands: []*cli.Command{
			{
				Name:                      "list",
				DisableSliceFlagSeparator: true,
				Usage:                     "List tool sets",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return"},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response"},
					&cli.StringFlag{Name: "prefix", Usage: "Filter expression (query param: prefix)"},
					&cli.StringFlag{Name: "query", Usage: "Free-form search query"},
					&cli.StringFlag{Name: "state", Usage: "Filter by tool set lifecycle state. Defaults to STATE_ACTIVE when unspecified; pass STATE_ARCHIVED to list archived tool sets. (one of: STATE_UNSPECIFIED, STATE_ACTIVE, STATE_ARCHIVED)"},
					&cli.StringFlag{Name: "labels", Usage: "Filters by metadata labels. Comma-separated key=value pairs, e.g. \"env=prod,team=ai\". A resource matches only if every pair matches exactly (AND semantics)."},
					&cli.StringFlag{Name: "sort-order", Usage: "Sort order for results (asc or desc by creation time)"},
					&cli.BoolFlag{Name: "include-info", Usage: "When set to true you may use more of your alloted API rate-limit"},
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
					if cmd.IsSet("state") && !isOneOf(cmd.String("state"), []string{"STATE_UNSPECIFIED", "STATE_ACTIVE", "STATE_ARCHIVED"}) {
						return cli.Exit(fmt.Sprintf("--state: invalid value %q (valid: STATE_UNSPECIFIED, STATE_ACTIVE, STATE_ARCHIVED)", cmd.String("state")), 2)
					}
					var converted commands.ToolSetsListConversion
					if err := commands.ConvertToolSetsList(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.ToolSets().List(ctx, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			{
				Name:                      "create",
				DisableSliceFlagSeparator: true,
				Usage:                     "Create a new tool set",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "metadata", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\")."},
					&cli.StringFlag{Name: "external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system)."},
					&cli.StringSliceFlag{Name: "label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document)."},
					&cli.StringFlag{Name: "spec", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "description", Usage: ""},
					&cli.StringFlag{Name: "adapter", Usage: "Required. One of: mcp, http, openapi, bare; inferred from the arm's flags. Or a YAML/JSON document."},
					&cli.StringFlag{Name: "mcp", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "adapter = mcp"},
					&cli.StringFlag{Name: "mcp-url", Usage: "", Category: "adapter = mcp"},
					&cli.StringSliceFlag{Name: "mcp-header", Usage: "KEY=VALUE (repeatable; or a document).", Category: "adapter = mcp"},
					&cli.StringFlag{Name: "mcp-include-tools", Usage: "Include/exclude with flat filters. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "adapter = mcp"},
					&cli.StringSliceFlag{Name: "mcp-include-tools-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "adapter = mcp"},
					&cli.StringFlag{Name: "mcp-include-tools-operator", Usage: "One of: and, or.", Category: "adapter = mcp"},
					&cli.StringFlag{Name: "mcp-exclude-tools", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "adapter = mcp"},
					&cli.StringSliceFlag{Name: "mcp-exclude-tools-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "adapter = mcp"},
					&cli.StringFlag{Name: "mcp-exclude-tools-operator", Usage: "One of: and, or.", Category: "adapter = mcp"},
					&cli.StringFlag{Name: "mcp-tool-approvals", Usage: "Setting for how to assign tool approval requirements when they are synced from an MCP server. One of: always, only; inferred from the arm's flags. Or a YAML/JSON document.", Category: "adapter = mcp"},
					&cli.BoolFlag{Name: "mcp-tool-approvals-always", Usage: "", Category: "mcp-tool-approvals = always"},
					&cli.StringFlag{Name: "mcp-tool-approvals-only", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "mcp-tool-approvals = only"},
					&cli.StringSliceFlag{Name: "mcp-tool-approvals-only-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "mcp-tool-approvals = only"},
					&cli.StringFlag{Name: "mcp-tool-approvals-only-operator", Usage: "One of: and, or.", Category: "mcp-tool-approvals = only"},
					&cli.StringFlag{Name: "mcp-just-in-time", Usage: "When enabled, tools are loaded from the MCP server just-in-time at objective creation using the objective's resolved secrets, instead of being synced ahead of…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "adapter = mcp"},
					&cli.BoolFlag{Name: "mcp-just-in-time-enabled", Usage: "", Category: "adapter = mcp"},
					&cli.BoolFlag{Name: "mcp-just-in-time-fail-objective-on-tool-list-error", Usage: "If set, an objective will automatically be failed if tools cannot be loaded in the initial stages of an objective being created. Tools are loaded….", Category: "adapter = mcp"},
					&cli.StringFlag{Name: "mcp-elicitation-timeout", Usage: "How long a tool call waits for a response when the server asks for input (an elicitation). When the time passes with no response, the tool call fails. Defaults….", Category: "adapter = mcp"},
					&cli.StringFlag{Name: "mcp-task-timeout", Usage: "How long a tool call waits when the server answers it with a long-running task. The time keeps running while the task waits for input. When it passes, the task….", Category: "adapter = mcp"},
					&cli.BoolFlag{Name: "mcp-skills-enabled", Usage: "Offer this server's skills to agents that use the tool set. The server must support the MCP skills extension; one that does not simply has no skills. Off by….", Category: "adapter = mcp"},
					&cli.StringFlag{Name: "http", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "adapter = http"},
					&cli.StringFlag{Name: "http-base-url", Usage: "Base URL for dispatching tool calls. May be templated. Two reference forms are supported, and they resolve in a single pass each so neither can inject into the….", Category: "adapter = http"},
					&cli.StringSliceFlag{Name: "http-header", Usage: "KEY=VALUE (repeatable; or a document).", Category: "adapter = http"},
					&cli.StringFlag{Name: "openapi", Usage: "Required. One of: url, upload-id; inferred from the arm's flags. Or a YAML/JSON document.", Category: "adapter = openapi"},
					&cli.StringFlag{Name: "openapi-url", Usage: "Required. URL to fetch the OpenAPI spec from. Synced automatically every hour.", Category: "openapi = url"},
					&cli.StringSliceFlag{Name: "openapi-header", Usage: "Headers sent when fetching the spec from a URL and when dispatching tool calls. KEY=VALUE (repeatable; or a document).", Category: "openapi = url"},
					&cli.StringFlag{Name: "openapi-include-tools", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "openapi = url"},
					&cli.StringSliceFlag{Name: "openapi-include-tools-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "openapi = url"},
					&cli.StringFlag{Name: "openapi-include-tools-operator", Usage: "One of: and, or.", Category: "openapi = url"},
					&cli.StringFlag{Name: "openapi-exclude-tools", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "openapi = url"},
					&cli.StringSliceFlag{Name: "openapi-exclude-tools-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "openapi = url"},
					&cli.StringFlag{Name: "openapi-exclude-tools-operator", Usage: "One of: and, or.", Category: "openapi = url"},
					&cli.StringFlag{Name: "openapi-tool-approvals", Usage: "One of: always, only; inferred from the arm's flags. Or a YAML/JSON document.", Category: "openapi = url"},
					&cli.BoolFlag{Name: "openapi-tool-approvals-always", Usage: "", Category: "openapi-tool-approvals = always"},
					&cli.StringFlag{Name: "openapi-tool-approvals-only", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "openapi-tool-approvals = only"},
					&cli.StringSliceFlag{Name: "openapi-tool-approvals-only-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "openapi-tool-approvals = only"},
					&cli.StringFlag{Name: "openapi-tool-approvals-only-operator", Usage: "One of: and, or.", Category: "openapi-tool-approvals = only"},
					&cli.StringFlag{Name: "openapi-base-url", Usage: "Base URL for dispatching tool calls. If set, overrides the server resolved from the spec's servers array. May be templated with the same two reference forms….", Category: "openapi = url"},
					&cli.StringFlag{Name: "openapi-server-name", Usage: "Name of the server entry in the spec's servers array (OpenAPI 3.2 server.name field). Used to select which server URL to dispatch to when base_url is not set.….", Category: "openapi = url"},
					&cli.StringFlag{Name: "openapi-upload-id", Usage: "Required. ID of a COMPLETE Upload containing the OpenAPI spec document.", Category: "openapi = upload-id"},
					&cli.StringFlag{Name: "bare", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "adapter = bare"},
					&cli.StringFlag{Name: "bare-content-timeout", Usage: "How long to wait for content to be set before the tool call errors. If unset, the call waits indefinitely. A duration string in seconds, such as \"3600s\".", Category: "adapter = bare"},
					&cli.StringSliceFlag{Name: "secret", Usage: "The tool set's secrets, identified by normalized name. Order has no meaning. Values are write-only; reads return names only. On create, the tool set and its…. key=value,... over name, value (repeatable; or a document). NAME=VALUE is also accepted."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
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
					_stdinInputs := []string{cmd.String("file"), cmd.String("metadata"), cmd.String("name"), cmd.String("external-id"), cmd.String("spec"), cmd.String("description"), cmd.String("adapter"), cmd.String("mcp"), cmd.String("mcp-url"), cmd.String("mcp-include-tools"), cmd.String("mcp-exclude-tools"), cmd.String("mcp-tool-approvals"), cmd.String("mcp-tool-approvals-only"), cmd.String("mcp-just-in-time"), cmd.String("mcp-elicitation-timeout"), cmd.String("mcp-task-timeout"), cmd.String("http"), cmd.String("http-base-url"), cmd.String("openapi"), cmd.String("openapi-url"), cmd.String("openapi-include-tools"), cmd.String("openapi-exclude-tools"), cmd.String("openapi-tool-approvals"), cmd.String("openapi-tool-approvals-only"), cmd.String("openapi-base-url"), cmd.String("openapi-server-name"), cmd.String("openapi-upload-id"), cmd.String("bare"), cmd.String("bare-content-timeout")}
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("mcp-header")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("mcp-include-tools-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("mcp-exclude-tools-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("mcp-tool-approvals-only-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("http-header")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("openapi-header")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("openapi-include-tools-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("openapi-exclude-tools-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("openapi-tool-approvals-only-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("secret")...)
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					var converted commands.ToolSetsCreateConversion
					if err := commands.ConvertToolSetsCreate(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.ToolSets().Create(ctx, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "retrieve",
				DisableSliceFlagSeparator: true,
				Usage:                     "Get a tool set by ID",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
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
					pos0 := cmd.Args().Get(0) // id
					var converted commands.ToolSetsRetrieveConversion
					if err := commands.ConvertToolSetsRetrieve(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.ToolSets().Retrieve(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "delete",
				DisableSliceFlagSeparator: true,
				Usage:                     "Delete a tool set",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<id> must not be empty", 2)
					}
					_display := displayMode(cmd, "json")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					if _display != "json" && _display != "yaml" {
						return cli.Exit("this command has no displayable response; use --display json", 2)
					}
					pos0 := cmd.Args().Get(0) // id
					var converted commands.ToolSetsDeleteConversion
					if err := commands.ConvertToolSetsDelete(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					return client.ToolSets().Delete(ctx, pos0, &converted.Params)
				},
			},
			{
				Name:                      "update",
				DisableSliceFlagSeparator: true,
				Usage:                     "Update a tool set",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "metadata", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "name", Usage: "Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\")."},
					&cli.StringFlag{Name: "external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system)."},
					&cli.StringSliceFlag{Name: "label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document)."},
					&cli.StringFlag{Name: "spec", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "description", Usage: ""},
					&cli.StringFlag{Name: "adapter", Usage: "One of: mcp, http, openapi, bare; inferred from the arm's flags. Or a YAML/JSON document."},
					&cli.StringFlag{Name: "mcp", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "adapter = mcp"},
					&cli.StringFlag{Name: "mcp-url", Usage: "", Category: "adapter = mcp"},
					&cli.StringSliceFlag{Name: "mcp-header", Usage: "KEY=VALUE (repeatable; or a document).", Category: "adapter = mcp"},
					&cli.StringFlag{Name: "mcp-include-tools", Usage: "Include/exclude with flat filters. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "adapter = mcp"},
					&cli.StringSliceFlag{Name: "mcp-include-tools-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "adapter = mcp"},
					&cli.StringFlag{Name: "mcp-include-tools-operator", Usage: "One of: and, or.", Category: "adapter = mcp"},
					&cli.StringFlag{Name: "mcp-exclude-tools", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "adapter = mcp"},
					&cli.StringSliceFlag{Name: "mcp-exclude-tools-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "adapter = mcp"},
					&cli.StringFlag{Name: "mcp-exclude-tools-operator", Usage: "One of: and, or.", Category: "adapter = mcp"},
					&cli.StringFlag{Name: "mcp-tool-approvals", Usage: "Setting for how to assign tool approval requirements when they are synced from an MCP server. One of: always, only; inferred from the arm's flags. Or a YAML/JSON document.", Category: "adapter = mcp"},
					&cli.BoolFlag{Name: "mcp-tool-approvals-always", Usage: "", Category: "mcp-tool-approvals = always"},
					&cli.StringFlag{Name: "mcp-tool-approvals-only", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "mcp-tool-approvals = only"},
					&cli.StringSliceFlag{Name: "mcp-tool-approvals-only-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "mcp-tool-approvals = only"},
					&cli.StringFlag{Name: "mcp-tool-approvals-only-operator", Usage: "One of: and, or.", Category: "mcp-tool-approvals = only"},
					&cli.StringFlag{Name: "mcp-just-in-time", Usage: "When enabled, tools are loaded from the MCP server just-in-time at objective creation using the objective's resolved secrets, instead of being synced ahead of…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "adapter = mcp"},
					&cli.BoolFlag{Name: "mcp-just-in-time-enabled", Usage: "", Category: "adapter = mcp"},
					&cli.BoolFlag{Name: "mcp-just-in-time-fail-objective-on-tool-list-error", Usage: "If set, an objective will automatically be failed if tools cannot be loaded in the initial stages of an objective being created. Tools are loaded….", Category: "adapter = mcp"},
					&cli.StringFlag{Name: "mcp-elicitation-timeout", Usage: "How long a tool call waits for a response when the server asks for input (an elicitation). When the time passes with no response, the tool call fails. Defaults….", Category: "adapter = mcp"},
					&cli.StringFlag{Name: "mcp-task-timeout", Usage: "How long a tool call waits when the server answers it with a long-running task. The time keeps running while the task waits for input. When it passes, the task….", Category: "adapter = mcp"},
					&cli.BoolFlag{Name: "mcp-skills-enabled", Usage: "Offer this server's skills to agents that use the tool set. The server must support the MCP skills extension; one that does not simply has no skills. Off by….", Category: "adapter = mcp"},
					&cli.StringFlag{Name: "http", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "adapter = http"},
					&cli.StringFlag{Name: "http-base-url", Usage: "Base URL for dispatching tool calls. May be templated. Two reference forms are supported, and they resolve in a single pass each so neither can inject into the….", Category: "adapter = http"},
					&cli.StringSliceFlag{Name: "http-header", Usage: "KEY=VALUE (repeatable; or a document).", Category: "adapter = http"},
					&cli.StringFlag{Name: "openapi", Usage: "One of: url, upload-id; inferred from the arm's flags. Or a YAML/JSON document.", Category: "adapter = openapi"},
					&cli.StringFlag{Name: "openapi-url", Usage: "URL to fetch the OpenAPI spec from. Synced automatically every hour.", Category: "openapi = url"},
					&cli.StringSliceFlag{Name: "openapi-header", Usage: "Headers sent when fetching the spec from a URL and when dispatching tool calls. KEY=VALUE (repeatable; or a document).", Category: "openapi = url"},
					&cli.StringFlag{Name: "openapi-include-tools", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "openapi = url"},
					&cli.StringSliceFlag{Name: "openapi-include-tools-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "openapi = url"},
					&cli.StringFlag{Name: "openapi-include-tools-operator", Usage: "One of: and, or.", Category: "openapi = url"},
					&cli.StringFlag{Name: "openapi-exclude-tools", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "openapi = url"},
					&cli.StringSliceFlag{Name: "openapi-exclude-tools-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "openapi = url"},
					&cli.StringFlag{Name: "openapi-exclude-tools-operator", Usage: "One of: and, or.", Category: "openapi = url"},
					&cli.StringFlag{Name: "openapi-tool-approvals", Usage: "One of: always, only; inferred from the arm's flags. Or a YAML/JSON document.", Category: "openapi = url"},
					&cli.BoolFlag{Name: "openapi-tool-approvals-always", Usage: "", Category: "openapi-tool-approvals = always"},
					&cli.StringFlag{Name: "openapi-tool-approvals-only", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "openapi-tool-approvals = only"},
					&cli.StringSliceFlag{Name: "openapi-tool-approvals-only-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "openapi-tool-approvals = only"},
					&cli.StringFlag{Name: "openapi-tool-approvals-only-operator", Usage: "One of: and, or.", Category: "openapi-tool-approvals = only"},
					&cli.StringFlag{Name: "openapi-base-url", Usage: "Base URL for dispatching tool calls. If set, overrides the server resolved from the spec's servers array. May be templated with the same two reference forms….", Category: "openapi = url"},
					&cli.StringFlag{Name: "openapi-server-name", Usage: "Name of the server entry in the spec's servers array (OpenAPI 3.2 server.name field). Used to select which server URL to dispatch to when base_url is not set.….", Category: "openapi = url"},
					&cli.StringFlag{Name: "openapi-upload-id", Usage: "ID of a COMPLETE Upload containing the OpenAPI spec document.", Category: "openapi = upload-id"},
					&cli.StringFlag{Name: "bare", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "adapter = bare"},
					&cli.StringFlag{Name: "bare-content-timeout", Usage: "How long to wait for content to be set before the tool call errors. If unset, the call waits indefinitely. A duration string in seconds, such as \"3600s\".", Category: "adapter = bare"},
					&cli.StringSliceFlag{Name: "secret", Usage: "The tool set's secrets, identified by normalized name. Order has no meaning. Values are write-only; reads return names only. On create, the tool set and its…. key=value,... over name, value (repeatable; or a document). NAME=VALUE is also accepted."},
					&cli.StringFlag{Name: "update-mask", Usage: ""},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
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
					_stdinInputs := []string{cmd.String("file"), cmd.String("metadata"), cmd.String("name"), cmd.String("external-id"), cmd.String("spec"), cmd.String("description"), cmd.String("adapter"), cmd.String("mcp"), cmd.String("mcp-url"), cmd.String("mcp-include-tools"), cmd.String("mcp-exclude-tools"), cmd.String("mcp-tool-approvals"), cmd.String("mcp-tool-approvals-only"), cmd.String("mcp-just-in-time"), cmd.String("mcp-elicitation-timeout"), cmd.String("mcp-task-timeout"), cmd.String("http"), cmd.String("http-base-url"), cmd.String("openapi"), cmd.String("openapi-url"), cmd.String("openapi-include-tools"), cmd.String("openapi-exclude-tools"), cmd.String("openapi-tool-approvals"), cmd.String("openapi-tool-approvals-only"), cmd.String("openapi-base-url"), cmd.String("openapi-server-name"), cmd.String("openapi-upload-id"), cmd.String("bare"), cmd.String("bare-content-timeout"), cmd.String("update-mask")}
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("mcp-header")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("mcp-include-tools-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("mcp-exclude-tools-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("mcp-tool-approvals-only-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("http-header")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("openapi-header")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("openapi-include-tools-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("openapi-exclude-tools-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("openapi-tool-approvals-only-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("secret")...)
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // id
					var converted commands.ToolSetsUpdateConversion
					if err := commands.ConvertToolSetsUpdate(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.ToolSets().Update(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "archive",
				DisableSliceFlagSeparator: true,
				Usage:                     "Archive a tool set",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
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
					pos0 := cmd.Args().Get(0) // id
					var converted commands.ToolSetsArchiveConversion
					if err := commands.ConvertToolSetsArchive(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.ToolSets().Archive(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "sync",
				DisableSliceFlagSeparator: true,
				Usage:                     "Sync a tool set",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<id> must not be empty", 2)
					}
					_display := displayMode(cmd, "json")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					if _display != "json" && _display != "yaml" {
						return cli.Exit("this command has no displayable response; use --display json", 2)
					}
					pos0 := cmd.Args().Get(0) // id
					var converted commands.ToolSetsSyncConversion
					if err := commands.ConvertToolSetsSync(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					return client.ToolSets().Sync(ctx, pos0, &converted.Params)
				},
			},
			{
				Name:                      "unarchive",
				DisableSliceFlagSeparator: true,
				Usage:                     "Unarchive a tool set",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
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
					pos0 := cmd.Args().Get(0) // id
					var converted commands.ToolSetsUnarchiveConversion
					if err := commands.ConvertToolSetsUnarchive(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.ToolSets().Unarchive(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "list-events",
				DisableSliceFlagSeparator: true,
				Usage:                     "List tool set events",
				ArgsUsage:                 "<tool-set-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return"},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response"},
					&cli.StringFlag{Name: "sort-order", Usage: "Sort order for results (asc or desc by creation time)"},
					&cli.BoolFlag{Name: "include-info", Usage: "When set to true you may use more of your alloted API rate-limit"},
					&cli.StringFlag{Name: "labels", Usage: "Filters by metadata labels. Comma-separated key=value pairs, e.g. \"env=prod,team=ai\". A resource matches only if every pair matches exactly (AND semantics)."},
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
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					pos0 := cmd.Args().Get(0) // tool-set-id
					var converted commands.ToolSetsListEventsConversion
					if err := commands.ConvertToolSetsListEvents(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.ToolSets().ListEvents(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			{
				Name:                      "retrieve-open-api-spec",
				DisableSliceFlagSeparator: true,
				Usage:                     "Get consumed OpenAPI spec",
				ArgsUsage:                 "<tool-set-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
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
					if _display != "json" && _display != "yaml" {
						return cli.Exit("no display columns apply to this command; use --display json or yaml", 2)
					}
					_columns := []displayColumn(nil)
					pos0 := cmd.Args().Get(0) // tool-set-id
					var converted commands.ToolSetsRetrieveOpenAPISpecConversion
					if err := commands.ConvertToolSetsRetrieveOpenAPISpec(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.ToolSets().RetrieveOpenAPISpec(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "list-usage",
				DisableSliceFlagSeparator: true,
				Usage:                     "List tool set usage",
				ArgsUsage:                 "<tool-set-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "tool-id", Usage: "When set, lists only variations with a direct assignment of this individual tool. When unset, lists variations assigned the whole tool set. The tool must…"},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return"},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response"},
					&cli.StringFlag{Name: "sort-order", Usage: "Sort order for results (asc or desc by assignment creation time)"},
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
					_columns := []displayColumn{{header: "ASSIGNED", path: []string{"assignedAt"}}}
					pos0 := cmd.Args().Get(0) // tool-set-id
					var converted commands.ToolSetsListUsageConversion
					if err := commands.ConvertToolSetsListUsage(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.ToolSets().ListUsage(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			toolSetRulesCommand(),
			toolSetSecretsCommand(),
			toolsCommand(),
		},
	}
}
