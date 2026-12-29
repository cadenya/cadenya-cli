package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"

	commands "go.cadenya.com/cadenya-cli/internal/commands"
)

func revisionsCommand() *cli.Command {
	return &cli.Command{
		Name:                      "revisions",
		DisableSliceFlagSeparator: true,
		Commands: []*cli.Command{
			{
				Name:                      "list",
				DisableSliceFlagSeparator: true,
				Usage:                     "List revisions",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return."},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response."},
					&cli.StringFlag{Name: "resource-type", Usage: "Return only revisions of this kind of resource, such as \"agent\". When unset, revisions of every kind the caller may read are returned."},
					&cli.StringFlag{Name: "resource-id", Usage: "Return only revisions of this resource. Requires resource_type."},
					&cli.StringFlag{Name: "profile-id", Usage: "Return only revisions made by this profile."},
					&cli.StringFlag{Name: "action", Usage: "Return only revisions with this action. (one of: REVISION_ACTION_UNSPECIFIED, REVISION_ACTION_CREATE, REVISION_ACTION_UPDATE, REVISION_ACTION_DELETE, REVISION_ACTION_STATE_CHANGE, REVISION_ACTION_RESTORE, REVISION_ACTION_APPROVE, REVISION_ACTION_BASELINE)"},
					&cli.StringFlag{Name: "state", Usage: "Return only revisions in this state. Defaults to applied revisions. (one of: STATE_UNSPECIFIED, STATE_APPLIED, STATE_PROPOSED, STATE_APPROVED, STATE_REJECTED)"},
					&cli.StringFlag{Name: "created-after", Usage: "Return only revisions made at or after this time."},
					&cli.StringFlag{Name: "created-before", Usage: "Return only revisions made before this time."},
					&cli.StringFlag{Name: "owner-id", Usage: "Return the revisions of this top-level resource and of everything under it: an agent's variations, skills, schedules and memory, or a tool set's tools, secrets…"},
					&cli.StringFlag{Name: "sort-order", Usage: "Sort order for results (asc or desc by creation time). Defaults to newest first."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 0 {
						return cli.Exit(fmt.Sprintf("unexpected positional arguments: %v", cmd.Args().Slice()), 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "TYPE", path: []string{"info", "resourceType"}}, {header: "RESOURCE", path: []string{"info", "resourceName"}}, {header: "REVISION", path: []string{"info", "revision"}}, {header: "ACTION", path: []string{"info", "action"}}, {header: "STATE", path: []string{"state"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}}
					if cmd.IsSet("action") && !isOneOf(cmd.String("action"), []string{"REVISION_ACTION_UNSPECIFIED", "REVISION_ACTION_CREATE", "REVISION_ACTION_UPDATE", "REVISION_ACTION_DELETE", "REVISION_ACTION_STATE_CHANGE", "REVISION_ACTION_RESTORE", "REVISION_ACTION_APPROVE", "REVISION_ACTION_BASELINE"}) {
						return cli.Exit(fmt.Sprintf("--action: invalid value %q (valid: REVISION_ACTION_UNSPECIFIED, REVISION_ACTION_CREATE, REVISION_ACTION_UPDATE, REVISION_ACTION_DELETE, REVISION_ACTION_STATE_CHANGE, REVISION_ACTION_RESTORE, REVISION_ACTION_APPROVE, REVISION_ACTION_BASELINE)", cmd.String("action")), 2)
					}
					if cmd.IsSet("state") && !isOneOf(cmd.String("state"), []string{"STATE_UNSPECIFIED", "STATE_APPLIED", "STATE_PROPOSED", "STATE_APPROVED", "STATE_REJECTED"}) {
						return cli.Exit(fmt.Sprintf("--state: invalid value %q (valid: STATE_UNSPECIFIED, STATE_APPLIED, STATE_PROPOSED, STATE_APPROVED, STATE_REJECTED)", cmd.String("state")), 2)
					}
					var converted commands.RevisionsListConversion
					if err := commands.ConvertRevisionsList(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.Revisions().List(ctx, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			{
				Name:                      "create",
				DisableSliceFlagSeparator: true,
				Usage:                     "Propose a change",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "resource-id", Usage: "Required. ID of the resource the change is proposed for."},
					&cli.StringFlag{Name: "parent-id", Usage: "ID of the resource's parent, for a nested resource: the agent of an agent variation or skill, the tool set of a tool, the memory layer of an entry."},
					&cli.StringFlag{Name: "description", Usage: "What the proposal changes and why, for whoever decides on it."},
					&cli.StringFlag{Name: "snapshot", Usage: "Required. The resource as the author wants it to be. The member that is set names the kind of resource. Its name, external ID, labels and spec are what an approval…. One of: agent, agent-variation, agent-skill, memory-layer, memory-entry, tool-set, tool, tool-set-skill, tool-set-secret, workspace-secret, ai-provider-key, widget, agent-pool, agent-schedule, model, telemetry-destination, agent-judge; inferred from the arm's flags. Or a YAML/JSON document."},
					&cli.StringFlag{Name: "agent", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent"},
					&cli.StringFlag{Name: "agent-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = agent"},
					&cli.StringFlag{Name: "agent-external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = agent"},
					&cli.StringSliceFlag{Name: "agent-label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = agent"},
					&cli.StringFlag{Name: "agent-description", Usage: "Description of the agent's purpose.", Category: "snapshot = agent"},
					&cli.StringFlag{Name: "agent-webhook-events-url", Usage: "The URL that Cadenya will send events for any objective assigned to the agent.", Category: "snapshot = agent"},
					&cli.StringFlag{Name: "agent-variation-selection-mode", Usage: "Controls how variations are automatically selected when creating objectives Defaults to WEIGHTED when unspecified. One of: random, weighted.", Category: "snapshot = agent"},
					&cli.StringSliceFlag{Name: "agent-system-prompt-data-schema", Usage: "SystemPromptDataSchema enforces the shape of system_prompt_data when objectives are created. This is valuable when using liquid formatting in agent variation…. KEY=VALUE, KEY:=JSON, or a YAML/JSON document (repeatable).", Category: "snapshot = agent"},
					&cli.StringSliceFlag{Name: "agent-output-definition", Usage: "Optional output definition for objectives created for this agent. When provided, Cadenya will append a tool to that will be called by the LLM in use by the…. KEY=VALUE, KEY:=JSON, or a YAML/JSON document (repeatable).", Category: "snapshot = agent"},
					&cli.BoolFlag{Name: "agent-enable-episodic-memory", Usage: "Enable episodic memory for objectives created for this agent. When true, objective creation requires an episodic_memory key (unless….", Category: "snapshot = agent"},
					&cli.StringFlag{Name: "agent-episodic-memory-ttl", Usage: "How long episodic memories should be retained. Each new objective slides the layer's expiry forward by this duration, and stored entries expire this long after….", Category: "snapshot = agent"},
					&cli.BoolFlag{Name: "agent-always-include-subject-memories", Usage: "Always load the asserted subject's memories. Requires enable_episodic_memory. When an objective asserts a subject: * Every memory layer this agent has for that….", Category: "snapshot = agent"},
					&cli.StringFlag{Name: "agent-telemetry", Usage: "What this agent's objectives send to the workspace's telemetry destinations. An objective keeps the setting its agent had when the objective was created. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent"},
					&cli.StringFlag{Name: "agent-telemetry-content-capture", Usage: "How much content spans carry. Defaults to CONTENT_CAPTURE_METADATA. One of: none, metadata, full.", Category: "snapshot = agent"},
					&cli.StringFlag{Name: "agent-objective-idle-timeout", Usage: "Continuous time in WAITING before an objective becomes IDLE. Defaults to three hours. Each objective keeps its creation-time setting.", Category: "snapshot = agent"},
					&cli.StringFlag{Name: "agent-variation", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-variation-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-variation-external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = agent-variation"},
					&cli.StringSliceFlag{Name: "agent-variation-label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-variation-system-prompt-template", Usage: "Liquid template for the system prompt of objectives using this variation. Rendered with CreateObjectiveRequest.system_prompt_data into Objective.system_prompt.", Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-variation-progressive-discovery", Usage: "ProgressiveDiscovery is an optional config that, when set, will load a Cadenya provided tool that can search for tools in the assigned tool sets or tools.…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-variation"},
					&cli.Int32Flag{Name: "agent-variation-progressive-discovery-max-tools", Usage: "The most tool names tool_search will load in a single call. Requesting more than this returns an error telling the model to retry in smaller batches -- it is a….", Category: "snapshot = agent-variation"},
					&cli.StringSliceFlag{Name: "agent-variation-progressive-discovery-hint", Usage: "Free-text guidance appended to the discoverable-tools appendix in the system prompt. Hints steer the model's choice of tool names; they do not filter or rank…. Repeatable.", Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-variation-constraints", Usage: "Execution constraints. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-variation"},
					&cli.Int32Flag{Name: "agent-variation-constraints-max-tool-calls", Usage: "The maximum number of tool calls that can be made. 0 means no limit.", Category: "snapshot = agent-variation"},
					&cli.Int32Flag{Name: "agent-variation-constraints-max-sub-objectives", Usage: "The maximum number of sub-objectives that can be created. 0 means no limit.", Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-variation-constraints-inactivity-timeout", Usage: "No longer enforced. Objectives are not timed out for inactivity: an idle objective stays in its state until it is continued or cancelled. The field is still….", Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-variation-description", Usage: "Human-readable description of what this variation does or when it should be used.", Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-variation-model-config", Usage: "Model configuration for this variation. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-variation-model-config-model-id", Usage: "The model identifier for the agent variation to use. Should be either the reference key (ai-provider.model-name) or the canonical model ID (e.g.:….", Category: "snapshot = agent-variation"},
					&cli.Float32Flag{Name: "agent-variation-model-config-temperature", Usage: "Sampling temperature for model inference (0.0 to 1.0) Lower values produce more deterministic outputs, higher values increase randomness. Presence-tracked so a….", Category: "snapshot = agent-variation"},
					&cli.Float32Flag{Name: "agent-variation-model-config-top-p", Usage: "Nucleus sampling: only tokens comprising the top_p probability mass are considered. Requires the model's \"topP\" capability.", Category: "snapshot = agent-variation"},
					&cli.Int32Flag{Name: "agent-variation-model-config-top-k", Usage: "Only sample from the top_k most likely tokens. Requires the model's \"topK\" capability.", Category: "snapshot = agent-variation"},
					&cli.StringSliceFlag{Name: "agent-variation-model-config-stop-sequence", Usage: "Sequences that stop generation when produced. Empty means none. No count cap here — providers impose their own limits (surfaced as the \"stopSequences\"…. Repeatable.", Category: "snapshot = agent-variation"},
					&cli.Int32Flag{Name: "agent-variation-model-config-max-output-tokens", Usage: "Cap on output tokens per LLM call. Must not exceed the model's spec.max_output_tokens. Requires the model's \"maxOutputTokens\" capability.", Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-variation-model-config-reasoning-effort", Usage: "Reasoning effort. Requires the model's \"reasoning\" capability. One of: none, low, medium, high.", Category: "snapshot = agent-variation"},
					&cli.BoolFlag{Name: "agent-variation-model-config-caching-enabled", Usage: "Prompt/token caching. Requires the model's \"caching\" capability. Presence-tracked tri-state: unset means the default — caching is ON whenever the model has….", Category: "snapshot = agent-variation"},
					&cli.BoolFlag{Name: "agent-variation-model-config-streaming-enabled", Usage: "Token streaming. Requires the model's \"streaming\" capability. Presence-tracked tri-state: unset means the default — completions stream whenever the model has….", Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-variation-compaction-config", Usage: "Compaction configuration for managing context window limits during long-running objectives. When not set, the system uses a default summarization strategy at…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-variation"},
					&cli.Float32Flag{Name: "agent-variation-compaction-config-trigger-threshold", Usage: "Trigger threshold as a percentage of the model's context window (0.0 to 1.0). When input tokens reach this percentage of the model's limit, compaction….", Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-variation-compaction-config-summarization", Usage: "Strategies — set one or more. When multiple are set, they execute in order: tool_result_clearing → summarization. When none are set, defaults to…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-variation-compaction-config-summarization-instructions", Usage: "Custom instructions that guide what the summarizer preserves. Replaces the default summarization prompt entirely. Example: \"Preserve all code snippets,….", Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-variation-compaction-config-tool-result-clearing", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-variation"},
					&cli.Int32Flag{Name: "agent-variation-compaction-config-tool-result-clearing-preserve-recent-results", Usage: "Number of most recent tool call results to keep intact. Older tool results have their content replaced with \"[result cleared]\" while preserving the assistant….", Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-variation-first-user-message-template", Usage: "Liquid template for the first user message of objectives using this variation. Rendered with CreateObjectiveRequest.first_user_message_data into….", Category: "snapshot = agent-variation"},
					&cli.StringSliceFlag{Name: "agent-variation-assignment", Usage: "Complete set of assigned tools, tool sets, sub-agents, and agent pools. Order has no meaning. Duplicate (target kind, canonical target ID) pairs are collapsed.…. One YAML/JSON document per occurrence (literal, @path, or -).", Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-variation-sub-agent-events", Usage: "Which events of this agent's sub-agents appear on the event stream and history of its own widget conversations. Unset means none. The setting covers the…. One of: none, interactive, all.", Category: "snapshot = agent-variation"},
					&cli.StringSliceFlag{Name: "agent-variation-skill-assignment", Usage: "Skills of the agent that this variation activates. Order has no meaning. At most 32, each skill once, and no two with the same key: the key is what the model…. key=value,... over skill-id, execution (repeatable; or a document).", Category: "snapshot = agent-variation"},
					&cli.StringFlag{Name: "agent-skill", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-skill"},
					&cli.StringFlag{Name: "agent-skill-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = agent-skill"},
					&cli.StringFlag{Name: "agent-skill-external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = agent-skill"},
					&cli.StringSliceFlag{Name: "agent-skill-label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = agent-skill"},
					&cli.StringFlag{Name: "agent-skill-key", Usage: "Required. What the model sees and passes to use the skill. 1 to 64 characters of lowercase letters, digits and single hyphens, with no hyphen at either end. Two skills….", Category: "snapshot = agent-skill"},
					&cli.StringFlag{Name: "agent-skill-description", Usage: "Required. When to use the skill. Shown to the model next to the key.", Category: "snapshot = agent-skill"},
					&cli.StringFlag{Name: "agent-skill-frontmatter", Usage: "Optional fields of the Agent Skills format. They are stored and returned unchanged and do not affect how the skill runs. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-skill"},
					&cli.StringFlag{Name: "agent-skill-frontmatter-license", Usage: "The license the skill is offered under.", Category: "snapshot = agent-skill"},
					&cli.StringFlag{Name: "agent-skill-frontmatter-compatibility", Usage: "What the skill needs from its environment.", Category: "snapshot = agent-skill"},
					&cli.StringSliceFlag{Name: "agent-skill-frontmatter-metadata", Usage: "Free-form key-value pairs. KEY=VALUE (repeatable; or a document).", Category: "snapshot = agent-skill"},
					&cli.StringFlag{Name: "memory-layer", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = memory-layer"},
					&cli.StringFlag{Name: "memory-layer-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = memory-layer"},
					&cli.StringFlag{Name: "memory-layer-external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = memory-layer"},
					&cli.StringSliceFlag{Name: "memory-layer-label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = memory-layer"},
					&cli.StringFlag{Name: "memory-layer-description", Usage: "Human-readable description of the layer's purpose. Layers the runtime creates have a generated description.", Category: "snapshot = memory-layer"},
					&cli.StringFlag{Name: "memory-layer-agent-id", Usage: "Required. The agent this memory belongs to. Required on create, where it accepts the canonical agent_… ID or external_id:<value>; reads return the canonical ID. Cannot….", Category: "snapshot = memory-layer"},
					&cli.StringFlag{Name: "memory-layer-episodic-key", Usage: "Required. Separates several layers of the same agent, tenant and subject. An objective created with this episodic_memory key reads and writes the layer; a layer with no….", Category: "snapshot = memory-layer"},
					&cli.StringFlag{Name: "memory-entry", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = memory-entry"},
					&cli.StringFlag{Name: "memory-entry-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = memory-entry"},
					&cli.StringFlag{Name: "memory-entry-external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = memory-entry"},
					&cli.StringSliceFlag{Name: "memory-entry-label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = memory-entry"},
					&cli.StringFlag{Name: "memory-entry-key", Usage: "Required. The lookup key for this entry within its layer. Must conform to the S3 object key safe-characters spec: ASCII alphanumerics and the special characters !, -, _,….", Category: "snapshot = memory-entry"},
					&cli.StringFlag{Name: "memory-entry-description", Usage: "Required. One-line summary of the entry, listed next to its key in the memory the model is shown. The model uses it to decide whether to load the body, so it should be….", Category: "snapshot = memory-entry"},
					&cli.StringFlag{Name: "memory-entry-content", Usage: "Required. The resolved body of the entry. For entries created or updated via an upload_id, this is the ingested content, not the original upload handle. May be empty; an….", Category: "snapshot = memory-entry"},
					&cli.StringFlag{Name: "tool-set", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = tool-set"},
					&cli.StringFlag{Name: "tool-set-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = tool-set"},
					&cli.StringFlag{Name: "tool-set-external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = tool-set"},
					&cli.StringSliceFlag{Name: "tool-set-label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = tool-set"},
					&cli.StringFlag{Name: "tool-set-description", Usage: "", Category: "snapshot = tool-set"},
					&cli.StringFlag{Name: "tool-set-adapter", Usage: "Required. One of: mcp, http, openapi, bare; inferred from the arm's flags. Or a YAML/JSON document.", Category: "snapshot = tool-set"},
					&cli.StringFlag{Name: "tool-set-adapter-mcp", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "tool-set-adapter = mcp"},
					&cli.StringFlag{Name: "tool-set-adapter-mcp-url", Usage: "", Category: "tool-set-adapter = mcp"},
					&cli.StringSliceFlag{Name: "tool-set-adapter-mcp-header", Usage: "KEY=VALUE (repeatable; or a document).", Category: "tool-set-adapter = mcp"},
					&cli.StringFlag{Name: "tool-set-adapter-mcp-include-tools", Usage: "Include/exclude with flat filters. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "tool-set-adapter = mcp"},
					&cli.StringSliceFlag{Name: "tool-set-adapter-mcp-include-tools-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "tool-set-adapter = mcp"},
					&cli.StringFlag{Name: "tool-set-adapter-mcp-include-tools-operator", Usage: "One of: and, or.", Category: "tool-set-adapter = mcp"},
					&cli.StringFlag{Name: "tool-set-adapter-mcp-exclude-tools", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "tool-set-adapter = mcp"},
					&cli.StringSliceFlag{Name: "tool-set-adapter-mcp-exclude-tools-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "tool-set-adapter = mcp"},
					&cli.StringFlag{Name: "tool-set-adapter-mcp-exclude-tools-operator", Usage: "One of: and, or.", Category: "tool-set-adapter = mcp"},
					&cli.StringFlag{Name: "tool-set-adapter-mcp-tool-approvals", Usage: "Setting for how to assign tool approval requirements when they are synced from an MCP server. One of: always, only; inferred from the arm's flags. Or a YAML/JSON document.", Category: "tool-set-adapter = mcp"},
					&cli.BoolFlag{Name: "tool-set-adapter-mcp-tool-approvals-always", Usage: "", Category: "tool-set-adapter-mcp-tool-approvals = always"},
					&cli.StringFlag{Name: "tool-set-adapter-mcp-tool-approvals-only", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "tool-set-adapter-mcp-tool-approvals = only"},
					&cli.StringSliceFlag{Name: "tool-set-adapter-mcp-tool-approvals-only-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "tool-set-adapter-mcp-tool-approvals = only"},
					&cli.StringFlag{Name: "tool-set-adapter-mcp-tool-approvals-only-operator", Usage: "One of: and, or.", Category: "tool-set-adapter-mcp-tool-approvals = only"},
					&cli.StringFlag{Name: "tool-set-adapter-mcp-just-in-time", Usage: "When enabled, tools are loaded from the MCP server just-in-time at objective creation using the objective's resolved secrets, instead of being synced ahead of…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "tool-set-adapter = mcp"},
					&cli.BoolFlag{Name: "tool-set-adapter-mcp-just-in-time-enabled", Usage: "", Category: "tool-set-adapter = mcp"},
					&cli.BoolFlag{Name: "tool-set-adapter-mcp-just-in-time-fail-objective-on-tool-list-error", Usage: "If set, an objective will automatically be failed if tools cannot be loaded in the initial stages of an objective being created. Tools are loaded….", Category: "tool-set-adapter = mcp"},
					&cli.StringFlag{Name: "tool-set-adapter-mcp-elicitation-timeout", Usage: "How long a tool call waits for a response when the server asks for input (an elicitation). When the time passes with no response, the tool call fails. Defaults….", Category: "tool-set-adapter = mcp"},
					&cli.StringFlag{Name: "tool-set-adapter-mcp-task-timeout", Usage: "How long a tool call waits when the server answers it with a long-running task. The time keeps running while the task waits for input. When it passes, the task….", Category: "tool-set-adapter = mcp"},
					&cli.BoolFlag{Name: "tool-set-adapter-mcp-skills-enabled", Usage: "Offer this server's skills to agents that use the tool set. The server must support the MCP skills extension; one that does not simply has no skills. Off by….", Category: "tool-set-adapter = mcp"},
					&cli.StringFlag{Name: "tool-set-adapter-http", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "tool-set-adapter = http"},
					&cli.StringFlag{Name: "tool-set-adapter-http-base-url", Usage: "Base URL for dispatching tool calls. May be templated. Two reference forms are supported, and they resolve in a single pass each so neither can inject into the….", Category: "tool-set-adapter = http"},
					&cli.StringSliceFlag{Name: "tool-set-adapter-http-header", Usage: "KEY=VALUE (repeatable; or a document).", Category: "tool-set-adapter = http"},
					&cli.StringFlag{Name: "tool-set-adapter-openapi", Usage: "Required. One of: url, upload-id; inferred from the arm's flags. Or a YAML/JSON document.", Category: "tool-set-adapter = openapi"},
					&cli.StringFlag{Name: "tool-set-adapter-openapi-url", Usage: "Required. URL to fetch the OpenAPI spec from. Synced automatically every hour.", Category: "tool-set-adapter-openapi = url"},
					&cli.StringSliceFlag{Name: "tool-set-adapter-openapi-header", Usage: "Headers sent when fetching the spec from a URL and when dispatching tool calls. KEY=VALUE (repeatable; or a document).", Category: "tool-set-adapter-openapi = url"},
					&cli.StringFlag{Name: "tool-set-adapter-openapi-include-tools", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "tool-set-adapter-openapi = url"},
					&cli.StringSliceFlag{Name: "tool-set-adapter-openapi-include-tools-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "tool-set-adapter-openapi = url"},
					&cli.StringFlag{Name: "tool-set-adapter-openapi-include-tools-operator", Usage: "One of: and, or.", Category: "tool-set-adapter-openapi = url"},
					&cli.StringFlag{Name: "tool-set-adapter-openapi-exclude-tools", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "tool-set-adapter-openapi = url"},
					&cli.StringSliceFlag{Name: "tool-set-adapter-openapi-exclude-tools-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "tool-set-adapter-openapi = url"},
					&cli.StringFlag{Name: "tool-set-adapter-openapi-exclude-tools-operator", Usage: "One of: and, or.", Category: "tool-set-adapter-openapi = url"},
					&cli.StringFlag{Name: "tool-set-adapter-openapi-tool-approvals", Usage: "One of: always, only; inferred from the arm's flags. Or a YAML/JSON document.", Category: "tool-set-adapter-openapi = url"},
					&cli.BoolFlag{Name: "tool-set-adapter-openapi-tool-approvals-always", Usage: "", Category: "tool-set-adapter-openapi-tool-approvals = always"},
					&cli.StringFlag{Name: "tool-set-adapter-openapi-tool-approvals-only", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "tool-set-adapter-openapi-tool-approvals = only"},
					&cli.StringSliceFlag{Name: "tool-set-adapter-openapi-tool-approvals-only-filter", Usage: "One YAML/JSON document per occurrence (literal, @path, or -).", Category: "tool-set-adapter-openapi-tool-approvals = only"},
					&cli.StringFlag{Name: "tool-set-adapter-openapi-tool-approvals-only-operator", Usage: "One of: and, or.", Category: "tool-set-adapter-openapi-tool-approvals = only"},
					&cli.StringFlag{Name: "tool-set-adapter-openapi-base-url", Usage: "Base URL for dispatching tool calls. If set, overrides the server resolved from the spec's servers array. May be templated with the same two reference forms….", Category: "tool-set-adapter-openapi = url"},
					&cli.StringFlag{Name: "tool-set-adapter-openapi-server-name", Usage: "Name of the server entry in the spec's servers array (OpenAPI 3.2 server.name field). Used to select which server URL to dispatch to when base_url is not set.….", Category: "tool-set-adapter-openapi = url"},
					&cli.StringFlag{Name: "tool-set-adapter-openapi-upload-id", Usage: "Required. ID of a COMPLETE Upload containing the OpenAPI spec document.", Category: "tool-set-adapter-openapi = upload-id"},
					&cli.StringFlag{Name: "tool-set-adapter-bare", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "tool-set-adapter = bare"},
					&cli.StringFlag{Name: "tool-set-adapter-bare-content-timeout", Usage: "How long to wait for content to be set before the tool call errors. If unset, the call waits indefinitely. A duration string in seconds, such as \"3600s\".", Category: "tool-set-adapter = bare"},
					&cli.StringSliceFlag{Name: "tool-set-inline-secret", Usage: "The tool set's secrets, identified by normalized name. Order has no meaning. Values are write-only; reads return names only. On create, the tool set and its…. key=value,... over name, value (repeatable; or a document). NAME=VALUE is also accepted.", Category: "snapshot = tool-set"},
					&cli.StringFlag{Name: "tool", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = tool"},
					&cli.StringFlag{Name: "tool-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = tool"},
					&cli.StringFlag{Name: "tool-external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = tool"},
					&cli.StringSliceFlag{Name: "tool-label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = tool"},
					&cli.StringFlag{Name: "tool-description", Usage: "Required.", Category: "snapshot = tool"},
					&cli.BoolFlag{Name: "tool-requires-approval", Usage: "Required.", Category: "snapshot = tool"},
					&cli.StringSliceFlag{Name: "tool-parameter", Usage: "Required. The tool's JSON Schema, as handed to the LLM. Required, but may be the empty object `{}` for a tool that takes no arguments. Requiring it rather than…. KEY=VALUE, KEY:=JSON, or a YAML/JSON document (repeatable).", Category: "snapshot = tool"},
					&cli.StringFlag{Name: "tool-config", Usage: "Required. Configuration for this specific tool. Its transport is derived from the tool set adapter, while details such as endpoint and method are stored on the tool…. One of: http, mcp, openapi, bare; inferred from the arm's flags. Or a YAML/JSON document.", Category: "snapshot = tool"},
					&cli.StringFlag{Name: "tool-config-http", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "tool-config = http"},
					&cli.StringFlag{Name: "tool-config-http-request-method", Usage: "Required. One of: get, post, put, patch, delete.", Category: "tool-config = http"},
					&cli.StringFlag{Name: "tool-config-http-path", Usage: "", Category: "tool-config = http"},
					&cli.StringFlag{Name: "tool-config-http-query", Usage: "", Category: "tool-config = http"},
					&cli.StringSliceFlag{Name: "tool-config-http-header", Usage: "KEY=VALUE (repeatable; or a document).", Category: "tool-config = http"},
					&cli.StringFlag{Name: "tool-config-http-request-body-template", Usage: "These are only used when the request method is a POST, PUT, or PATCH.", Category: "tool-config = http"},
					&cli.StringFlag{Name: "tool-config-http-request-body-content-type", Usage: "", Category: "tool-config = http"},
					&cli.StringFlag{Name: "tool-config-mcp", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "tool-config = mcp"},
					&cli.StringFlag{Name: "tool-config-mcp-annotations", Usage: "Tool behavior annotations from the MCP server, captured during sync. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "tool-config = mcp"},
					&cli.StringFlag{Name: "tool-config-mcp-annotations-title", Usage: "A human-readable title for the tool.", Category: "tool-config = mcp"},
					&cli.BoolFlag{Name: "tool-config-mcp-annotations-read-only-hint", Usage: "If true, the tool does not modify its environment.", Category: "tool-config = mcp"},
					&cli.BoolFlag{Name: "tool-config-mcp-annotations-destructive-hint", Usage: "If true, the tool may perform destructive updates to its environment. Only meaningful when read_only_hint is false.", Category: "tool-config = mcp"},
					&cli.BoolFlag{Name: "tool-config-mcp-annotations-idempotent-hint", Usage: "If true, calling the tool repeatedly with the same arguments has no additional effect. Only meaningful when read_only_hint is false.", Category: "tool-config = mcp"},
					&cli.BoolFlag{Name: "tool-config-mcp-annotations-open-world-hint", Usage: "If true, the tool may interact with an \"open world\" of external entities (e.g. web search); if false, its domain is closed.", Category: "tool-config = mcp"},
					&cli.StringFlag{Name: "tool-config-openapi", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "tool-config = openapi"},
					&cli.StringFlag{Name: "tool-config-openapi-path", Usage: "", Category: "tool-config = openapi"},
					&cli.StringFlag{Name: "tool-config-openapi-method", Usage: "", Category: "tool-config = openapi"},
					&cli.StringFlag{Name: "tool-config-bare", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "tool-config = bare"},
					&cli.StringFlag{Name: "tool-config-bare-always-set-result", Usage: "When set, the tool call's result is recorded immediately as this fixed text instead of parking the call to wait for externally supplied content. The….", Category: "tool-config = bare"},
					&cli.StringFlag{Name: "tool-llm-tool-name", Usage: "The name provided to the LLM, which may differ from the metadata.name on the tool. LLMs have specific length and format requirements, and tool set sources may….", Category: "snapshot = tool"},
					&cli.StringFlag{Name: "tool-actions", Usage: "The tool's own actions. They apply after every rule on the tool set, so they win every conflict; the tool's result transforms run last. Only allowed on tools…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = tool"},
					&cli.StringSliceFlag{Name: "tool-actions-parameter-action", Usage: "Pre-call actions, applied in order. A later action on the same parameter path wins. One YAML/JSON document per occurrence (literal, @path, or -).", Category: "snapshot = tool"},
					&cli.StringSliceFlag{Name: "tool-actions-result-action", Usage: "Post-call actions, applied in order. Result transforms chain: each one reads the previous one's output. Not supported on bare tool sets. One YAML/JSON document per occurrence (literal, @path, or -).", Category: "snapshot = tool"},
					&cli.StringFlag{Name: "tool-actions-widget-argument-exposure", Usage: "Whether matching tools expose their final call arguments in widget events. Unset means no opinion. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = tool"},
					&cli.BoolFlag{Name: "tool-actions-widget-argument-exposure-enabled", Usage: "", Category: "snapshot = tool"},
					&cli.StringFlag{Name: "tool-actions-auto-mode", Usage: "Optional automatic approval policy. Unset means no opinion. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = tool"},
					&cli.StringSliceFlag{Name: "tool-actions-auto-mode-question", Usage: "key=value,... over question, threshold (repeatable; or a document).", Category: "snapshot = tool"},
					&cli.StringFlag{Name: "tool-actions-auto-mode-passing-mode", Usage: "One of: all, none, most.", Category: "snapshot = tool"},
					&cli.StringFlag{Name: "tool-actions-auto-mode-failure-message", Usage: "Optional guidance returned to the agent when the decision thresholds fail. When empty, a default denial message is used. Client errors never use this message.", Category: "snapshot = tool"},
					&cli.StringFlag{Name: "tool-set-skill", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = tool-set-skill"},
					&cli.StringFlag{Name: "tool-set-skill-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = tool-set-skill"},
					&cli.StringFlag{Name: "tool-set-skill-external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = tool-set-skill"},
					&cli.StringSliceFlag{Name: "tool-set-skill-label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = tool-set-skill"},
					&cli.StringFlag{Name: "tool-set-secret", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = tool-set-secret"},
					&cli.StringFlag{Name: "tool-set-secret-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = tool-set-secret"},
					&cli.StringFlag{Name: "tool-set-secret-external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = tool-set-secret"},
					&cli.StringSliceFlag{Name: "tool-set-secret-label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = tool-set-secret"},
					&cli.StringFlag{Name: "tool-set-secret-value", Usage: "The secret value. It is write-only: no read returns it, and a revision snapshot never holds it. Set this or `remote`, not both; on create one of them is….", Category: "snapshot = tool-set-secret"},
					&cli.StringFlag{Name: "tool-set-secret-remote", Usage: "Fetch the value from an endpoint you host each time a template needs it, instead of storing it. Cadenya POSTs a signed RemoteSecretRequest to the URL and uses…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = tool-set-secret"},
					&cli.StringFlag{Name: "tool-set-secret-remote-url", Usage: "The HTTPS endpoint Cadenya sends the request to. Its host must be one of the account's trusted endpoints. The URL may not contain credentials, a fragment or….", Category: "snapshot = tool-set-secret"},
					&cli.StringFlag{Name: "workspace-secret", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = workspace-secret"},
					&cli.StringFlag{Name: "workspace-secret-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = workspace-secret"},
					&cli.StringFlag{Name: "workspace-secret-external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = workspace-secret"},
					&cli.StringSliceFlag{Name: "workspace-secret-label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = workspace-secret"},
					&cli.StringFlag{Name: "workspace-secret-value", Usage: "The secret value. It is write-only: no read returns it, and a revision snapshot never holds it. Set this or `remote`, not both; on create one of them is….", Category: "snapshot = workspace-secret"},
					&cli.StringFlag{Name: "workspace-secret-remote", Usage: "Fetch the value from an endpoint you host each time a template needs it, instead of storing it. Cadenya POSTs a signed RemoteSecretRequest to the URL and uses…. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = workspace-secret"},
					&cli.StringFlag{Name: "workspace-secret-remote-url", Usage: "The HTTPS endpoint Cadenya sends the request to. Its host must be one of the account's trusted endpoints. The URL may not contain credentials, a fragment or….", Category: "snapshot = workspace-secret"},
					&cli.StringFlag{Name: "ai-provider-key", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = ai-provider-key"},
					&cli.StringFlag{Name: "ai-provider-key-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = ai-provider-key"},
					&cli.StringFlag{Name: "ai-provider-key-external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = ai-provider-key"},
					&cli.StringSliceFlag{Name: "ai-provider-key-label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = ai-provider-key"},
					&cli.StringFlag{Name: "ai-provider-key-provider", Usage: "The AI provider this key authenticates against. One of: openrouter, openai, anthropic, gemini, openai-compatible, vertex, bedrock, demo.", Category: "snapshot = ai-provider-key"},
					&cli.StringFlag{Name: "ai-provider-key-credentials", Usage: "The provider credential. Accepted on create/update; never populated in responses (the server returns an empty value to avoid leaking the secret). One of: api-key, headers, google-service-account, aws-access-key; inferred from the arm's flags. Or a YAML/JSON document.", Category: "snapshot = ai-provider-key"},
					&cli.StringFlag{Name: "ai-provider-key-credentials-api-key", Usage: "", Category: "ai-provider-key-credentials = api-key"},
					&cli.StringSliceFlag{Name: "ai-provider-key-credentials-header", Usage: "KEY=VALUE (repeatable; or a document).", Category: "ai-provider-key-credentials = headers"},
					&cli.StringFlag{Name: "ai-provider-key-credentials-google-service-account", Usage: "Google service-account JSON for Vertex AI. The server accepts only the service_account credential type and never writes the JSON to plaintext storage. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "ai-provider-key-credentials = google-service-account"},
					&cli.StringFlag{Name: "ai-provider-key-credentials-google-service-account-json", Usage: "", Category: "ai-provider-key-credentials = google-service-account"},
					&cli.StringFlag{Name: "ai-provider-key-credentials-aws-access-key", Usage: "AWS access credentials for Bedrock SigV4 authentication. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "ai-provider-key-credentials = aws-access-key"},
					&cli.StringFlag{Name: "ai-provider-key-credentials-aws-access-key-access-key-id", Usage: "", Category: "ai-provider-key-credentials = aws-access-key"},
					&cli.StringFlag{Name: "ai-provider-key-credentials-aws-access-key-secret-access-key", Usage: "", Category: "ai-provider-key-credentials = aws-access-key"},
					&cli.StringFlag{Name: "ai-provider-key-credentials-aws-access-key-session-token", Usage: "", Category: "ai-provider-key-credentials = aws-access-key"},
					&cli.StringFlag{Name: "ai-provider-key-config", Usage: "Non-secret, provider-specific settings (OpenAI org/project, OpenRouter region, OpenAI-compatible base URL, Vertex project/location, or Bedrock Region). The set…. One of: openrouter, openai, openai-compatible, vertex, bedrock; inferred from the arm's flags. Or a YAML/JSON document.", Category: "snapshot = ai-provider-key"},
					&cli.StringFlag{Name: "ai-provider-key-config-openrouter", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "ai-provider-key-config = openrouter"},
					&cli.StringFlag{Name: "ai-provider-key-config-openrouter-region", Usage: "Data-residency region (e.g. \"us\", \"eu\"). Empty uses the provider default.", Category: "ai-provider-key-config = openrouter"},
					&cli.StringFlag{Name: "ai-provider-key-config-openai", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "ai-provider-key-config = openai"},
					&cli.StringFlag{Name: "ai-provider-key-config-openai-organization-id", Usage: "Sent as the OpenAI-Organization header when set.", Category: "ai-provider-key-config = openai"},
					&cli.StringFlag{Name: "ai-provider-key-config-openai-project-id", Usage: "Sent as the OpenAI-Project header when set.", Category: "ai-provider-key-config = openai"},
					&cli.StringFlag{Name: "ai-provider-key-config-openai-compatible", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "ai-provider-key-config = openai-compatible"},
					&cli.StringFlag{Name: "ai-provider-key-config-openai-compatible-base-url", Usage: "", Category: "ai-provider-key-config = openai-compatible"},
					&cli.StringFlag{Name: "ai-provider-key-config-vertex", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "ai-provider-key-config = vertex"},
					&cli.StringFlag{Name: "ai-provider-key-config-vertex-project-id", Usage: "", Category: "ai-provider-key-config = vertex"},
					&cli.StringFlag{Name: "ai-provider-key-config-vertex-location", Usage: "", Category: "ai-provider-key-config = vertex"},
					&cli.StringFlag{Name: "ai-provider-key-config-bedrock", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "ai-provider-key-config = bedrock"},
					&cli.StringFlag{Name: "ai-provider-key-config-bedrock-region", Usage: "", Category: "ai-provider-key-config = bedrock"},
					&cli.StringFlag{Name: "widget", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = widget"},
					&cli.StringFlag{Name: "widget-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = widget"},
					&cli.StringFlag{Name: "widget-external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = widget"},
					&cli.StringSliceFlag{Name: "widget-label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = widget"},
					&cli.StringFlag{Name: "widget-agent-id", Usage: "Required. Agent this widget is bound to. Accepts the canonical `agent_…` form or the `external_id:<value>` form. Sessions copy the agent at mint: re-pointing a….", Category: "snapshot = widget"},
					&cli.StringFlag{Name: "widget-variation-id", Usage: "Optional explicit variation pin. Must belong to the widget's agent. When set, every objective created through the widget runs this variation — bypassing the….", Category: "snapshot = widget"},
					&cli.StringSliceFlag{Name: "widget-origin-allowlist", Usage: "Web origins allowed to embed and use this widget, enforced at the edge on every browser request. Exact origins only (scheme + host + optional port), no paths,…. Repeatable.", Category: "snapshot = widget"},
					&cli.StringFlag{Name: "agent-pool", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-pool"},
					&cli.StringFlag{Name: "agent-pool-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = agent-pool"},
					&cli.StringFlag{Name: "agent-pool-external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = agent-pool"},
					&cli.StringSliceFlag{Name: "agent-pool-label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = agent-pool"},
					&cli.StringFlag{Name: "agent-pool-description", Usage: "Required. Describes when a calling agent should use this pool.", Category: "snapshot = agent-pool"},
					&cli.StringSliceFlag{Name: "agent-pool-state", Usage: "JSON Schema defining the input arguments for this pool's callable tool. When the pool is assigned to an agent variation, this schema tells the LLM what…. KEY=VALUE, KEY:=JSON, or a YAML/JSON document (repeatable).", Category: "snapshot = agent-pool"},
					&cli.StringSliceFlag{Name: "agent-pool-assignment", Usage: "Required. Complete set of member agents, all in the pool's workspace. At least one member is required. Order has no meaning; duplicate agent IDs are invalid. key=value,... over agent-id (repeatable; or a document).", Category: "snapshot = agent-pool"},
					&cli.StringFlag{Name: "agent-pool-instructions", Usage: "Instructions for routing requests to an agent in the pool. If empty, defaults to \"Which agent is best suited to handle this request?\".", Category: "snapshot = agent-pool"},
					&cli.StringFlag{Name: "agent-schedule", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-schedule"},
					&cli.StringFlag{Name: "agent-schedule-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = agent-schedule"},
					&cli.StringFlag{Name: "agent-schedule-external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = agent-schedule"},
					&cli.StringSliceFlag{Name: "agent-schedule-label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = agent-schedule"},
					&cli.StringFlag{Name: "agent-schedule-schedule", Usage: "When to fire. Required. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-schedule"},
					&cli.StringSliceFlag{Name: "agent-schedule-schedule-calendar", Usage: "Wall-clock rules. May be empty if `intervals` is non-empty. One YAML/JSON document per occurrence (literal, @path, or -).", Category: "snapshot = agent-schedule"},
					&cli.StringSliceFlag{Name: "agent-schedule-schedule-interval", Usage: "Duration-based rules. May be empty if `calendars` is non-empty. key=value,... over every, offset (repeatable; or a document).", Category: "snapshot = agent-schedule"},
					&cli.StringFlag{Name: "agent-schedule-schedule-timezone", Usage: "IANA tz name (e.g. \"America/New_York\"). Required. Applies to calendars; intervals fire on wall-clock cadence anchored in this zone.", Category: "snapshot = agent-schedule"},
					&cli.StringFlag{Name: "agent-schedule-overlap-policy", Usage: "What to do when the previous run is still in flight. Defaults to SKIP. One of: allow, skip.", Category: "snapshot = agent-schedule"},
					&cli.StringFlag{Name: "agent-schedule-first-user-message", Usage: "Optional explicit first user message passed to CreateObjective on each fire. Becomes the first user message in the objective's chat history. When unset, the….", Category: "snapshot = agent-schedule"},
					&cli.StringFlag{Name: "agent-schedule-variation-id", Usage: "Optional explicit variation. When unset, the agent's variation_selection_mode chooses per fire.", Category: "snapshot = agent-schedule"},
					&cli.StringSliceFlag{Name: "agent-schedule-system-prompt-data", Usage: "Optional data rendered into the variation's system_prompt_template when each fired objective is created. If the agent has a system_prompt_data_schema, this…. KEY=VALUE, KEY:=JSON, or a YAML/JSON document (repeatable).", Category: "snapshot = agent-schedule"},
					&cli.StringSliceFlag{Name: "agent-schedule-first-user-message-data", Usage: "Optional data rendered into the variation's first_user_message_template when each fired objective is created. Separate from `system_prompt_data`, which renders…. KEY=VALUE, KEY:=JSON, or a YAML/JSON document (repeatable).", Category: "snapshot = agent-schedule"},
					&cli.StringFlag{Name: "agent-schedule-completion-notification", Usage: "Who to notify when an objective this schedule created completes. Unset sends nothing. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-schedule"},
					&cli.StringSliceFlag{Name: "agent-schedule-completion-notification-destination", Usage: "Where to send the notification. The same destination may not be listed twice. One YAML/JSON document per occurrence (literal, @path, or -).", Category: "snapshot = agent-schedule"},
					&cli.BoolFlag{Name: "agent-schedule-completion-notification-include-last-assistant-message", Usage: "Include the agent's last message in the notification, or its structured output when the agent has an output definition. Off by default, because it sends the….", Category: "snapshot = agent-schedule"},
					&cli.StringFlag{Name: "agent-schedule-episodic-memory-key", Usage: "The episodic memory key of every objective this schedule creates, the same as ObjectiveEpisodicConfig.key. Schedules of one agent that set the same key share….", Category: "snapshot = agent-schedule"},
					&cli.StringFlag{Name: "model", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = model"},
					&cli.StringFlag{Name: "model-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = model"},
					&cli.StringFlag{Name: "model-external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = model"},
					&cli.StringSliceFlag{Name: "model-label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = model"},
					&cli.StringFlag{Name: "model-type", Usage: "Defaults to TYPE_LLM. Only language models can run agent variations. One of: llm, decision.", Category: "snapshot = model"},
					&cli.StringFlag{Name: "model-provider", Usage: "Required. The model provider (e.g., \"anthropic\", \"openai\", \"google\").", Category: "snapshot = model"},
					&cli.StringFlag{Name: "model-family", Usage: "Required. The model family (e.g., \"claude-sonnet-4.6\", \"gpt-5.4\", \"gemini-2.5-flash\").", Category: "snapshot = model"},
					&cli.Int32Flag{Name: "model-max-input-tokens", Usage: "Required. Maximum input tokens. Required for LLMs, zero if unknown for decision models.", Category: "snapshot = model"},
					&cli.Int32Flag{Name: "model-max-output-tokens", Usage: "Required. Maximum output tokens. Required for LLMs, zero if unused for decision models.", Category: "snapshot = model"},
					&cli.StringFlag{Name: "model-input-price-per-million-tokens", Usage: "Required. Cost per million input tokens in cents (e.g., 300 = $3.00). On reads this is the effective price: the catalog price unless Model.pricing_override replaces it.….", Category: "snapshot = model"},
					&cli.StringFlag{Name: "model-output-price-per-million-tokens", Usage: "Required. Cost per million output tokens in cents (e.g., 1500 = $15.00). Effective price on reads, see input_price_per_million_tokens.", Category: "snapshot = model"},
					&cli.StringFlag{Name: "model-cached-input-price-per-million-tokens", Usage: "Cost per million input tokens served from the provider's prompt cache, in cents (e.g., 30 = $0.30). Cached tokens are a subset of the input tokens and are….", Category: "snapshot = model"},
					&cli.StringSliceFlag{Name: "model-capability", Usage: "Required. The inference knobs this model supports. Catalog data; drives which ModelConfig fields a variation on this model may set. Reasoning support (and its mode)…. One YAML/JSON document per occurrence (literal, @path, or -).", Category: "snapshot = model"},
					&cli.StringFlag{Name: "model-provider-model-id", Usage: "Required. The identifier the provider expects in inference requests, exactly as the provider spells it: an OpenAI model name, a Vertex publisher model resource, a….", Category: "snapshot = model"},
					&cli.StringFlag{Name: "telemetry-destination", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = telemetry-destination"},
					&cli.StringFlag{Name: "telemetry-destination-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = telemetry-destination"},
					&cli.StringFlag{Name: "telemetry-destination-external-id", Usage: "Required. External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = telemetry-destination"},
					&cli.StringSliceFlag{Name: "telemetry-destination-label", Usage: "Required. Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = telemetry-destination"},
					&cli.StringFlag{Name: "telemetry-destination-traces-endpoint", Usage: "Required. The full OTLP/HTTP traces URL, including its path, such as `https://api.honeycomb.io/v1/traces`. Nothing is appended to it. It must use https, carry no….", Category: "snapshot = telemetry-destination"},
					&cli.StringSliceFlag{Name: "telemetry-destination-header", Usage: "Headers sent with every export request, such as an API key. Values are templates: reference a workspace secret with `{{ secrets.NAME }}`, and build Basic…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = telemetry-destination"},
					&cli.StringSliceFlag{Name: "telemetry-destination-resource-attribute", Usage: "OpenTelemetry resource attributes added to every export, such as `service.name` or a provider's project attribute. Values are sent as written; they are not…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = telemetry-destination"},
					&cli.StringFlag{Name: "telemetry-destination-convention", Usage: "The attribute conventions spans are written in. Defaults to ATTRIBUTE_CONVENTION_GEN_AI. One of: gen-ai, openinference.", Category: "snapshot = telemetry-destination"},
					&cli.Float64Flag{Name: "telemetry-destination-sample-ratio", Usage: "The fraction of conversations sent, greater than 0 and at most 1. Unset sends every conversation. A conversation is an objective and its sub-agents: it is sent….", Category: "snapshot = telemetry-destination"},
					&cli.BoolFlag{Name: "telemetry-destination-disable-compression", Usage: "Send request bodies uncompressed. By default they are gzipped, which every provider tested accepts except Arize.", Category: "snapshot = telemetry-destination"},
					&cli.StringSliceFlag{Name: "telemetry-destination-span-attribute", Usage: "Attributes added to every span this destination receives, for receivers that group or route by a span attribute of their own. Values are templates rendered for…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = telemetry-destination"},
					&cli.StringFlag{Name: "agent-judge", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-judge"},
					&cli.StringFlag{Name: "agent-judge-name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\") Required for resources that users interact with directly.", Category: "snapshot = agent-judge"},
					&cli.StringFlag{Name: "agent-judge-external-id", Usage: "Required. External ID for the resource (e.g., a workflow ID from an external system).", Category: "snapshot = agent-judge"},
					&cli.StringSliceFlag{Name: "agent-judge-label", Usage: "Required. Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document).", Category: "snapshot = agent-judge"},
					&cli.StringFlag{Name: "agent-judge-trigger", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-judge"},
					&cli.StringFlag{Name: "agent-judge-trigger-type", Usage: "Required. One of: manual, idle.", Category: "snapshot = agent-judge"},
					&cli.Float64Flag{Name: "agent-judge-trigger-sampling-percentage", Usage: "", Category: "snapshot = agent-judge"},
					&cli.Int32Flag{Name: "agent-judge-trigger-max-judgements-per-objective", Usage: "Automatic runs only. Defaults to one per judge and source objective.", Category: "snapshot = agent-judge"},
					&cli.StringFlag{Name: "agent-judge-rubric", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-judge"},
					&cli.StringFlag{Name: "agent-judge-rubric-criterion", Usage: "Required.", Category: "snapshot = agent-judge"},
					&cli.StringFlag{Name: "agent-judge-rubric-not-applicable", Usage: "", Category: "snapshot = agent-judge"},
					&cli.StringSliceFlag{Name: "agent-judge-rubric-level", Usage: "Required. key=value,... over name, description (repeatable; or a document).", Category: "snapshot = agent-judge"},
					&cli.Int32Flag{Name: "agent-judge-rubric-flag-below", Usage: "Required.", Category: "snapshot = agent-judge"},
					&cli.StringSliceFlag{Name: "agent-judge-model-config", Usage: "Required. One YAML/JSON document per occurrence (literal, @path, or -).", Category: "snapshot = agent-judge"},
					&cli.StringFlag{Name: "agent-judge-info", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true, Category: "snapshot = agent-judge"},
					&cli.StringFlag{Name: "agent-judge-info-agent-id", Usage: "Required.", Category: "snapshot = agent-judge"},
					&cli.StringSliceFlag{Name: "agent-judge-info-model", Usage: "Required. One YAML/JSON document per occurrence (literal, @path, or -).", Category: "snapshot = agent-judge"},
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
					_stdinInputs := []string{cmd.String("file"), cmd.String("resource-id"), cmd.String("parent-id"), cmd.String("description"), cmd.String("snapshot"), cmd.String("agent"), cmd.String("agent-name"), cmd.String("agent-external-id"), cmd.String("agent-description"), cmd.String("agent-webhook-events-url"), cmd.String("agent-episodic-memory-ttl"), cmd.String("agent-telemetry"), cmd.String("agent-objective-idle-timeout"), cmd.String("agent-variation"), cmd.String("agent-variation-name"), cmd.String("agent-variation-external-id"), cmd.String("agent-variation-system-prompt-template"), cmd.String("agent-variation-progressive-discovery"), cmd.String("agent-variation-constraints"), cmd.String("agent-variation-constraints-inactivity-timeout"), cmd.String("agent-variation-description"), cmd.String("agent-variation-model-config"), cmd.String("agent-variation-model-config-model-id"), cmd.String("agent-variation-compaction-config"), cmd.String("agent-variation-compaction-config-summarization"), cmd.String("agent-variation-compaction-config-summarization-instructions"), cmd.String("agent-variation-compaction-config-tool-result-clearing"), cmd.String("agent-variation-first-user-message-template"), cmd.String("agent-skill"), cmd.String("agent-skill-name"), cmd.String("agent-skill-external-id"), cmd.String("agent-skill-key"), cmd.String("agent-skill-description"), cmd.String("agent-skill-frontmatter"), cmd.String("agent-skill-frontmatter-license"), cmd.String("agent-skill-frontmatter-compatibility"), cmd.String("memory-layer"), cmd.String("memory-layer-name"), cmd.String("memory-layer-external-id"), cmd.String("memory-layer-description"), cmd.String("memory-layer-agent-id"), cmd.String("memory-layer-episodic-key"), cmd.String("memory-entry"), cmd.String("memory-entry-name"), cmd.String("memory-entry-external-id"), cmd.String("memory-entry-key"), cmd.String("memory-entry-description"), cmd.String("memory-entry-content"), cmd.String("tool-set"), cmd.String("tool-set-name"), cmd.String("tool-set-external-id"), cmd.String("tool-set-description"), cmd.String("tool-set-adapter"), cmd.String("tool-set-adapter-mcp"), cmd.String("tool-set-adapter-mcp-url"), cmd.String("tool-set-adapter-mcp-include-tools"), cmd.String("tool-set-adapter-mcp-exclude-tools"), cmd.String("tool-set-adapter-mcp-tool-approvals"), cmd.String("tool-set-adapter-mcp-tool-approvals-only"), cmd.String("tool-set-adapter-mcp-just-in-time"), cmd.String("tool-set-adapter-mcp-elicitation-timeout"), cmd.String("tool-set-adapter-mcp-task-timeout"), cmd.String("tool-set-adapter-http"), cmd.String("tool-set-adapter-http-base-url"), cmd.String("tool-set-adapter-openapi"), cmd.String("tool-set-adapter-openapi-url"), cmd.String("tool-set-adapter-openapi-include-tools"), cmd.String("tool-set-adapter-openapi-exclude-tools"), cmd.String("tool-set-adapter-openapi-tool-approvals"), cmd.String("tool-set-adapter-openapi-tool-approvals-only"), cmd.String("tool-set-adapter-openapi-base-url"), cmd.String("tool-set-adapter-openapi-server-name"), cmd.String("tool-set-adapter-openapi-upload-id"), cmd.String("tool-set-adapter-bare"), cmd.String("tool-set-adapter-bare-content-timeout"), cmd.String("tool"), cmd.String("tool-name"), cmd.String("tool-external-id"), cmd.String("tool-description"), cmd.String("tool-config"), cmd.String("tool-config-http"), cmd.String("tool-config-http-path"), cmd.String("tool-config-http-query"), cmd.String("tool-config-http-request-body-template"), cmd.String("tool-config-http-request-body-content-type"), cmd.String("tool-config-mcp"), cmd.String("tool-config-mcp-annotations"), cmd.String("tool-config-mcp-annotations-title"), cmd.String("tool-config-openapi"), cmd.String("tool-config-openapi-path"), cmd.String("tool-config-openapi-method"), cmd.String("tool-config-bare"), cmd.String("tool-config-bare-always-set-result"), cmd.String("tool-llm-tool-name"), cmd.String("tool-actions"), cmd.String("tool-actions-widget-argument-exposure"), cmd.String("tool-actions-auto-mode"), cmd.String("tool-actions-auto-mode-failure-message"), cmd.String("tool-set-skill"), cmd.String("tool-set-skill-name"), cmd.String("tool-set-skill-external-id"), cmd.String("tool-set-secret"), cmd.String("tool-set-secret-name"), cmd.String("tool-set-secret-external-id"), cmd.String("tool-set-secret-value"), cmd.String("tool-set-secret-remote"), cmd.String("tool-set-secret-remote-url"), cmd.String("workspace-secret"), cmd.String("workspace-secret-name"), cmd.String("workspace-secret-external-id"), cmd.String("workspace-secret-value"), cmd.String("workspace-secret-remote"), cmd.String("workspace-secret-remote-url"), cmd.String("ai-provider-key"), cmd.String("ai-provider-key-name"), cmd.String("ai-provider-key-external-id"), cmd.String("ai-provider-key-credentials"), cmd.String("ai-provider-key-credentials-api-key"), cmd.String("ai-provider-key-credentials-google-service-account"), cmd.String("ai-provider-key-credentials-google-service-account-json"), cmd.String("ai-provider-key-credentials-aws-access-key"), cmd.String("ai-provider-key-credentials-aws-access-key-access-key-id"), cmd.String("ai-provider-key-credentials-aws-access-key-secret-access-key"), cmd.String("ai-provider-key-credentials-aws-access-key-session-token"), cmd.String("ai-provider-key-config"), cmd.String("ai-provider-key-config-openrouter"), cmd.String("ai-provider-key-config-openrouter-region"), cmd.String("ai-provider-key-config-openai"), cmd.String("ai-provider-key-config-openai-organization-id"), cmd.String("ai-provider-key-config-openai-project-id"), cmd.String("ai-provider-key-config-openai-compatible"), cmd.String("ai-provider-key-config-openai-compatible-base-url"), cmd.String("ai-provider-key-config-vertex"), cmd.String("ai-provider-key-config-vertex-project-id"), cmd.String("ai-provider-key-config-vertex-location"), cmd.String("ai-provider-key-config-bedrock"), cmd.String("ai-provider-key-config-bedrock-region"), cmd.String("widget"), cmd.String("widget-name"), cmd.String("widget-external-id"), cmd.String("widget-agent-id"), cmd.String("widget-variation-id"), cmd.String("agent-pool"), cmd.String("agent-pool-name"), cmd.String("agent-pool-external-id"), cmd.String("agent-pool-description"), cmd.String("agent-pool-instructions"), cmd.String("agent-schedule"), cmd.String("agent-schedule-name"), cmd.String("agent-schedule-external-id"), cmd.String("agent-schedule-schedule"), cmd.String("agent-schedule-schedule-timezone"), cmd.String("agent-schedule-first-user-message"), cmd.String("agent-schedule-variation-id"), cmd.String("agent-schedule-completion-notification"), cmd.String("agent-schedule-episodic-memory-key"), cmd.String("model"), cmd.String("model-name"), cmd.String("model-external-id"), cmd.String("model-provider"), cmd.String("model-family"), cmd.String("model-input-price-per-million-tokens"), cmd.String("model-output-price-per-million-tokens"), cmd.String("model-cached-input-price-per-million-tokens"), cmd.String("model-provider-model-id"), cmd.String("telemetry-destination"), cmd.String("telemetry-destination-name"), cmd.String("telemetry-destination-external-id"), cmd.String("telemetry-destination-traces-endpoint"), cmd.String("agent-judge"), cmd.String("agent-judge-name"), cmd.String("agent-judge-external-id"), cmd.String("agent-judge-trigger"), cmd.String("agent-judge-rubric"), cmd.String("agent-judge-rubric-criterion"), cmd.String("agent-judge-rubric-not-applicable"), cmd.String("agent-judge-info"), cmd.String("agent-judge-info-agent-id")}
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-system-prompt-data-schema")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-output-definition")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-variation-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-variation-assignment")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-variation-skill-assignment")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-skill-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-skill-frontmatter-metadata")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("memory-layer-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("memory-entry-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-set-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-set-adapter-mcp-header")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-set-adapter-mcp-include-tools-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-set-adapter-mcp-exclude-tools-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-set-adapter-mcp-tool-approvals-only-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-set-adapter-http-header")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-set-adapter-openapi-header")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-set-adapter-openapi-include-tools-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-set-adapter-openapi-exclude-tools-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-set-adapter-openapi-tool-approvals-only-filter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-set-inline-secret")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-parameter")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-config-http-header")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-actions-parameter-action")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-actions-result-action")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-actions-auto-mode-question")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-set-skill-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("tool-set-secret-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("workspace-secret-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("ai-provider-key-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("ai-provider-key-credentials-header")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("widget-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-pool-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-pool-state")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-pool-assignment")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-schedule-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-schedule-schedule-calendar")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-schedule-schedule-interval")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-schedule-system-prompt-data")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-schedule-first-user-message-data")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-schedule-completion-notification-destination")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("model-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("model-capability")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("telemetry-destination-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("telemetry-destination-header")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("telemetry-destination-resource-attribute")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("telemetry-destination-span-attribute")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-judge-label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-judge-rubric-level")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-judge-model-config")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("agent-judge-info-model")...)
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					var converted commands.RevisionsCreateConversion
					if err := commands.ConvertRevisionsCreate(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Revisions().Create(ctx, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "retrieve",
				DisableSliceFlagSeparator: true,
				Usage:                     "Get a revision by ID",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.BoolFlag{Name: "include-base", Usage: "Also return the resource as it stood before this revision, as base_snapshot, so one call holds both sides of a comparison."},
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
					var converted commands.RevisionsRetrieveConversion
					if err := commands.ConvertRevisionsRetrieve(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Revisions().Retrieve(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "approve",
				DisableSliceFlagSeparator: true,
				Usage:                     "Approve a proposed revision",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.BoolFlag{Name: "validate-only", Usage: "Check whether the approval would succeed without changing anything. The response describes the revision that would be recorded; it is not stored."},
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
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					_stdinInputs := []string{cmd.String("file")}
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // id
					var converted commands.RevisionsApproveConversion
					if err := commands.ConvertRevisionsApprove(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Revisions().Approve(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "reject",
				DisableSliceFlagSeparator: true,
				Usage:                     "Reject a proposed revision",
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
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					pos0 := cmd.Args().Get(0) // id
					var converted commands.RevisionsRejectConversion
					if err := commands.ConvertRevisionsReject(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Revisions().Reject(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "restore",
				DisableSliceFlagSeparator: true,
				Usage:                     "Restore a revision",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.BoolFlag{Name: "validate-only", Usage: "Check whether the restore would succeed without changing anything. The response describes the revision that would be recorded; it is not stored."},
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
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					_stdinInputs := []string{cmd.String("file")}
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // id
					var converted commands.RevisionsRestoreConversion
					if err := commands.ConvertRevisionsRestore(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Revisions().Restore(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
		},
	}
}
