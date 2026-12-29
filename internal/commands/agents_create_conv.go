package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaAgentsCreate = "{\"$defs\":{\"AgentSpec\":{\"properties\":{\"alwaysIncludeSubjectMemories\":{\"description\":\"Always load the asserted subject's memories. Requires\\n enable_episodic_memory. When an objective asserts a subject:\\n\\n * Every memory layer this agent has for that subject loads into the\\n   cascade whatever its episodic key, followed by the agent's layers for\\n   the tenant that have no subject. Without this setting an objective\\n   reads only the layers with its own key or with no key. They rank below\\n   the objective's own memory_cascade references.\\n * The episodic_memory key becomes optional. Without one, the agent stores\\n   memories in its layer for (agent, tenant, subject),\\n   so it remembers the person across objectives with no key from the\\n   caller. With one, the keyed layer receives writes and the subject's\\n   other layers, including that keyless one, still load beneath it.\",\"type\":\"boolean\"},\"description\":{\"description\":\"Description of the agent's purpose\",\"type\":\"string\"},\"enableEpisodicMemory\":{\"description\":\"Enable episodic memory for objectives created for this agent.\\n When true, objective creation requires an episodic_memory key (unless\\n always_include_subject_memories covers it) and the system finds or creates\\n a memory layer for that (agent, tenant, subject, key), letting the agent\\n store and retrieve memories across objectives that share them.\\n Memory is agent-level so all variations of the agent share the same layers.\",\"type\":\"boolean\"},\"episodicMemoryTtl\":{\"description\":\"How long episodic memories should be retained.\\n Each new objective slides the layer's expiry forward by this duration, and\\n stored entries expire this long after they are written.\\n If not set, episodic memories are retained indefinitely.\\n A duration string in seconds, such as \\\"604800s\\\".\",\"type\":\"string\"},\"objectiveIdleTimeout\":{\"description\":\"Continuous time in WAITING before an objective becomes IDLE.\\n Defaults to three hours. Each objective keeps its creation-time setting.\",\"type\":\"string\"},\"outputDefinition\":{\"additionalProperties\":{},\"description\":\"Optional output definition for objectives created for this agent.\\n When provided, Cadenya will append a tool to that will be called by the LLM in use by the variant to extract information in the format provided here.\\n Use this option when you want structured data to be created by your objectives.\",\"type\":\"object\"},\"systemPromptDataSchema\":{\"additionalProperties\":{},\"description\":\"SystemPromptDataSchema enforces the shape of system_prompt_data when objectives are created. This is valuable when using liquid formatting in agent\\n variation system prompt templates. The schema is also used when the agent is attached as a sub-agent, as it becomes the tool's input parameter schema.\\n If omitted, the sub-agent schema will be loaded with a simple \\\"prompt\\\" free text string as its schema.\",\"type\":\"object\"},\"telemetry\":{\"$ref\":\"AgentTelemetryConfig\",\"description\":\"What this agent's objectives send to the workspace's telemetry\\n destinations. An objective keeps the setting its agent had when the\\n objective was created.\"},\"variationSelectionMode\":{\"$ref\":\"AgentSpecVariationSelectionMode\",\"description\":\"Controls how variations are automatically selected when creating objectives\\n Defaults to WEIGHTED when unspecified\"},\"webhookEventsUrl\":{\"description\":\"The URL that Cadenya will send events for any objective assigned to the agent.\",\"type\":\"string\"}},\"type\":\"object\"},\"AgentSpecVariationSelectionMode\":{\"enum\":[\"VARIATION_SELECTION_MODE_RANDOM\",\"VARIATION_SELECTION_MODE_WEIGHTED\"],\"enumShort\":{\"random\":\"VARIATION_SELECTION_MODE_RANDOM\",\"weighted\":\"VARIATION_SELECTION_MODE_WEIGHTED\"},\"type\":\"string\"},\"AgentTelemetryConfig\":{\"properties\":{\"contentCapture\":{\"$ref\":\"AgentTelemetryConfigContentCapture\",\"description\":\"How much content spans carry. Defaults to CONTENT_CAPTURE_METADATA.\"}},\"type\":\"object\"},\"AgentTelemetryConfigContentCapture\":{\"enum\":[\"CONTENT_CAPTURE_NONE\",\"CONTENT_CAPTURE_METADATA\",\"CONTENT_CAPTURE_FULL\"],\"enumShort\":{\"full\":\"CONTENT_CAPTURE_FULL\",\"metadata\":\"CONTENT_CAPTURE_METADATA\",\"none\":\"CONTENT_CAPTURE_NONE\"},\"type\":\"string\"},\"AgentVariationSpec\":{\"properties\":{\"assignments\":{\"description\":\"Complete set of assigned tools, tool sets, sub-agents, and agent pools. Order has no\\n meaning. Duplicate (target kind, canonical target ID) pairs are collapsed.\\n On create, omitted or empty means no assignments. On update, selecting\\n spec.assignments in update_mask replaces the entire set; empty clears it.\",\"items\":{\"$ref\":\"VariationAssignment\"},\"type\":\"array\"},\"compactionConfig\":{\"$ref\":\"AgentVariationSpec_CompactionConfig\",\"description\":\"Compaction configuration for managing context window limits during long-running objectives.\\n When not set, the system uses a default summarization strategy at 75% context window usage.\"},\"constraints\":{\"$ref\":\"AgentVariationSpec_Constraints\",\"description\":\"Execution constraints\"},\"description\":{\"description\":\"Human-readable description of what this variation does or when it should be used\",\"type\":\"string\"},\"firstUserMessageTemplate\":{\"description\":\"Liquid template for the first user message of objectives using this variation.\\n Rendered with CreateObjectiveRequest.first_user_message_data into\\n Objective.first_user_message, the first user message in the LLM chat history.\\n CreateObjectiveRequest.first_user_message, when set, overrides the rendered\\n result. If neither this template nor first_user_message is present, objective\\n creation is rejected with InvalidArgument.\",\"type\":\"string\"},\"modelConfig\":{\"$ref\":\"AgentVariationSpec_ModelConfig\",\"description\":\"Model configuration for this variation\"},\"progressiveDiscovery\":{\"$ref\":\"AgentVariationSpec_ProgressiveDiscovery\",\"description\":\"ProgressiveDiscovery is an optional config that, when set, will load a Cadenya provided tool that\\n can search for tools in the assigned tool sets or tools.\\n\\n Note: Sub-agents and agent pools are always loaded as tools regardless of this value.\"},\"skillAssignments\":{\"description\":\"Skills of the agent that this variation activates. Order has no meaning.\\n At most 32, each skill once, and no two with the same key: the key is\\n what the model uses to pick a skill. A skill of another agent is\\n InvalidArgument.\\n On create, omitted or empty means no skills. On update, selecting\\n spec.skill_assignments in update_mask replaces the entire list; empty\\n clears it.\",\"items\":{\"$ref\":\"VariationSkillAssignment\"},\"type\":\"array\"},\"subAgentEvents\":{\"$ref\":\"AgentVariationSpecSubAgentEvents\",\"description\":\"Which events of this agent's sub-agents appear on the event stream and\\n history of its own widget conversations. Unset means none.\\n\\n The setting covers the sub-agents an objective starts directly. A\\n sub-agent's own sub-agents surface only while every agent on the path\\n also sets it, and at the lowest level on that path. It is read when an\\n objective starts: changing it does not affect objectives already\\n running. A session that can see a sub-agent's event can also act on it\\n (approve or deny the tool call, answer the request for input).\"},\"systemPromptTemplate\":{\"description\":\"Liquid template for the system prompt of objectives using this variation.\\n Rendered with CreateObjectiveRequest.system_prompt_data into Objective.system_prompt.\",\"type\":\"string\"}},\"type\":\"object\"},\"AgentVariationSpecModelConfigReasoningEffort\":{\"enum\":[\"REASONING_EFFORT_NONE\",\"REASONING_EFFORT_LOW\",\"REASONING_EFFORT_MEDIUM\",\"REASONING_EFFORT_HIGH\"],\"enumShort\":{\"high\":\"REASONING_EFFORT_HIGH\",\"low\":\"REASONING_EFFORT_LOW\",\"medium\":\"REASONING_EFFORT_MEDIUM\",\"none\":\"REASONING_EFFORT_NONE\"},\"type\":\"string\"},\"AgentVariationSpecSubAgentEvents\":{\"enum\":[\"SUB_AGENT_EVENTS_NONE\",\"SUB_AGENT_EVENTS_INTERACTIVE\",\"SUB_AGENT_EVENTS_ALL\"],\"enumShort\":{\"all\":\"SUB_AGENT_EVENTS_ALL\",\"interactive\":\"SUB_AGENT_EVENTS_INTERACTIVE\",\"none\":\"SUB_AGENT_EVENTS_NONE\"},\"type\":\"string\"},\"AgentVariationSpec_CompactionConfig\":{\"properties\":{\"summarization\":{\"$ref\":\"CompactionConfig_SummarizationStrategy\",\"description\":\"Strategies — set one or more. When multiple are set, they execute in order:\\n tool_result_clearing → summarization.\\n When none are set, defaults to summarization with the system default prompt.\"},\"toolResultClearing\":{\"$ref\":\"CompactionConfig_ToolResultClearingStrategy\"},\"triggerThreshold\":{\"description\":\"Trigger threshold as a percentage of the model's context window (0.0 to 1.0).\\n When input tokens reach this percentage of the model's limit, compaction triggers.\\n Default: 0.75 (75%)\",\"type\":\"number\"}},\"type\":\"object\"},\"AgentVariationSpec_Constraints\":{\"properties\":{\"inactivityTimeout\":{\"description\":\"No longer enforced. Objectives are not timed out for inactivity: an\\n idle objective stays in its state until it is continued or cancelled.\\n The field is still accepted and stored so existing clients keep\\n working, but it has no effect. Between 1 minute and 24 hours when set,\\n expressed as a duration string in seconds (e.g. \\\"7200s\\\").\\n\\n SDKs represent this as a duration string, like AgentScheduleSpec.every,\\n rather than an integer.\",\"type\":\"string\"},\"maxSubObjectives\":{\"description\":\"The maximum number of sub-objectives that can be created. 0 means no limit.\",\"type\":\"integer\"},\"maxToolCalls\":{\"description\":\"The maximum number of tool calls that can be made. 0 means no limit.\",\"type\":\"integer\"}},\"type\":\"object\"},\"AgentVariationSpec_ModelConfig\":{\"properties\":{\"cachingEnabled\":{\"description\":\"Prompt/token caching. Requires the model's \\\"caching\\\" capability.\\n Presence-tracked tri-state: unset means the default — caching is ON\\n whenever the model has the capability; false opts this variation\\n out; true is an explicit opt-in (equivalent to unset).\",\"type\":\"boolean\"},\"maxOutputTokens\":{\"description\":\"Cap on output tokens per LLM call. Must not exceed the model's\\n spec.max_output_tokens. Requires the model's \\\"maxOutputTokens\\\"\\n capability.\",\"type\":\"integer\"},\"modelId\":{\"description\":\"The model identifier for the agent variation to use. Should be either the reference key (ai-provider.model-name) or the canonical model ID (e.g.: \\\"model_ABC123\\\")\",\"type\":\"string\"},\"reasoningEffort\":{\"$ref\":\"AgentVariationSpecModelConfigReasoningEffort\",\"description\":\"Reasoning effort. Requires the model's \\\"reasoning\\\" capability.\"},\"stopSequences\":{\"description\":\"Sequences that stop generation when produced. Empty means none.\\n No count cap here — providers impose their own limits (surfaced as\\n the \\\"stopSequences\\\" capability's `limit` on the model spec), and it\\n is the caller's responsibility to stay within the selected model's\\n limit. Requires the model's \\\"stopSequences\\\" capability.\",\"items\":{\"type\":\"string\"},\"type\":\"array\"},\"streamingEnabled\":{\"description\":\"Token streaming. Requires the model's \\\"streaming\\\" capability.\\n Presence-tracked tri-state: unset means the default — completions\\n stream whenever the model has the capability, so live streams that\\n set includeDeltas receive text as it is generated; false opts this\\n variation out (for example, for a provider credential that is not\\n allowed to stream); true is an explicit opt-in (equivalent to unset).\",\"type\":\"boolean\"},\"temperature\":{\"description\":\"Sampling temperature for model inference (0.0 to 1.0)\\n Lower values produce more deterministic outputs, higher values increase randomness.\\n Presence-tracked so a deliberate 0.0 (fully deterministic) is\\n distinguishable from unset.\",\"type\":\"number\"},\"topK\":{\"description\":\"Only sample from the top_k most likely tokens.\\n Requires the model's \\\"topK\\\" capability.\",\"type\":\"integer\"},\"topP\":{\"description\":\"Nucleus sampling: only tokens comprising the top_p probability mass\\n are considered. Requires the model's \\\"topP\\\" capability.\",\"type\":\"number\"}},\"required\":[\"modelId\"],\"type\":\"object\"},\"AgentVariationSpec_ProgressiveDiscovery\":{\"properties\":{\"hints\":{\"description\":\"Free-text guidance appended to the discoverable-tools appendix in the\\n system prompt. Hints steer the model's choice of tool names; they do not\\n filter or rank anything, because tool_search matches names exactly rather\\n than searching.\",\"items\":{\"type\":\"string\"},\"type\":\"array\"},\"maxTools\":{\"description\":\"The most tool names tool_search will load in a single call. Requesting more\\n than this returns an error telling the model to retry in smaller batches --\\n it is a per-call batch limit, not a ceiling on how many tools an objective\\n may end up with.\",\"type\":\"integer\"}},\"type\":\"object\"},\"CompactionConfig_SummarizationStrategy\":{\"properties\":{\"instructions\":{\"description\":\"Custom instructions that guide what the summarizer preserves.\\n Replaces the default summarization prompt entirely.\\n Example: \\\"Preserve all code snippets, variable names, and technical decisions.\\\"\",\"type\":\"string\"}},\"type\":\"object\"},\"CompactionConfig_ToolResultClearingStrategy\":{\"properties\":{\"preserveRecentResults\":{\"description\":\"Number of most recent tool call results to keep intact.\\n Older tool results have their content replaced with \\\"[result cleared]\\\"\\n while preserving the assistant tool call message (function name, arguments).\\n Default: 2\",\"type\":\"integer\"}},\"type\":\"object\"},\"CreateAgentVariationRequest\":{\"properties\":{\"metadata\":{\"$ref\":\"CreateResourceMetadata\"},\"spec\":{\"$ref\":\"AgentVariationSpec\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"},\"CreateResourceMetadata\":{\"properties\":{\"externalId\":{\"description\":\"External ID for the resource (e.g., a workflow ID from an external system)\",\"type\":\"string\"},\"labels\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Key-value pairs for categorization and filtering. Values are 0-63\\n alphanumeric characters with \\\"-\\\", \\\"_\\\", or \\\".\\\" allowed between; keys\\n follow the same shape and additionally accept an optional DNS-subdomain\\n prefix (e.g. \\\"cadenya.com/\\\") of at most 253 characters.\\n Examples: {\\\"environment\\\": \\\"production\\\", \\\"team\\\": \\\"platform\\\", \\\"version\\\": \\\"v2\\\"}\",\"type\":\"object\"},\"name\":{\"description\":\"Human-readable name for the resource (e.g., \\\"Customer Support Agent\\\", \\\"Email Tool\\\")\",\"type\":\"string\"}},\"required\":[\"name\"],\"type\":\"object\"},\"VariationAssignment\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"VariationAssignment_ToolId\"},{\"$ref\":\"VariationAssignment_ToolSetId\"},{\"$ref\":\"VariationAssignment_SubAgentId\"},{\"$ref\":\"VariationAssignment_AgentPoolId\"}]},\"VariationAssignment_AgentPoolId\":{\"properties\":{\"agentPoolId\":{\"description\":\"Canonical agent pool ID. Attaches the pool as a single callable target.\",\"type\":\"string\"},\"type\":{\"const\":\"agentPoolId\"}},\"required\":[\"type\",\"agentPoolId\"],\"type\":\"object\"},\"VariationAssignment_SubAgentId\":{\"properties\":{\"subAgentId\":{\"description\":\"Canonical sub-agent ID.\",\"type\":\"string\"},\"type\":{\"const\":\"subAgentId\"}},\"required\":[\"type\",\"subAgentId\"],\"type\":\"object\"},\"VariationAssignment_ToolId\":{\"properties\":{\"toolId\":{\"description\":\"Canonical tool ID.\",\"type\":\"string\"},\"type\":{\"const\":\"toolId\"}},\"required\":[\"type\",\"toolId\"],\"type\":\"object\"},\"VariationAssignment_ToolSetId\":{\"properties\":{\"toolSetId\":{\"description\":\"Canonical tool set ID.\",\"type\":\"string\"},\"type\":{\"const\":\"toolSetId\"}},\"required\":[\"type\",\"toolSetId\"],\"type\":\"object\"},\"VariationSkillAssignment\":{\"properties\":{\"execution\":{\"$ref\":\"VariationSkillAssignmentExecution\",\"description\":\"How the skill runs on this variation. Unset on input means inline. Reads\\n always return the mode in effect.\"},\"skillId\":{\"description\":\"Accepts the canonical agentskill_… ID or external_id:<value> on input.\\n Reads always return the canonical ID.\",\"type\":\"string\"}},\"required\":[\"skillId\",\"execution\"],\"type\":\"object\"},\"VariationSkillAssignmentExecution\":{\"enum\":[\"SKILL_EXECUTION_INLINE\",\"SKILL_EXECUTION_SUB_AGENT\"],\"enumShort\":{\"inline\":\"SKILL_EXECUTION_INLINE\",\"sub-agent\":\"SKILL_EXECUTION_SUB_AGENT\"},\"type\":\"string\"}},\"properties\":{\"defaultVariation\":{\"$ref\":\"CreateAgentVariationRequest\"},\"metadata\":{\"$ref\":\"CreateResourceMetadata\"},\"spec\":{\"$ref\":\"AgentSpec\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"}"

