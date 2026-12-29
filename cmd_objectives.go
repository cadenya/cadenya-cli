package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"

	commands "go.cadenya.com/cadenya-cli/internal/commands"

	sdk "go.cadenya.com/cadenya-go"
)

func objectivesCommand() *cli.Command {
	return &cli.Command{
		Name:                      "objectives",
		DisableSliceFlagSeparator: true,
		Commands: []*cli.Command{
			{
				Name:                      "list",
				DisableSliceFlagSeparator: true,
				Usage:                     "List objectives",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return"},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response"},
					&cli.StringFlag{Name: "agent-id", Usage: "Agent ID for filtering"},
					&cli.StringFlag{Name: "parent-objective-id", Usage: "Optional filters"},
					&cli.StringFlag{Name: "state", Usage: "Filter by state (one of: OBJECTIVE_STATE_UNSPECIFIED, OBJECTIVE_STATE_PENDING, OBJECTIVE_STATE_RUNNING, OBJECTIVE_STATE_WAITING, OBJECTIVE_STATE_FAILED, OBJECTIVE_STATE_CANCELLED, OBJECTIVE_STATE_FINALIZED, OBJECTIVE_STATE_TIMED_OUT, OBJECTIVE_STATE_INTERRUPTING, OBJECTIVE_STATE_IDLE)"},
					&cli.StringFlag{Name: "profile-id"},
					&cli.StringFlag{Name: "sort-order", Usage: "Sort order for results (asc or desc by creation time)"},
					&cli.BoolFlag{Name: "include-info", Usage: "When set to true you may use more of your alloted API rate-limit"},
					&cli.StringFlag{Name: "agent-schedule-id", Usage: "Filter to objectives produced by a specific AgentSchedule. Accepts canonical as_… form or external_id:<value> form."},
					&cli.StringFlag{Name: "labels", Usage: "Filters by metadata labels. Comma-separated key=value pairs, e.g. \"env=prod,team=ai\". A resource matches only if every pair matches exactly (AND semantics)."},
					&cli.StringFlag{Name: "tenant-id", Usage: "Filter to objectives associated with a tenant. Accepts the canonical `tenant_…` form or the `external_id:<value>` form."},
					&cli.StringFlag{Name: "subject-id", Usage: "Filter to objectives associated with a subject. Accepts the canonical `subj_…` form or the `external_id:<value>` form; the external_id form is scoped within…"},
					&cli.StringFlag{Name: "widget-id", Usage: "Filter to objectives whose conversation ran through a widget. Accepts the canonical `wgt_…` form or the `external_id:<value>` form."},
					&cli.StringFlag{Name: "widget-session-id", Usage: "Filter to objectives created by a specific widget session."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 0 {
						return cli.Exit(fmt.Sprintf("unexpected positional arguments: %v", cmd.Args().Slice()), 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					if cmd.IsSet("state") && !isOneOf(cmd.String("state"), []string{"OBJECTIVE_STATE_UNSPECIFIED", "OBJECTIVE_STATE_PENDING", "OBJECTIVE_STATE_RUNNING", "OBJECTIVE_STATE_WAITING", "OBJECTIVE_STATE_FAILED", "OBJECTIVE_STATE_CANCELLED", "OBJECTIVE_STATE_FINALIZED", "OBJECTIVE_STATE_TIMED_OUT", "OBJECTIVE_STATE_INTERRUPTING", "OBJECTIVE_STATE_IDLE"}) {
						return cli.Exit(fmt.Sprintf("--state: invalid value %q (valid: OBJECTIVE_STATE_UNSPECIFIED, OBJECTIVE_STATE_PENDING, OBJECTIVE_STATE_RUNNING, OBJECTIVE_STATE_WAITING, OBJECTIVE_STATE_FAILED, OBJECTIVE_STATE_CANCELLED, OBJECTIVE_STATE_FINALIZED, OBJECTIVE_STATE_TIMED_OUT, OBJECTIVE_STATE_INTERRUPTING, OBJECTIVE_STATE_IDLE)", cmd.String("state")), 2)
					}
					var converted commands.ObjectivesListConversion
					if err := commands.ConvertObjectivesList(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.Objectives().List(ctx, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			{
				Name:                      "create",
				DisableSliceFlagSeparator: true,
				Usage:                     "Create a new objective",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.StringFlag{Name: "agent-id", Usage: "Required."},
					&cli.StringFlag{Name: "variation-id", Usage: "Optional explicit variation selection. Overrides the agent's variation_selection_mode."},
					&cli.StringFlag{Name: "metadata", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringSliceFlag{Name: "label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document)."},
					&cli.StringFlag{Name: "external-id", Usage: "External ID for the operation (e.g., a workflow ID from an external system)."},
					&cli.StringSliceFlag{Name: "system-prompt-data", Usage: "Arbitrary data rendered into the selected variation's system_prompt_template (liquid) to produce the objective's system prompt. If the agent has a…. KEY=VALUE, KEY:=JSON, or a YAML/JSON document (repeatable)."},
					&cli.StringFlag{Name: "first-user-message", Usage: "Optional explicit first user message for the LLM chat history. When not set, the selected variation's first_user_message_template is rendered with…."},
					&cli.StringSliceFlag{Name: "secret", Usage: "Secrets that can be used in the headers for tool calls using the secret interpolation format. key=value,... over name, value, sub-agent-inheritance (repeatable; or a document)."},
					&cli.StringSliceFlag{Name: "memory-cascade", Usage: "Memory layers/entries layered over the baseline cascade inherited from the selected variation — element-level rules over inherited styles, in CSS terms.…. key=value,... over memory-layer-id, memory-entry-id (repeatable; or a document)."},
					&cli.StringSliceFlag{Name: "first-user-message-data", Usage: "Arbitrary data rendered into the selected variation's first_user_message_template (liquid) to produce the first user message. Separate from…. KEY=VALUE, KEY:=JSON, or a YAML/JSON document (repeatable)."},
					&cli.StringFlag{Name: "episodic-memory", Usage: "If the agent variation that is selected has episodic memory enabled, then this key is used to create/update a memory layer specific to the episodic memory. The…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "episodic-memory-key", Usage: "The caller-supplied episodic key. Objectives created with the same key (for the same agent, tenant and subject) share one episodic memory layer. Empty on a…."},
					&cli.StringFlag{Name: "tenant", Usage: "Optional tenant assertion — the customer's org/company identifier for the end user this objective serves. Upserts the tenant record in the workspace and…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "tenant-id", Usage: "The tenant identifier in the customer's namespace (e.g. \"acme-corp\"). Stored as the tenant record's external_id; stable across requests."},
					&cli.StringFlag{Name: "tenant-name", Usage: "Optional human-readable name for the tenant. Updates the tenant record's name on every assertion that provides it."},
					&cli.StringFlag{Name: "subject", Usage: "Optional subject assertion — the person within the tenant this objective serves. Requires `tenant`; a subject asserted without a tenant is rejected with…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "subject-id", Usage: "The subject identifier in the customer's namespace (e.g. their user id). Stored as the subject record's external_id; unique within the tenant."},
					&cli.StringFlag{Name: "subject-name", Usage: "Optional human-readable name for the subject. Updates the subject record's name on every assertion that provides it."},
					&cli.StringSliceFlag{Name: "pinned-parameter", Usage: "Parameters forced onto this objective's tool calls. A pinned parameter is removed from the tool schema the LLM sees, and its value is always overwritten…. KEY=VALUE (repeatable; or a document)."},
					&cli.StringFlag{Name: "client-tools", Usage: "Tools the caller defines and executes for this objective. Each definition is upserted into the agent's client tools tool set, and only the definitions listed…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringSliceFlag{Name: "client-tools-definition", Usage: "The tool definitions. Names must be unique within the list. One YAML/JSON document per occurrence (literal, @path, or -)."},
					&cli.StringFlag{Name: "system-prompt", Usage: "Replaces the selected variation's system_prompt_template for this objective only. Rendered as Liquid with system_prompt_data (for example, {{…."},
					&cli.StringFlag{Name: "sub-agent-inheritance", Usage: "Whether the sub-agents this objective starts receive its pinned_parameters and system_prompt_data. Unset means none do. A sub-agent that receives them gets a…. One of: none, direct, all."},
					&cli.StringFlag{Name: "tracing-context", Usage: "The caller's trace context. When the workspace exports telemetry, each iteration's trace links to the caller's span, so the objective can be found from the…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "tracing-context-traceparent", Usage: "The W3C traceparent header value: version, trace ID, span ID and flags."},
					&cli.StringFlag{Name: "tracing-context-tracestate", Usage: "The W3C tracestate header value. Passed along unchanged on the link."},
					&cli.StringFlag{Name: "tracing-context-baggage", Usage: "The W3C baggage header value. Stored with the objective."},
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
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					_stdinInputs := []string{cmd.String("file"), cmd.String("agent-id"), cmd.String("variation-id"), cmd.String("metadata"), cmd.String("external-id"), cmd.String("first-user-message"), cmd.String("episodic-memory"), cmd.String("episodic-memory-key"), cmd.String("tenant"), cmd.String("tenant-id"), cmd.String("tenant-name"), cmd.String("subject"), cmd.String("subject-id"), cmd.String("subject-name"), cmd.String("client-tools"), cmd.String("system-prompt"), cmd.String("tracing-context"), cmd.String("tracing-context-traceparent"), cmd.String("tracing-context-tracestate"), cmd.String("tracing-context-baggage")}
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("system-prompt-data")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("secret")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("memory-cascade")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("first-user-message-data")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("pinned-parameter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("client-tools-definition")...)
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					var converted commands.ObjectivesCreateConversion
					if err := commands.ConvertObjectivesCreate(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Objectives().Create(ctx, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "retrieve",
				DisableSliceFlagSeparator: true,
				Usage:                     "Get an objective by ID",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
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
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					pos0 := cmd.Args().Get(0) // id
					var converted commands.ObjectivesRetrieveConversion
					if err := commands.ConvertObjectivesRetrieve(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Objectives().Retrieve(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "list-context-windows",
				DisableSliceFlagSeparator: true,
				Usage:                     "List objective context windows",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return"},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response"},
					&cli.BoolFlag{Name: "include-info", Usage: "When set to true you may use more of your alloted API rate-limit"},
					&cli.StringFlag{Name: "labels", Usage: "Filters by metadata labels. Comma-separated key=value pairs, e.g. \"env=prod,team=ai\". A resource matches only if every pair matches exactly (AND semantics)."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesListContextWindowsConversion
					if err := commands.ConvertObjectivesListContextWindows(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.Objectives().ListContextWindows(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			{
				Name:                      "retrieve-diagnostics",
				DisableSliceFlagSeparator: true,
				Usage:                     "Get objective context usage",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					if _display != "json" && _display != "yaml" {
						return cli.Exit("no display columns apply to this command; use --display json or yaml", 2)
					}
					_columns := []displayColumn(nil)
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesRetrieveDiagnosticsConversion
					if err := commands.ConvertObjectivesRetrieveDiagnostics(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Objectives().RetrieveDiagnostics(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "list-elicitations",
				DisableSliceFlagSeparator: true,
				Usage:                     "List objective elicitations",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return"},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response"},
					&cli.StringFlag{Name: "tool-call-id", Usage: "Filter by the tool call that is waiting on the elicitations"},
					&cli.StringFlag{Name: "state", Usage: "Filter by elicitation state. Useful for polling the elicitations that still need a response (OBJECTIVE_ELICITATION_STATE_PENDING). (one of: OBJECTIVE_ELICITATION_STATE_UNSPECIFIED, OBJECTIVE_ELICITATION_STATE_CREATED, OBJECTIVE_ELICITATION_STATE_PENDING, OBJECTIVE_ELICITATION_STATE_RESPONDED, OBJECTIVE_ELICITATION_STATE_EXPIRED, OBJECTIVE_ELICITATION_STATE_CANCELLED)"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					if cmd.IsSet("state") && !isOneOf(cmd.String("state"), []string{"OBJECTIVE_ELICITATION_STATE_UNSPECIFIED", "OBJECTIVE_ELICITATION_STATE_CREATED", "OBJECTIVE_ELICITATION_STATE_PENDING", "OBJECTIVE_ELICITATION_STATE_RESPONDED", "OBJECTIVE_ELICITATION_STATE_EXPIRED", "OBJECTIVE_ELICITATION_STATE_CANCELLED"}) {
						return cli.Exit(fmt.Sprintf("--state: invalid value %q (valid: OBJECTIVE_ELICITATION_STATE_UNSPECIFIED, OBJECTIVE_ELICITATION_STATE_CREATED, OBJECTIVE_ELICITATION_STATE_PENDING, OBJECTIVE_ELICITATION_STATE_RESPONDED, OBJECTIVE_ELICITATION_STATE_EXPIRED, OBJECTIVE_ELICITATION_STATE_CANCELLED)", cmd.String("state")), 2)
					}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesListElicitationsConversion
					if err := commands.ConvertObjectivesListElicitations(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.Objectives().ListElicitations(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			{
				Name:                      "retrieve-elicitation",
				DisableSliceFlagSeparator: true,
				Usage:                     "Get an objective elicitation by ID",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.StringFlag{Name: "elicitation-id", Usage: "Required. The ID of the elicitation to retrieve"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					_missing := []string{}
					if !cmd.IsSet("elicitation-id") {
						_missing = append(_missing, "--elicitation-id")
					}
					if len(_missing) > 0 {
						return cli.Exit("required flag(s) not set: "+strings.Join(_missing, ", "), 2)
					}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesRetrieveElicitationConversion
					if err := commands.ConvertObjectivesRetrieveElicitation(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Objectives().RetrieveElicitation(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "respond-to-elicitation",
				DisableSliceFlagSeparator: true,
				Usage:                     "Respond to an elicitation",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.StringFlag{Name: "elicitation-id", Usage: "Required. The ID of the elicitation to respond to"},
					&cli.StringFlag{Name: "action", Usage: "Required. The responder's choice. One of: accept, decline, cancel."},
					&cli.StringSliceFlag{Name: "content", Usage: "The input to submit. Required when action is ELICITATION_ACTION_ACCEPT and must match the elicitation's requested schema. Must be unset for any other action. KEY=VALUE, KEY:=JSON, or a YAML/JSON document (repeatable)."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					_missing := []string{}
					if !cmd.IsSet("elicitation-id") {
						_missing = append(_missing, "--elicitation-id")
					}
					if len(_missing) > 0 {
						return cli.Exit("required flag(s) not set: "+strings.Join(_missing, ", "), 2)
					}
					_stdinInputs := []string{cmd.String("file")}
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("content")...)
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesRespondToElicitationConversion
					if err := commands.ConvertObjectivesRespondToElicitation(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Objectives().RespondToElicitation(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "list-events",
				DisableSliceFlagSeparator: true,
				Usage:                     "List objective events",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return"},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response"},
					&cli.StringFlag{Name: "sort-order", Usage: "Sort order for results (asc or desc by event sequence)"},
					&cli.BoolFlag{Name: "include-info", Usage: "When set to true you may use more of your alloted API rate-limit"},
					&cli.StringFlag{Name: "window-id", Usage: "Optional context window ID to filter events by"},
					&cli.StringFlag{Name: "since-event-id", Usage: "Optional event ID to list from. Returns the events after it in sequence order (before it when sort_order is desc)."},
					&cli.StringFlag{Name: "labels", Usage: "Filters by metadata labels. Comma-separated key=value pairs, e.g. \"env=prod,team=ai\". A resource matches only if every pair matches exactly (AND semantics)."},
					&cli.StringFlag{Name: "judgement-feedback-id", Usage: "Return only conversation events from the window and inclusive sequence cutoff used to produce this objective's judge feedback."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "TYPE", path: []string{"data", "type"}}, {header: "WINDOW", path: []string{"contextWindowId"}}, {header: "DATA", path: []string{"data"}, truncate: 30}}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesListEventsConversion
					if err := commands.ConvertObjectivesListEvents(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.Objectives().ListEvents(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			{
				Name:                      "stream-events",
				DisableSliceFlagSeparator: true,
				Usage:                     "Stream objective events",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.BoolFlag{Name: "include-deltas", Usage: "Also stream transient assistantMessageDelta and reasoningDelta events: text fragments as the model generates them, ahead of the durable assistantMessage and…"},
					&cli.StringFlag{Name: "last-event-id", Usage: "Resume the stream after this event id (an explicitly empty value clears the checkpoint)"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "json")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					if _display != "json" {
						return cli.Exit("streaming commands support only --display json (one JSON document per event)", 2)
					}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesStreamEventsConversion
					if err := commands.ConvertObjectivesStreamEvents(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					streamOpts := []sdk.RequestOption(nil)
					if cmd.IsSet("last-event-id") {
						streamOpts = append(streamOpts, sdk.WithLastEventID(cmd.String("last-event-id")))
					}
					stream, err := client.Objectives().StreamEvents(ctx, pos0, &converted.Params, streamOpts...)
					if err != nil {
						return err
					}
					defer stream.Close()
					for stream.Next() {
						if err := printJSONLine(stream.Current()); err != nil {
							return err
						}
					}
					return stream.Err()
				},
			},
			{
				Name:                      "list-feedback",
				DisableSliceFlagSeparator: true,
				Usage:                     "List feedback for an objective",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return"},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response"},
					&cli.StringFlag{Name: "labels", Usage: "Filters by metadata labels. Comma-separated key=value pairs, e.g. \"env=prod,team=ai\". A resource matches only if every pair matches exactly (AND semantics)."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesListFeedbackConversion
					if err := commands.ConvertObjectivesListFeedback(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.Objectives().ListFeedback(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			{
				Name:                      "create-feedback",
				DisableSliceFlagSeparator: true,
				Usage:                     "Submit feedback for an objective",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.StringFlag{Name: "metadata", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringSliceFlag{Name: "label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document)."},
					&cli.StringFlag{Name: "external-id", Usage: "External ID for the operation (e.g., a workflow ID from an external system)."},
					&cli.StringFlag{Name: "data", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.Float32Flag{Name: "data-score", Usage: "A score between -1.0 and 1.0 representing the quality of the objective's execution. -1.0 is the worst possible score, 0.0 is neutral, and 1.0 is the best."},
					&cli.StringFlag{Name: "data-comment", Usage: "Optional human-readable comment explaining the feedback."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					_stdinInputs := []string{cmd.String("file"), cmd.String("metadata"), cmd.String("external-id"), cmd.String("data"), cmd.String("data-comment")}
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("label")...)
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesCreateFeedbackConversion
					if err := commands.ConvertObjectivesCreateFeedback(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Objectives().CreateFeedback(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "list-queued-actions",
				DisableSliceFlagSeparator: true,
				Usage:                     "List objective queued actions",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return"},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response"},
					&cli.StringFlag{Name: "state", Usage: "Only return actions in this state. When unset, actions in every state are returned. (one of: STATE_UNSPECIFIED, STATE_QUEUED, STATE_SENT, STATE_REMOVED, STATE_DISCARDED)"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					if cmd.IsSet("state") && !isOneOf(cmd.String("state"), []string{"STATE_UNSPECIFIED", "STATE_QUEUED", "STATE_SENT", "STATE_REMOVED", "STATE_DISCARDED"}) {
						return cli.Exit(fmt.Sprintf("--state: invalid value %q (valid: STATE_UNSPECIFIED, STATE_QUEUED, STATE_SENT, STATE_REMOVED, STATE_DISCARDED)", cmd.String("state")), 2)
					}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesListQueuedActionsConversion
					if err := commands.ConvertObjectivesListQueuedActions(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.Objectives().ListQueuedActions(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			{
				Name:                      "remove-queued-action",
				DisableSliceFlagSeparator: true,
				Usage:                     "Remove a queued action",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.StringFlag{Name: "queued-action-id", Usage: "Required. The ID of the queued action to remove."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					_missing := []string{}
					if !cmd.IsSet("queued-action-id") {
						_missing = append(_missing, "--queued-action-id")
					}
					if len(_missing) > 0 {
						return cli.Exit("required flag(s) not set: "+strings.Join(_missing, ", "), 2)
					}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesRemoveQueuedActionConversion
					if err := commands.ConvertObjectivesRemoveQueuedAction(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Objectives().RemoveQueuedAction(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "list-skills",
				DisableSliceFlagSeparator: true,
				Usage:                     "List objective skills",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return"},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "NAME", path: []string{"metadata", "name"}}}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesListSkillsConversion
					if err := commands.ConvertObjectivesListSkills(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.Objectives().ListSkills(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			{
				Name:                      "retrieve-skill",
				DisableSliceFlagSeparator: true,
				Usage:                     "Get an objective skill",
				ArgsUsage:                 "<objective-id> <skill-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<objective-id> <skill-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<skill-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "NAME", path: []string{"metadata", "name"}}}
					pos0 := cmd.Args().Get(0) // objective-id
					pos1 := cmd.Args().Get(1) // skill-id
					var converted commands.ObjectivesRetrieveSkillConversion
					if err := commands.ConvertObjectivesRetrieveSkill(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Objectives().RetrieveSkill(ctx, pos0, pos1, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "list-tool-calls",
				DisableSliceFlagSeparator: true,
				Usage:                     "List objective tool calls",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return"},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response"},
					&cli.StringFlag{Name: "status", Usage: "Filter by tool call status (one of: TOOL_CALL_STATUS_UNSPECIFIED, TOOL_CALL_STATUS_AUTO_APPROVED, TOOL_CALL_STATUS_WAITING_FOR_APPROVAL, TOOL_CALL_STATUS_APPROVED, TOOL_CALL_STATUS_DENIED)"},
					&cli.BoolFlag{Name: "include-info", Usage: "When set to true you may use more of your alloted API rate-limit"},
					&cli.StringFlag{Name: "execution-status", Usage: "Filter by tool call execution status. Useful for reverse-harness polling of bare tool calls waiting for externally supplied content… (one of: TOOL_CALL_EXECUTION_STATUS_UNSPECIFIED, TOOL_CALL_EXECUTION_STATUS_PENDING, TOOL_CALL_EXECUTION_STATUS_RUNNING, TOOL_CALL_EXECUTION_STATUS_COMPLETED, TOOL_CALL_EXECUTION_STATUS_ERRORED, TOOL_CALL_EXECUTION_STATUS_WAITING_FOR_CONTENT, TOOL_CALL_EXECUTION_STATUS_INTERRUPTED, TOOL_CALL_EXECUTION_STATUS_WAITING_FOR_INPUT, TOOL_CALL_EXECUTION_STATUS_WAITING_FOR_TASK)"},
					&cli.StringFlag{Name: "labels", Usage: "Filters by metadata labels. Comma-separated key=value pairs, e.g. \"env=prod,team=ai\". A resource matches only if every pair matches exactly (AND semantics)."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATUS", path: []string{"status"}}, {header: "EXECUTION", path: []string{"executionStatus"}}}
					if cmd.IsSet("status") && !isOneOf(cmd.String("status"), []string{"TOOL_CALL_STATUS_UNSPECIFIED", "TOOL_CALL_STATUS_AUTO_APPROVED", "TOOL_CALL_STATUS_WAITING_FOR_APPROVAL", "TOOL_CALL_STATUS_APPROVED", "TOOL_CALL_STATUS_DENIED"}) {
						return cli.Exit(fmt.Sprintf("--status: invalid value %q (valid: TOOL_CALL_STATUS_UNSPECIFIED, TOOL_CALL_STATUS_AUTO_APPROVED, TOOL_CALL_STATUS_WAITING_FOR_APPROVAL, TOOL_CALL_STATUS_APPROVED, TOOL_CALL_STATUS_DENIED)", cmd.String("status")), 2)
					}
					if cmd.IsSet("execution-status") && !isOneOf(cmd.String("execution-status"), []string{"TOOL_CALL_EXECUTION_STATUS_UNSPECIFIED", "TOOL_CALL_EXECUTION_STATUS_PENDING", "TOOL_CALL_EXECUTION_STATUS_RUNNING", "TOOL_CALL_EXECUTION_STATUS_COMPLETED", "TOOL_CALL_EXECUTION_STATUS_ERRORED", "TOOL_CALL_EXECUTION_STATUS_WAITING_FOR_CONTENT", "TOOL_CALL_EXECUTION_STATUS_INTERRUPTED", "TOOL_CALL_EXECUTION_STATUS_WAITING_FOR_INPUT", "TOOL_CALL_EXECUTION_STATUS_WAITING_FOR_TASK"}) {
						return cli.Exit(fmt.Sprintf("--execution-status: invalid value %q (valid: TOOL_CALL_EXECUTION_STATUS_UNSPECIFIED, TOOL_CALL_EXECUTION_STATUS_PENDING, TOOL_CALL_EXECUTION_STATUS_RUNNING, TOOL_CALL_EXECUTION_STATUS_COMPLETED, TOOL_CALL_EXECUTION_STATUS_ERRORED, TOOL_CALL_EXECUTION_STATUS_WAITING_FOR_CONTENT, TOOL_CALL_EXECUTION_STATUS_INTERRUPTED, TOOL_CALL_EXECUTION_STATUS_WAITING_FOR_INPUT, TOOL_CALL_EXECUTION_STATUS_WAITING_FOR_TASK)", cmd.String("execution-status")), 2)
					}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesListToolCallsConversion
					if err := commands.ConvertObjectivesListToolCalls(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.Objectives().ListToolCalls(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			{
				Name:                      "retrieve-tool-call",
				DisableSliceFlagSeparator: true,
				Usage:                     "Get an objective tool call by ID",
				ArgsUsage:                 "<objective-id> <tool-call-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<objective-id> <tool-call-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<tool-call-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					pos0 := cmd.Args().Get(0) // objective-id
					pos1 := cmd.Args().Get(1) // tool-call-id
					var converted commands.ObjectivesRetrieveToolCallConversion
					if err := commands.ConvertObjectivesRetrieveToolCall(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Objectives().RetrieveToolCall(ctx, pos0, pos1, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "approve-tool-call",
				DisableSliceFlagSeparator: true,
				Usage:                     "Approve a tool call",
				ArgsUsage:                 "<objective-id> <tool-call-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<objective-id> <tool-call-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<tool-call-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					pos0 := cmd.Args().Get(0) // objective-id
					pos1 := cmd.Args().Get(1) // tool-call-id
					var converted commands.ObjectivesApproveToolCallConversion
					if err := commands.ConvertObjectivesApproveToolCall(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Objectives().ApproveToolCall(ctx, pos0, pos1, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "deny-tool-call",
				DisableSliceFlagSeparator: true,
				Usage:                     "Deny a tool call",
				ArgsUsage:                 "<objective-id> <tool-call-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.StringFlag{Name: "memo", Usage: "A memo to associate to the tool call denial. Use a memo to steer the LLM to a different decision or usage of the tool."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<objective-id> <tool-call-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<tool-call-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					_stdinInputs := []string{cmd.String("file"), cmd.String("memo")}
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // objective-id
					pos1 := cmd.Args().Get(1) // tool-call-id
					var converted commands.ObjectivesDenyToolCallConversion
					if err := commands.ConvertObjectivesDenyToolCall(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Objectives().DenyToolCall(ctx, pos0, pos1, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "set-tool-call-content",
				DisableSliceFlagSeparator: true,
				Usage:                     "Set a bare tool call's content",
				ArgsUsage:                 "<objective-id> <tool-call-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.StringSliceFlag{Name: "content", Usage: "Required. The content to set on the tool call. Mirrors ObjectiveToolCallResult.ContentBlock but writable: media blocks carry raw data on input where the result-side…. One YAML/JSON document per occurrence (literal, @path, or -)."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<objective-id> <tool-call-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<tool-call-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					_stdinInputs := []string{cmd.String("file")}
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("content")...)
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // objective-id
					pos1 := cmd.Args().Get(1) // tool-call-id
					var converted commands.ObjectivesSetToolCallContentConversion
					if err := commands.ConvertObjectivesSetToolCallContent(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Objectives().SetToolCallContent(ctx, pos0, pos1, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "list-tools",
				DisableSliceFlagSeparator: true,
				Usage:                     "List objective tools",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return"},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "NAME", path: []string{"metadata", "name"}}}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesListToolsConversion
					if err := commands.ConvertObjectivesListTools(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.Objectives().ListTools(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			{
				Name:                      "cancel",
				DisableSliceFlagSeparator: true,
				Usage:                     "Cancel an objective",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.StringFlag{Name: "reason", Usage: "Optional reason for cancellation."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					_stdinInputs := []string{cmd.String("file"), cmd.String("reason")}
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesCancelConversion
					if err := commands.ConvertObjectivesCancel(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Objectives().Cancel(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "compact",
				DisableSliceFlagSeparator: true,
				Usage:                     "Compact an objective",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.StringFlag{Name: "compaction-config", Usage: "Optional compaction config override. When not set, uses the variation's compaction_config. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.Float32Flag{Name: "compaction-config-trigger-threshold", Usage: "Trigger threshold as a percentage of the model's context window (0.0 to 1.0). When input tokens reach this percentage of the model's limit, compaction…."},
					&cli.StringFlag{Name: "compaction-config-summarization", Usage: "Strategies — set one or more. When multiple are set, they execute in order: tool_result_clearing → summarization. When none are set, defaults to…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "compaction-config-summarization-instructions", Usage: "Custom instructions that guide what the summarizer preserves. Replaces the default summarization prompt entirely. Example: \"Preserve all code snippets,…."},
					&cli.StringFlag{Name: "compaction-config-tool-result-clearing", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.Int32Flag{Name: "compaction-config-tool-result-clearing-preserve-recent-results", Usage: "Number of most recent tool call results to keep intact. Older tool results have their content replaced with \"[result cleared]\" while preserving the assistant…."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					_stdinInputs := []string{cmd.String("file"), cmd.String("compaction-config"), cmd.String("compaction-config-summarization"), cmd.String("compaction-config-summarization-instructions"), cmd.String("compaction-config-tool-result-clearing")}
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesCompactConversion
					if err := commands.ConvertObjectivesCompact(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Objectives().Compact(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "continue",
				DisableSliceFlagSeparator: true,
				Usage:                     "Continue an objective",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.StringFlag{Name: "message", Usage: "Required. The user message to send to the objective."},
					&cli.BoolFlag{Name: "enqueue", Usage: "When false, the objective must be waiting and the message is sent immediately. When true, a waiting or idle objective still receives the message immediately;…."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					if _display != "json" && _display != "yaml" && !cmd.Bool("dry-run") {
						return cli.Exit("no display columns apply to this command; use --display json or yaml", 2)
					}
					_columns := []displayColumn(nil)
					_stdinInputs := []string{cmd.String("file"), cmd.String("message")}
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesContinueConversion
					if err := commands.ConvertObjectivesContinue(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Objectives().Continue(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "interrupt",
				DisableSliceFlagSeparator: true,
				Usage:                     "Interrupt an objective",
				ArgsUsage:                 "<objective-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<objective-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<objective-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					pos0 := cmd.Args().Get(0) // objective-id
					var converted commands.ObjectivesInterruptConversion
					if err := commands.ConvertObjectivesInterrupt(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Objectives().Interrupt(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "create-and-stream",
				DisableSliceFlagSeparator: true,
				Usage:                     "Create an objective and stream its events",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id"},
					&cli.StringFlag{Name: "agent-id", Usage: "Required."},
					&cli.StringFlag{Name: "variation-id", Usage: "Optional explicit variation selection. Overrides the agent's variation_selection_mode."},
					&cli.StringFlag{Name: "metadata", Usage: "Required here, though Create objective leaves it optional: the external ID inside it is the idempotency key that makes a retry of this request resume the…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringSliceFlag{Name: "label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document)."},
					&cli.StringFlag{Name: "external-id", Usage: "Required. External ID for the objective (e.g., a workflow ID from an external system), and this request's idempotency key. Required here, though Create objective leaves…."},
					&cli.StringSliceFlag{Name: "system-prompt-data", Usage: "Arbitrary data rendered into the selected variation's system_prompt_template (liquid) to produce the objective's system prompt. If the agent has a…. KEY=VALUE, KEY:=JSON, or a YAML/JSON document (repeatable)."},
					&cli.StringFlag{Name: "first-user-message", Usage: "Optional explicit first user message for the LLM chat history. When not set, the selected variation's first_user_message_template is rendered with…."},
					&cli.StringSliceFlag{Name: "secret", Usage: "Secrets that can be used in the headers for tool calls using the secret interpolation format. key=value,... over name, value, sub-agent-inheritance (repeatable; or a document)."},
					&cli.StringSliceFlag{Name: "memory-cascade", Usage: "Memory layers/entries layered over the baseline cascade inherited from the selected variation — element-level rules over inherited styles, in CSS terms.…. key=value,... over memory-layer-id, memory-entry-id (repeatable; or a document)."},
					&cli.StringSliceFlag{Name: "first-user-message-data", Usage: "Arbitrary data rendered into the selected variation's first_user_message_template (liquid) to produce the first user message. Separate from…. KEY=VALUE, KEY:=JSON, or a YAML/JSON document (repeatable)."},
					&cli.StringFlag{Name: "episodic-memory", Usage: "If the agent variation that is selected has episodic memory enabled, then this key is used to create/update a memory layer specific to the episodic memory. The…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "episodic-memory-key", Usage: "The caller-supplied episodic key. Objectives created with the same key (for the same agent, tenant and subject) share one episodic memory layer. Empty on a…."},
					&cli.StringFlag{Name: "tenant", Usage: "Optional tenant assertion — the customer's org/company identifier for the end user this objective serves. Upserts the tenant record in the workspace and…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "tenant-id", Usage: "The tenant identifier in the customer's namespace (e.g. \"acme-corp\"). Stored as the tenant record's external_id; stable across requests."},
					&cli.StringFlag{Name: "tenant-name", Usage: "Optional human-readable name for the tenant. Updates the tenant record's name on every assertion that provides it."},
					&cli.StringFlag{Name: "subject", Usage: "Optional subject assertion — the person within the tenant this objective serves. Requires `tenant`; a subject asserted without a tenant is rejected with…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "subject-id", Usage: "The subject identifier in the customer's namespace (e.g. their user id). Stored as the subject record's external_id; unique within the tenant."},
					&cli.StringFlag{Name: "subject-name", Usage: "Optional human-readable name for the subject. Updates the subject record's name on every assertion that provides it."},
					&cli.StringSliceFlag{Name: "pinned-parameter", Usage: "Parameters forced onto this objective's tool calls. A pinned parameter is removed from the tool schema the LLM sees, and its value is always overwritten…. KEY=VALUE (repeatable; or a document)."},
					&cli.StringFlag{Name: "client-tools", Usage: "Tools the caller defines and executes for this objective. Each definition is upserted into the agent's client tools tool set, and only the definitions listed…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringSliceFlag{Name: "client-tools-definition", Usage: "The tool definitions. Names must be unique within the list. One YAML/JSON document per occurrence (literal, @path, or -)."},
					&cli.StringFlag{Name: "system-prompt", Usage: "Replaces the selected variation's system_prompt_template for this objective only. Rendered as Liquid with system_prompt_data (for example, {{…."},
					&cli.StringFlag{Name: "sub-agent-inheritance", Usage: "Whether the sub-agents this objective starts receive its pinned_parameters and system_prompt_data. Unset means none do. A sub-agent that receives them gets a…. One of: none, direct, all."},
					&cli.StringFlag{Name: "tracing-context", Usage: "The caller's trace context. When the workspace exports telemetry, each iteration's trace links to the caller's span, so the objective can be found from the…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "tracing-context-traceparent", Usage: "The W3C traceparent header value: version, trace ID, span ID and flags."},
					&cli.StringFlag{Name: "tracing-context-tracestate", Usage: "The W3C tracestate header value. Passed along unchanged on the link."},
					&cli.StringFlag{Name: "tracing-context-baggage", Usage: "The W3C baggage header value. Stored with the objective."},
					&cli.BoolFlag{Name: "include-deltas", Usage: "Also stream transient assistantMessageDelta and reasoningDelta events: text fragments as the model generates them, ahead of the durable assistantMessage and…."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
					&cli.StringFlag{Name: "last-event-id", Usage: "Resume the stream after this event id (an explicitly empty value clears the checkpoint)"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 0 {
						return cli.Exit(fmt.Sprintf("unexpected positional arguments: %v", cmd.Args().Slice()), 2)
					}
					_display := displayMode(cmd, "json")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					if _display != "json" {
						return cli.Exit("streaming commands support only --display json (one JSON document per event)", 2)
					}
					_stdinInputs := []string{cmd.String("file"), cmd.String("agent-id"), cmd.String("variation-id"), cmd.String("metadata"), cmd.String("external-id"), cmd.String("first-user-message"), cmd.String("episodic-memory"), cmd.String("episodic-memory-key"), cmd.String("tenant"), cmd.String("tenant-id"), cmd.String("tenant-name"), cmd.String("subject"), cmd.String("subject-id"), cmd.String("subject-name"), cmd.String("client-tools"), cmd.String("system-prompt"), cmd.String("tracing-context"), cmd.String("tracing-context-traceparent"), cmd.String("tracing-context-tracestate"), cmd.String("tracing-context-baggage")}
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("system-prompt-data")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("secret")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("memory-cascade")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("first-user-message-data")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("pinned-parameter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("client-tools-definition")...)
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					var converted commands.ObjectivesCreateAndStreamConversion
					if err := commands.ConvertObjectivesCreateAndStream(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					streamOpts := []sdk.RequestOption(nil)
					if cmd.IsSet("last-event-id") {
						streamOpts = append(streamOpts, sdk.WithLastEventID(cmd.String("last-event-id")))
					}
					stream, err := client.Objectives().CreateAndStream(ctx, &converted.Params, streamOpts...)
					if err != nil {
						return err
					}
					defer stream.Close()
					for stream.Next() {
						if err := printJSONLine(stream.Current()); err != nil {
							return err
						}
					}
					return stream.Err()
				},
			},
		},
	}
}
