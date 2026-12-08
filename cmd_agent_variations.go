package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"

	commands "go.cadenya.com/cadenya-cli/internal/commands"
)

func agentVariationsCommand() *cli.Command {
	return &cli.Command{
		Name:                      "variations",
		DisableSliceFlagSeparator: true,
		Commands: []*cli.Command{
			{
				Name:                      "list",
				DisableSliceFlagSeparator: true,
				Usage:                     "List variations",
				ArgsUsage:                 "<agent-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return"},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response"},
					&cli.StringFlag{Name: "sort-order", Usage: "Sort order for results (asc or desc by creation time)"},
					&cli.BoolFlag{Name: "include-info", Usage: "When true, the `info` field on each returned variation is populated. Requests with this flag count more against your rate limit."},
					&cli.StringFlag{Name: "labels", Usage: "Filters by metadata labels. Comma-separated key=value pairs, e.g. \"env=prod,team=ai\". A resource matches only if every pair matches exactly (AND semantics)."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<agent-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<agent-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					pos0 := cmd.Args().Get(0) // agent-id
					var converted commands.AgentVariationsListConversion
					if err := commands.ConvertAgentVariationsList(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.Agents().Variations().List(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			{
				Name:                      "create",
				DisableSliceFlagSeparator: true,
				Usage:                     "Create a new variation",
				ArgsUsage:                 "<agent-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "metadata", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\")."},
					&cli.StringFlag{Name: "external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system)."},
					&cli.StringSliceFlag{Name: "label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document)."},
					&cli.StringFlag{Name: "spec", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "system-prompt-template", Usage: "Liquid template for the system prompt of objectives using this variation. Rendered with CreateObjectiveRequest.system_prompt_data into Objective.system_prompt."},
					&cli.StringFlag{Name: "discovery", Usage: "ProgressiveDiscovery is an optional config that, when set, will load a Cadenya provided tool that can search for tools in the assigned tool sets or tools.…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.Int32Flag{Name: "discovery-max-tools", Usage: "The most tool names tool_search will load in a single call. Requesting more than this returns an error telling the model to retry in smaller batches -- it is a…."},
					&cli.StringSliceFlag{Name: "discovery-hint", Usage: "Free-text guidance appended to the discoverable-tools appendix in the system prompt. Hints steer the model's choice of tool names; they do not filter or rank…. Repeatable."},
					&cli.StringFlag{Name: "constraints", Usage: "Execution constraints. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.Int32Flag{Name: "constraints-max-tool-calls", Usage: "The maximum number of tool calls that can be made. 0 means no limit."},
					&cli.Int32Flag{Name: "constraints-max-sub-objectives", Usage: "The maximum number of sub-objectives that can be created. 0 means no limit."},
					&cli.StringFlag{Name: "constraints-inactivity-timeout", Usage: "How long an objective may sit with no activity (no user messages, no LLM calls) before it is finalized as timed out. Between 1 minute and 24 hours, expressed…."},
					&cli.StringFlag{Name: "description", Usage: "Human-readable description of what this variation does or when it should be used."},
					&cli.StringFlag{Name: "model", Usage: "Model configuration for this variation. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "model-id", Usage: "The model identifier for the agent variation to use. Should be either the reference key (ai-provider.model-name) or the canonical model ID (e.g.:…."},
					&cli.Float32Flag{Name: "model-temperature", Usage: "Sampling temperature for model inference (0.0 to 1.0) Lower values produce more deterministic outputs, higher values increase randomness. Presence-tracked so a…."},
					&cli.Float32Flag{Name: "model-top-p", Usage: "Nucleus sampling: only tokens comprising the top_p probability mass are considered. Requires the model's \"topP\" capability."},
					&cli.Int32Flag{Name: "model-top-k", Usage: "Only sample from the top_k most likely tokens. Requires the model's \"topK\" capability."},
					&cli.StringSliceFlag{Name: "model-stop-sequence", Usage: "Sequences that stop generation when produced. Empty means none. No count cap here — providers impose their own limits (surfaced as the \"stopSequences\"…. Repeatable."},
					&cli.Int32Flag{Name: "model-max-output-tokens", Usage: "Cap on output tokens per LLM call. Must not exceed the model's spec.max_output_tokens. Requires the model's \"maxOutputTokens\" capability."},
					&cli.StringFlag{Name: "model-reasoning-effort", Usage: "Reasoning effort. Requires the model's \"reasoning\" capability. One of: none, low, medium, high."},
					&cli.BoolFlag{Name: "model-caching-enabled", Usage: "Prompt/token caching. Requires the model's \"caching\" capability. Presence-tracked tri-state: unset means the default — caching is ON whenever the model has…."},
					&cli.BoolFlag{Name: "model-streaming-enabled", Usage: "Token streaming. Requires the model's \"streaming\" capability. Presence-tracked tri-state: unset means the default — completions stream whenever the model has…."},
					&cli.StringFlag{Name: "compaction", Usage: "Compaction configuration for managing context window limits during long-running objectives. When not set, the system uses a default summarization strategy at…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.Float32Flag{Name: "compaction-trigger-threshold", Usage: "Trigger threshold as a percentage of the model's context window (0.0 to 1.0). When input tokens reach this percentage of the model's limit, compaction…."},
					&cli.StringFlag{Name: "compaction-summarization", Usage: "Strategies — set one or more. When multiple are set, they execute in order: tool_result_clearing → summarization. When none are set, defaults to…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "compaction-summarization-instructions", Usage: "Custom instructions that guide what the summarizer preserves. Replaces the default summarization prompt entirely. Example: \"Preserve all code snippets,…."},
					&cli.StringFlag{Name: "compaction-tool-result-clearing", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.Int32Flag{Name: "compaction-tool-result-clearing-preserve-recent-results", Usage: "Number of most recent tool call results to keep intact. Older tool results have their content replaced with \"[result cleared]\" while preserving the assistant…."},
					&cli.StringFlag{Name: "first-user-message-template", Usage: "Liquid template for the first user message of objectives using this variation. Rendered with CreateObjectiveRequest.first_user_message_data into…."},
					&cli.StringSliceFlag{Name: "assignment", Usage: "Complete set of assigned tools, tool sets, sub-agents, and agent pools. Order has no meaning. Duplicate (target kind, canonical target ID) pairs are collapsed.…. One YAML/JSON document per occurrence (literal, @path, or -)."},
					&cli.StringSliceFlag{Name: "memory-layer-assignment", Usage: "Complete baseline memory cascade, returned in ascending position. At most 10 whole layers; system-managed layers cannot be assigned. Duplicate layer IDs (after…. key=value,... over memory-layer-id, position (repeatable; or a document)."},
					&cli.StringFlag{Name: "sub-agent-events", Usage: "Which events of this agent's sub-agents appear on the event stream and history of its own widget conversations. Unset means none. The setting covers the…. One of: none, interactive, all."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<agent-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<agent-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					_stdinInputs := []string{cmd.String("file"), cmd.String("metadata"), cmd.String("name"), cmd.String("external-id"), cmd.String("spec"), cmd.String("system-prompt-template"), cmd.String("discovery"), cmd.String("constraints"), cmd.String("constraints-inactivity-timeout"), cmd.String("description"), cmd.String("model"), cmd.String("model-id"), cmd.String("compaction"), cmd.String("compaction-summarization"), cmd.String("compaction-summarization-instructions"), cmd.String("compaction-tool-result-clearing"), cmd.String("first-user-message-template")}
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("assignment")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("memory-layer-assignment")...)
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // agent-id
					var converted commands.AgentVariationsCreateConversion
					if err := commands.ConvertAgentVariationsCreate(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Agents().Variations().Create(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "retrieve",
				DisableSliceFlagSeparator: true,
				Usage:                     "Get a variation by ID",
				ArgsUsage:                 "<agent-id> <id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<agent-id> <id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<agent-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					pos0 := cmd.Args().Get(0) // agent-id
					pos1 := cmd.Args().Get(1) // id
					var converted commands.AgentVariationsRetrieveConversion
					if err := commands.ConvertAgentVariationsRetrieve(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Agents().Variations().Retrieve(ctx, pos0, pos1, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "delete",
				DisableSliceFlagSeparator: true,
				Usage:                     "Delete a variation",
				ArgsUsage:                 "<agent-id> <id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<agent-id> <id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<agent-id> must not be empty", 2)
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
					pos0 := cmd.Args().Get(0) // agent-id
					pos1 := cmd.Args().Get(1) // id
					var converted commands.AgentVariationsDeleteConversion
					if err := commands.ConvertAgentVariationsDelete(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					return client.Agents().Variations().Delete(ctx, pos0, pos1, &converted.Params)
				},
			},
			{
				Name:                      "update",
				DisableSliceFlagSeparator: true,
				Usage:                     "Update a variation",
				ArgsUsage:                 "<agent-id> <id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "metadata", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "name", Usage: "Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\")."},
					&cli.StringFlag{Name: "external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system)."},
					&cli.StringSliceFlag{Name: "label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document)."},
					&cli.StringFlag{Name: "spec", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "system-prompt-template", Usage: "Liquid template for the system prompt of objectives using this variation. Rendered with CreateObjectiveRequest.system_prompt_data into Objective.system_prompt."},
					&cli.StringFlag{Name: "discovery", Usage: "ProgressiveDiscovery is an optional config that, when set, will load a Cadenya provided tool that can search for tools in the assigned tool sets or tools.…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.Int32Flag{Name: "discovery-max-tools", Usage: "The most tool names tool_search will load in a single call. Requesting more than this returns an error telling the model to retry in smaller batches -- it is a…."},
					&cli.StringSliceFlag{Name: "discovery-hint", Usage: "Free-text guidance appended to the discoverable-tools appendix in the system prompt. Hints steer the model's choice of tool names; they do not filter or rank…. Repeatable."},
					&cli.StringFlag{Name: "constraints", Usage: "Execution constraints. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.Int32Flag{Name: "constraints-max-tool-calls", Usage: "The maximum number of tool calls that can be made. 0 means no limit."},
					&cli.Int32Flag{Name: "constraints-max-sub-objectives", Usage: "The maximum number of sub-objectives that can be created. 0 means no limit."},
					&cli.StringFlag{Name: "constraints-inactivity-timeout", Usage: "How long an objective may sit with no activity (no user messages, no LLM calls) before it is finalized as timed out. Between 1 minute and 24 hours, expressed…."},
					&cli.StringFlag{Name: "description", Usage: "Human-readable description of what this variation does or when it should be used."},
					&cli.StringFlag{Name: "model", Usage: "Model configuration for this variation. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "model-id", Usage: "The model identifier for the agent variation to use. Should be either the reference key (ai-provider.model-name) or the canonical model ID (e.g.:…."},
					&cli.Float32Flag{Name: "model-temperature", Usage: "Sampling temperature for model inference (0.0 to 1.0) Lower values produce more deterministic outputs, higher values increase randomness. Presence-tracked so a…."},
					&cli.Float32Flag{Name: "model-top-p", Usage: "Nucleus sampling: only tokens comprising the top_p probability mass are considered. Requires the model's \"topP\" capability."},
					&cli.Int32Flag{Name: "model-top-k", Usage: "Only sample from the top_k most likely tokens. Requires the model's \"topK\" capability."},
					&cli.StringSliceFlag{Name: "model-stop-sequence", Usage: "Sequences that stop generation when produced. Empty means none. No count cap here — providers impose their own limits (surfaced as the \"stopSequences\"…. Repeatable."},
					&cli.Int32Flag{Name: "model-max-output-tokens", Usage: "Cap on output tokens per LLM call. Must not exceed the model's spec.max_output_tokens. Requires the model's \"maxOutputTokens\" capability."},
					&cli.StringFlag{Name: "model-reasoning-effort", Usage: "Reasoning effort. Requires the model's \"reasoning\" capability. One of: none, low, medium, high."},
					&cli.BoolFlag{Name: "model-caching-enabled", Usage: "Prompt/token caching. Requires the model's \"caching\" capability. Presence-tracked tri-state: unset means the default — caching is ON whenever the model has…."},
					&cli.BoolFlag{Name: "model-streaming-enabled", Usage: "Token streaming. Requires the model's \"streaming\" capability. Presence-tracked tri-state: unset means the default — completions stream whenever the model has…."},
					&cli.StringFlag{Name: "compaction", Usage: "Compaction configuration for managing context window limits during long-running objectives. When not set, the system uses a default summarization strategy at…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.Float32Flag{Name: "compaction-trigger-threshold", Usage: "Trigger threshold as a percentage of the model's context window (0.0 to 1.0). When input tokens reach this percentage of the model's limit, compaction…."},
					&cli.StringFlag{Name: "compaction-summarization", Usage: "Strategies — set one or more. When multiple are set, they execute in order: tool_result_clearing → summarization. When none are set, defaults to…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "compaction-summarization-instructions", Usage: "Custom instructions that guide what the summarizer preserves. Replaces the default summarization prompt entirely. Example: \"Preserve all code snippets,…."},
					&cli.StringFlag{Name: "compaction-tool-result-clearing", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.Int32Flag{Name: "compaction-tool-result-clearing-preserve-recent-results", Usage: "Number of most recent tool call results to keep intact. Older tool results have their content replaced with \"[result cleared]\" while preserving the assistant…."},
					&cli.StringFlag{Name: "first-user-message-template", Usage: "Liquid template for the first user message of objectives using this variation. Rendered with CreateObjectiveRequest.first_user_message_data into…."},
					&cli.StringSliceFlag{Name: "assignment", Usage: "Complete set of assigned tools, tool sets, sub-agents, and agent pools. Order has no meaning. Duplicate (target kind, canonical target ID) pairs are collapsed.…. One YAML/JSON document per occurrence (literal, @path, or -)."},
					&cli.StringSliceFlag{Name: "memory-layer-assignment", Usage: "Complete baseline memory cascade, returned in ascending position. At most 10 whole layers; system-managed layers cannot be assigned. Duplicate layer IDs (after…. key=value,... over memory-layer-id, position (repeatable; or a document)."},
					&cli.StringFlag{Name: "sub-agent-events", Usage: "Which events of this agent's sub-agents appear on the event stream and history of its own widget conversations. Unset means none. The setting covers the…. One of: none, interactive, all."},
					&cli.StringFlag{Name: "update-mask", Usage: "Fields to update. Assignment lists are replaced as a whole, never merged. Select spec.assignments or spec.memory_layer_assignments to replace/clear one list.…."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<agent-id> <id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<agent-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					_stdinInputs := []string{cmd.String("file"), cmd.String("metadata"), cmd.String("name"), cmd.String("external-id"), cmd.String("spec"), cmd.String("system-prompt-template"), cmd.String("discovery"), cmd.String("constraints"), cmd.String("constraints-inactivity-timeout"), cmd.String("description"), cmd.String("model"), cmd.String("model-id"), cmd.String("compaction"), cmd.String("compaction-summarization"), cmd.String("compaction-summarization-instructions"), cmd.String("compaction-tool-result-clearing"), cmd.String("first-user-message-template"), cmd.String("update-mask")}
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("assignment")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("memory-layer-assignment")...)
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // agent-id
					pos1 := cmd.Args().Get(1) // id
					var converted commands.AgentVariationsUpdateConversion
					if err := commands.ConvertAgentVariationsUpdate(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Agents().Variations().Update(ctx, pos0, pos1, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "add-assignment",
				DisableSliceFlagSeparator: true,
				Usage:                     "Add an assignment to a variation",
				ArgsUsage:                 "<agent-id> <variation-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "type", Usage: "Required. One of: tool-id, tool-set-id, sub-agent-id, agent-pool-id; inferred from the arm's flags. Or a YAML/JSON document."},
					&cli.StringFlag{Name: "tool-id", Usage: "Required.", Category: "type = tool-id"},
					&cli.StringFlag{Name: "tool-set-id", Usage: "Required.", Category: "type = tool-set-id"},
					&cli.StringFlag{Name: "sub-agent-id", Usage: "Required.", Category: "type = sub-agent-id"},
					&cli.StringFlag{Name: "agent-pool-id", Usage: "Required. Canonical agent pool ID in the variation's workspace.", Category: "type = agent-pool-id"},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<agent-id> <variation-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<agent-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<variation-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					_stdinInputs := []string{cmd.String("file"), cmd.String("type"), cmd.String("tool-id"), cmd.String("tool-set-id"), cmd.String("sub-agent-id"), cmd.String("agent-pool-id")}
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // agent-id
					pos1 := cmd.Args().Get(1) // variation-id
					var converted commands.AgentVariationsAddAssignmentConversion
					if err := commands.ConvertAgentVariationsAddAssignment(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Agents().Variations().AddAssignment(ctx, pos0, pos1, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "add-memory-layer",
				DisableSliceFlagSeparator: true,
				Usage:                     "Attach a memory layer to a variation",
				ArgsUsage:                 "<agent-id> <variation-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "memory-layer-id", Usage: "Required. Layer to attach. Accepts the canonical `memlyr_…` form or the `external_id:<value>` form."},
					&cli.Int32Flag{Name: "position", Usage: "Position in the baseline cascade (lower = more specific). If omitted, the server appends at the most general end (max existing position + 1)."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<agent-id> <variation-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<agent-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<variation-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					_stdinInputs := []string{cmd.String("file"), cmd.String("memory-layer-id")}
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // agent-id
					pos1 := cmd.Args().Get(1) // variation-id
					var converted commands.AgentVariationsAddMemoryLayerConversion
					if err := commands.ConvertAgentVariationsAddMemoryLayer(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Agents().Variations().AddMemoryLayer(ctx, pos0, pos1, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "remove-assignment",
				DisableSliceFlagSeparator: true,
				Usage:                     "Remove an assignment from a variation",
				ArgsUsage:                 "<agent-id> <variation-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "type", Usage: "Required. One of: tool-id, tool-set-id, sub-agent-id, agent-pool-id; inferred from the arm's flags. Or a YAML/JSON document."},
					&cli.StringFlag{Name: "tool-id", Usage: "Required.", Category: "type = tool-id"},
					&cli.StringFlag{Name: "tool-set-id", Usage: "Required.", Category: "type = tool-set-id"},
					&cli.StringFlag{Name: "sub-agent-id", Usage: "Required.", Category: "type = sub-agent-id"},
					&cli.StringFlag{Name: "agent-pool-id", Usage: "Required. Canonical agent pool ID in the variation's workspace.", Category: "type = agent-pool-id"},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<agent-id> <variation-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<agent-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<variation-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					_stdinInputs := []string{cmd.String("file"), cmd.String("type"), cmd.String("tool-id"), cmd.String("tool-set-id"), cmd.String("sub-agent-id"), cmd.String("agent-pool-id")}
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // agent-id
					pos1 := cmd.Args().Get(1) // variation-id
					var converted commands.AgentVariationsRemoveAssignmentConversion
					if err := commands.ConvertAgentVariationsRemoveAssignment(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Agents().Variations().RemoveAssignment(ctx, pos0, pos1, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "remove-memory-layer",
				DisableSliceFlagSeparator: true,
				Usage:                     "Remove a memory layer assignment from a variation",
				ArgsUsage:                 "<agent-id> <variation-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "memory-layer-id", Usage: "Required. Layer to detach. Accepts memlyr_… or external_id:<value>."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<agent-id> <variation-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<agent-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<variation-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					_stdinInputs := []string{cmd.String("file"), cmd.String("memory-layer-id")}
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // agent-id
					pos1 := cmd.Args().Get(1) // variation-id
					var converted commands.AgentVariationsRemoveMemoryLayerConversion
					if err := commands.ConvertAgentVariationsRemoveMemoryLayer(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Agents().Variations().RemoveMemoryLayer(ctx, pos0, pos1, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "update-memory-layer",
				DisableSliceFlagSeparator: true,
				Usage:                     "Update a variation's memory layer assignment",
				ArgsUsage:                 "<agent-id> <variation-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "memory-layer-id", Usage: "Required. Layer to reposition. Accepts memlyr_… or external_id:<value>."},
					&cli.Int32Flag{Name: "position", Usage: "Required. New position. Only field currently updatable on an assignment."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 2 {
						return cli.Exit(fmt.Sprintf("expected exactly 2 positional argument(s) (<agent-id> <variation-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<agent-id> must not be empty", 2)
					}
					if strings.TrimSpace(cmd.Args().Get(1)) == "" {
						return cli.Exit("<variation-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					_stdinInputs := []string{cmd.String("file"), cmd.String("memory-layer-id")}
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // agent-id
					pos1 := cmd.Args().Get(1) // variation-id
					var converted commands.AgentVariationsUpdateMemoryLayerConversion
					if err := commands.ConvertAgentVariationsUpdateMemoryLayer(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Agents().Variations().UpdateMemoryLayer(ctx, pos0, pos1, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
		},
	}
}