// AgentsCreateConversion is the typed request produced from one urfave command.
type AgentsCreateConversion struct {
	Params sdk.AgentCreateParams
	Body   any
}

// ConvertAgentsCreate reads urfave values according to Redwood's operation IR.
func ConvertAgentsCreate(cmd *cli.Command, out *AgentsCreateConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	_schema := parseBodySchema(bodySchemaAgentsCreate)
	_body := newBodyBuilder()
	_strict := cmd.Bool("strict")
	var _rawBody any
	if cmd.IsSet("file") {
		if err := _body.applyFile("file", cmd.String("file"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("metadata") {
		if err := _body.applyDoc("metadata", []string{"metadata"}, cmd.String("metadata"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("spec") {
		if err := _body.applyDoc("spec", []string{"spec"}, cmd.String("spec"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("telemetry") {
		if err := _body.applyDoc("telemetry", []string{"spec", "telemetry"}, cmd.String("telemetry"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation") {
		if err := _body.applyDoc("default-variation", []string{"defaultVariation"}, cmd.String("default-variation"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-discovery") {
		if err := _body.applyDoc("default-variation-discovery", []string{"defaultVariation", "spec", "progressiveDiscovery"}, cmd.String("default-variation-discovery"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-constraints") {
		if err := _body.applyDoc("default-variation-constraints", []string{"defaultVariation", "spec", "constraints"}, cmd.String("default-variation-constraints"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-model") {
		if err := _body.applyDoc("default-variation-model", []string{"defaultVariation", "spec", "modelConfig"}, cmd.String("default-variation-model"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-compaction") {
		if err := _body.applyDoc("default-variation-compaction", []string{"defaultVariation", "spec", "compactionConfig"}, cmd.String("default-variation-compaction"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-compaction-summarization") {
		if err := _body.applyDoc("default-variation-compaction-summarization", []string{"defaultVariation", "spec", "compactionConfig", "summarization"}, cmd.String("default-variation-compaction-summarization"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-compaction-tool-result-clearing") {
		if err := _body.applyDoc("default-variation-compaction-tool-result-clearing", []string{"defaultVariation", "spec", "compactionConfig", "toolResultClearing"}, cmd.String("default-variation-compaction-tool-result-clearing"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("name") {
		_v, err := stringArg("name", cmd.String("name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("name", []string{"metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("external-id") {
		_v, err := stringArg("external-id", cmd.String("external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("external-id", []string{"metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("label") {
		if err := _body.applyEntries("label", []string{"metadata", "labels"}, cmd.StringSlice("label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("description") {
		_v, err := stringArg("description", cmd.String("description"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("description", []string{"spec", "description"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("webhook-events-url") {
		_v, err := stringArg("webhook-events-url", cmd.String("webhook-events-url"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("webhook-events-url", []string{"spec", "webhookEventsUrl"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("variation-selection-mode") {
		_v, err := enumSpec{Values: []string{"VARIATION_SELECTION_MODE_RANDOM", "VARIATION_SELECTION_MODE_WEIGHTED"}, Short: []string{"random", "weighted"}}.parse("variation-selection-mode", cmd.String("variation-selection-mode"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("variation-selection-mode", []string{"spec", "variationSelectionMode"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("system-prompt-data-schema") {
		if err := _body.applyEntryDocs("system-prompt-data-schema", []string{"spec", "systemPromptDataSchema"}, cmd.StringSlice("system-prompt-data-schema")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("output-definition") {
		if err := _body.applyEntryDocs("output-definition", []string{"spec", "outputDefinition"}, cmd.StringSlice("output-definition")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("enable-episodic-memory") {
		if err := _body.set("enable-episodic-memory", []string{"spec", "enableEpisodicMemory"}, cmd.Bool("enable-episodic-memory")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("episodic-memory-ttl") {
		_v, err := stringArg("episodic-memory-ttl", cmd.String("episodic-memory-ttl"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("episodic-memory-ttl", []string{"spec", "episodicMemoryTtl"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("always-include-subject-memories") {
		if err := _body.set("always-include-subject-memories", []string{"spec", "alwaysIncludeSubjectMemories"}, cmd.Bool("always-include-subject-memories")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("telemetry-content-capture") {
		_v, err := enumSpec{Values: []string{"CONTENT_CAPTURE_NONE", "CONTENT_CAPTURE_METADATA", "CONTENT_CAPTURE_FULL"}, Short: []string{"none", "metadata", "full"}}.parse("telemetry-content-capture", cmd.String("telemetry-content-capture"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("telemetry-content-capture", []string{"spec", "telemetry", "contentCapture"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("objective-idle-timeout") {
		_v, err := stringArg("objective-idle-timeout", cmd.String("objective-idle-timeout"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("objective-idle-timeout", []string{"spec", "objectiveIdleTimeout"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-name") {
		_v, err := stringArg("default-variation-name", cmd.String("default-variation-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("default-variation-name", []string{"defaultVariation", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-external-id") {
		_v, err := stringArg("default-variation-external-id", cmd.String("default-variation-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("default-variation-external-id", []string{"defaultVariation", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-label") {
		if err := _body.applyEntries("default-variation-label", []string{"defaultVariation", "metadata", "labels"}, cmd.StringSlice("default-variation-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-system-prompt-template") {
		_v, err := stringArg("default-variation-system-prompt-template", cmd.String("default-variation-system-prompt-template"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("default-variation-system-prompt-template", []string{"defaultVariation", "spec", "systemPromptTemplate"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-discovery-max-tools") {
		if err := _body.set("default-variation-discovery-max-tools", []string{"defaultVariation", "spec", "progressiveDiscovery", "maxTools"}, cmd.Int32("default-variation-discovery-max-tools")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-discovery-hint") {
		if err := _body.applyScalarItems("default-variation-discovery-hint", []string{"defaultVariation", "spec", "progressiveDiscovery", "hints"}, cmd.StringSlice("default-variation-discovery-hint"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-constraints-max-tool-calls") {
		if err := _body.set("default-variation-constraints-max-tool-calls", []string{"defaultVariation", "spec", "constraints", "maxToolCalls"}, cmd.Int32("default-variation-constraints-max-tool-calls")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-constraints-max-sub-objectives") {
		if err := _body.set("default-variation-constraints-max-sub-objectives", []string{"defaultVariation", "spec", "constraints", "maxSubObjectives"}, cmd.Int32("default-variation-constraints-max-sub-objectives")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-constraints-inactivity-timeout") {
		_v, err := stringArg("default-variation-constraints-inactivity-timeout", cmd.String("default-variation-constraints-inactivity-timeout"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("default-variation-constraints-inactivity-timeout", []string{"defaultVariation", "spec", "constraints", "inactivityTimeout"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-description") {
		_v, err := stringArg("default-variation-description", cmd.String("default-variation-description"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("default-variation-description", []string{"defaultVariation", "spec", "description"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-model-id") {
		_v, err := stringArg("default-variation-model-id", cmd.String("default-variation-model-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("default-variation-model-id", []string{"defaultVariation", "spec", "modelConfig", "modelId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-model-temperature") {
		if err := _body.set("default-variation-model-temperature", []string{"defaultVariation", "spec", "modelConfig", "temperature"}, cmd.Float32("default-variation-model-temperature")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-model-top-p") {
		if err := _body.set("default-variation-model-top-p", []string{"defaultVariation", "spec", "modelConfig", "topP"}, cmd.Float32("default-variation-model-top-p")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-model-top-k") {
		if err := _body.set("default-variation-model-top-k", []string{"defaultVariation", "spec", "modelConfig", "topK"}, cmd.Int32("default-variation-model-top-k")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-model-stop-sequence") {
		if err := _body.applyScalarItems("default-variation-model-stop-sequence", []string{"defaultVariation", "spec", "modelConfig", "stopSequences"}, cmd.StringSlice("default-variation-model-stop-sequence"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-model-max-output-tokens") {
		if err := _body.set("default-variation-model-max-output-tokens", []string{"defaultVariation", "spec", "modelConfig", "maxOutputTokens"}, cmd.Int32("default-variation-model-max-output-tokens")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-model-reasoning-effort") {
		_v, err := enumSpec{Values: []string{"REASONING_EFFORT_NONE", "REASONING_EFFORT_LOW", "REASONING_EFFORT_MEDIUM", "REASONING_EFFORT_HIGH"}, Short: []string{"none", "low", "medium", "high"}}.parse("default-variation-model-reasoning-effort", cmd.String("default-variation-model-reasoning-effort"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("default-variation-model-reasoning-effort", []string{"defaultVariation", "spec", "modelConfig", "reasoningEffort"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-model-caching-enabled") {
		if err := _body.set("default-variation-model-caching-enabled", []string{"defaultVariation", "spec", "modelConfig", "cachingEnabled"}, cmd.Bool("default-variation-model-caching-enabled")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-model-streaming-enabled") {
		if err := _body.set("default-variation-model-streaming-enabled", []string{"defaultVariation", "spec", "modelConfig", "streamingEnabled"}, cmd.Bool("default-variation-model-streaming-enabled")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-compaction-trigger-threshold") {
		if err := _body.set("default-variation-compaction-trigger-threshold", []string{"defaultVariation", "spec", "compactionConfig", "triggerThreshold"}, cmd.Float32("default-variation-compaction-trigger-threshold")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-compaction-summarization-instructions") {
		_v, err := stringArg("default-variation-compaction-summarization-instructions", cmd.String("default-variation-compaction-summarization-instructions"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("default-variation-compaction-summarization-instructions", []string{"defaultVariation", "spec", "compactionConfig", "summarization", "instructions"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-compaction-tool-result-clearing-preserve-recent-results") {
		if err := _body.set("default-variation-compaction-tool-result-clearing-preserve-recent-results", []string{"defaultVariation", "spec", "compactionConfig", "toolResultClearing", "preserveRecentResults"}, cmd.Int32("default-variation-compaction-tool-result-clearing-preserve-recent-results")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-first-user-message-template") {
		_v, err := stringArg("default-variation-first-user-message-template", cmd.String("default-variation-first-user-message-template"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("default-variation-first-user-message-template", []string{"defaultVariation", "spec", "firstUserMessageTemplate"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-assignment") {
		if err := _body.applyDocItems("default-variation-assignment", []string{"defaultVariation", "spec", "assignments"}, cmd.StringSlice("default-variation-assignment")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-sub-agent-events") {
		_v, err := enumSpec{Values: []string{"SUB_AGENT_EVENTS_NONE", "SUB_AGENT_EVENTS_INTERACTIVE", "SUB_AGENT_EVENTS_ALL"}, Short: []string{"none", "interactive", "all"}}.parse("default-variation-sub-agent-events", cmd.String("default-variation-sub-agent-events"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("default-variation-sub-agent-events", []string{"defaultVariation", "spec", "subAgentEvents"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("default-variation-skill-assignment") {
		if err := _body.applyShorthandItems("default-variation-skill-assignment", []string{"defaultVariation", "spec", "skillAssignments"}, cmd.StringSlice("default-variation-skill-assignment"), shorthandSpec{Fields: []shorthandField{{Wire: "skillId", Key: "skill-id", Kind: scalarString, Enum: nil, Required: true}, {Wire: "execution", Key: "execution", Kind: scalarString, Enum: &enumSpec{Values: []string{"SKILL_EXECUTION_INLINE", "SKILL_EXECUTION_SUB_AGENT"}, Short: []string{"inline", "sub-agent"}}, Required: true}}}); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if err := _body.finish(_schema, map[string]string{"metadata": "--metadata", "metadata.name": "--name", "metadata.externalId": "--external-id", "metadata.labels": "--label", "spec": "--spec", "spec.description": "--description", "spec.webhookEventsUrl": "--webhook-events-url", "spec.variationSelectionMode": "--variation-selection-mode", "spec.systemPromptDataSchema": "--system-prompt-data-schema", "spec.outputDefinition": "--output-definition", "spec.enableEpisodicMemory": "--enable-episodic-memory", "spec.episodicMemoryTtl": "--episodic-memory-ttl", "spec.alwaysIncludeSubjectMemories": "--always-include-subject-memories", "spec.telemetry": "--telemetry", "spec.telemetry.contentCapture": "--telemetry-content-capture", "spec.objectiveIdleTimeout": "--objective-idle-timeout", "defaultVariation": "--default-variation", "defaultVariation.metadata.name": "--default-variation-name", "defaultVariation.metadata.externalId": "--default-variation-external-id", "defaultVariation.metadata.labels": "--default-variation-label", "defaultVariation.spec.systemPromptTemplate": "--default-variation-system-prompt-template", "defaultVariation.spec.progressiveDiscovery": "--default-variation-discovery", "defaultVariation.spec.progressiveDiscovery.maxTools": "--default-variation-discovery-max-tools", "defaultVariation.spec.progressiveDiscovery.hints": "--default-variation-discovery-hint", "defaultVariation.spec.constraints": "--default-variation-constraints", "defaultVariation.spec.constraints.maxToolCalls": "--default-variation-constraints-max-tool-calls", "defaultVariation.spec.constraints.maxSubObjectives": "--default-variation-constraints-max-sub-objectives", "defaultVariation.spec.constraints.inactivityTimeout": "--default-variation-constraints-inactivity-timeout", "defaultVariation.spec.description": "--default-variation-description", "defaultVariation.spec.modelConfig": "--default-variation-model", "defaultVariation.spec.modelConfig.modelId": "--default-variation-model-id", "defaultVariation.spec.modelConfig.temperature": "--default-variation-model-temperature", "defaultVariation.spec.modelConfig.topP": "--default-variation-model-top-p", "defaultVariation.spec.modelConfig.topK": "--default-variation-model-top-k", "defaultVariation.spec.modelConfig.stopSequences": "--default-variation-model-stop-sequence", "defaultVariation.spec.modelConfig.maxOutputTokens": "--default-variation-model-max-output-tokens", "defaultVariation.spec.modelConfig.reasoningEffort": "--default-variation-model-reasoning-effort", "defaultVariation.spec.modelConfig.cachingEnabled": "--default-variation-model-caching-enabled", "defaultVariation.spec.modelConfig.streamingEnabled": "--default-variation-model-streaming-enabled", "defaultVariation.spec.compactionConfig": "--default-variation-compaction", "defaultVariation.spec.compactionConfig.triggerThreshold": "--default-variation-compaction-trigger-threshold", "defaultVariation.spec.compactionConfig.summarization": "--default-variation-compaction-summarization", "defaultVariation.spec.compactionConfig.summarization.instructions": "--default-variation-compaction-summarization-instructions", "defaultVariation.spec.compactionConfig.toolResultClearing": "--default-variation-compaction-tool-result-clearing", "defaultVariation.spec.compactionConfig.toolResultClearing.preserveRecentResults": "--default-variation-compaction-tool-result-clearing-preserve-recent-results", "defaultVariation.spec.firstUserMessageTemplate": "--default-variation-first-user-message-template", "defaultVariation.spec.assignments": "--default-variation-assignment", "defaultVariation.spec.subAgentEvents": "--default-variation-sub-agent-events", "defaultVariation.spec.skillAssignments": "--default-variation-skill-assignment"}, _strict); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	_ = _rawBody
	for _k, _v := range _body.body {
		values[_k] = _v
	}
	if err := decodeParams(values, &out.Params); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	out.Body = _body.body
	return nil
}
