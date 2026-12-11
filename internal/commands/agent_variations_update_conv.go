package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaAgentVariationsUpdate = "{\"$defs\":{\"AgentVariationSpec\":{\"properties\":{\"assignments\":{\"description\":\"Complete set of assigned tools, tool sets, sub-agents, and agent pools. Order has no\\n meaning. Duplicate (target kind, canonical target ID) pairs are collapsed.\\n On create, omitted or empty means no assignments. On update, selecting\\n spec.assignments in update_mask replaces the entire set; empty clears it.\",\"items\":{\"$ref\":\"VariationAssignment\"},\"type\":\"array\"},\"compactionConfig\":{\"$ref\":\"AgentVariationSpec_CompactionConfig\",\"description\":\"Compaction configuration for managing context window limits during long-running objectives.\\n When not set, the system uses a default summarization strategy at 75% context window usage.\"},\"constraints\":{\"$ref\":\"AgentVariationSpec_Constraints\",\"description\":\"Execution constraints\"},\"description\":{\"description\":\"Human-readable description of what this variation does or when it should be used\",\"type\":\"string\"},\"firstUserMessageTemplate\":{\"description\":\"Liquid template for the first user message of objectives using this variation.\\n Rendered with CreateObjectiveRequest.first_user_message_data into\\n Objective.first_user_message, the first user message in the LLM chat history.\\n CreateObjectiveRequest.first_user_message, when set, overrides the rendered\\n result. If neither this template nor first_user_message is present, objective\\n creation is rejected with InvalidArgument.\",\"type\":\"string\"},\"modelConfig\":{\"$ref\":\"AgentVariationSpec_ModelConfig\",\"description\":\"Model configuration for this variation\"},\"progressiveDiscovery\":{\"$ref\":\"AgentVariationSpec_ProgressiveDiscovery\",\"description\":\"ProgressiveDiscovery is an optional config that, when set, will load a Cadenya provided tool that\\n can search for tools in the assigned tool sets or tools.\\n\\n Note: Sub-agents and agent pools are always loaded as tools regardless of this value.\"},\"skillAssignments\":{\"description\":\"Skills of the agent that this variation activates. Order has no meaning.\\n At most 32, each skill once, and no two with the same key: the key is\\n what the model uses to pick a skill. A skill of another agent is\\n InvalidArgument.\\n On create, omitted or empty means no skills. On update, selecting\\n spec.skill_assignments in update_mask replaces the entire list; empty\\n clears it.\",\"items\":{\"$ref\":\"VariationSkillAssignment\"},\"type\":\"array\"},\"subAgentEvents\":{\"$ref\":\"AgentVariationSpecSubAgentEvents\",\"description\":\"Which events of this agent's sub-agents appear on the event stream and\\n history of its own widget conversations. Unset means none.\\n\\n The setting covers the sub-agents an objective starts directly. A\\n sub-agent's own sub-agents surface only while every agent on the path\\n also sets it, and at the lowest level on that path. It is read when an\\n objective starts: changing it does not affect objectives already\\n running. A session that can see a sub-agent's event can also act on it\\n (approve or deny the tool call, answer the request for input).\"},\"systemPromptTemplate\":{\"description\":\"Liquid template for the system prompt of objectives using this variation.\\n Rendered with CreateObjectiveRequest.system_prompt_data into Objective.system_prompt.\",\"type\":\"string\"}},\"type\":\"object\"},\"AgentVariationSpecModelConfigReasoningEffort\":{\"enum\":[\"REASONING_EFFORT_NONE\",\"REASONING_EFFORT_LOW\",\"REASONING_EFFORT_MEDIUM\",\"REASONING_EFFORT_HIGH\"],\"enumShort\":{\"high\":\"REASONING_EFFORT_HIGH\",\"low\":\"REASONING_EFFORT_LOW\",\"medium\":\"REASONING_EFFORT_MEDIUM\",\"none\":\"REASONING_EFFORT_NONE\"},\"type\":\"string\"},\"AgentVariationSpecSubAgentEvents\":{\"enum\":[\"SUB_AGENT_EVENTS_NONE\",\"SUB_AGENT_EVENTS_INTERACTIVE\",\"SUB_AGENT_EVENTS_ALL\"],\"enumShort\":{\"all\":\"SUB_AGENT_EVENTS_ALL\",\"interactive\":\"SUB_AGENT_EVENTS_INTERACTIVE\",\"none\":\"SUB_AGENT_EVENTS_NONE\"},\"type\":\"string\"},\"AgentVariationSpec_CompactionConfig\":{\"properties\":{\"summarization\":{\"$ref\":\"CompactionConfig_SummarizationStrategy\",\"description\":\"Strategies — set one or more. When multiple are set, they execute in order:\\n tool_result_clearing → summarization.\\n When none are set, defaults to summarization with the system default prompt.\"},\"toolResultClearing\":{\"$ref\":\"CompactionConfig_ToolResultClearingStrategy\"},\"triggerThreshold\":{\"description\":\"Trigger threshold as a percentage of the model's context window (0.0 to 1.0).\\n When input tokens reach this percentage of the model's limit, compaction triggers.\\n Default: 0.75 (75%)\",\"type\":\"number\"}},\"type\":\"object\"},\"AgentVariationSpec_Constraints\":{\"properties\":{\"inactivityTimeout\":{\"description\":\"No longer enforced. Objectives are not timed out for inactivity: an\\n idle objective stays in its state until it is continued or cancelled.\\n The field is still accepted and stored so existing clients keep\\n working, but it has no effect. Between 1 minute and 24 hours when set,\\n expressed as a duration string in seconds (e.g. \\\"7200s\\\").\\n\\n SDKs represent this as a duration string, like AgentScheduleSpec.every,\\n rather than an integer.\",\"type\":\"string\"},\"maxSubObjectives\":{\"description\":\"The maximum number of sub-objectives that can be created. 0 means no limit.\",\"type\":\"integer\"},\"maxToolCalls\":{\"description\":\"The maximum number of tool calls that can be made. 0 means no limit.\",\"type\":\"integer\"}},\"type\":\"object\"},\"AgentVariationSpec_ModelConfig\":{\"properties\":{\"cachingEnabled\":{\"description\":\"Prompt/token caching. Requires the model's \\\"caching\\\" capability.\\n Presence-tracked tri-state: unset means the default — caching is ON\\n whenever the model has the capability; false opts this variation\\n out; true is an explicit opt-in (equivalent to unset).\",\"type\":\"boolean\"},\"maxOutputTokens\":{\"description\":\"Cap on output tokens per LLM call. Must not exceed the model's\\n spec.max_output_tokens. Requires the model's \\\"maxOutputTokens\\\"\\n capability.\",\"type\":\"integer\"},\"modelId\":{\"description\":\"The model identifier for the agent variation to use. Should be either the reference key (ai-provider.model-name) or the canonical model ID (e.g.: \\\"model_ABC123\\\")\",\"type\":\"string\"},\"reasoningEffort\":{\"$ref\":\"AgentVariationSpecModelConfigReasoningEffort\",\"description\":\"Reasoning effort. Requires the model's \\\"reasoning\\\" capability.\"},\"stopSequences\":{\"description\":\"Sequences that stop generation when produced. Empty means none.\\n No count cap here — providers impose their own limits (surfaced as\\n the \\\"stopSequences\\\" capability's `limit` on the model spec), and it\\n is the caller's responsibility to stay within the selected model's\\n limit. Requires the model's \\\"stopSequences\\\" capability.\",\"items\":{\"type\":\"string\"},\"type\":\"array\"},\"streamingEnabled\":{\"description\":\"Token streaming. Requires the model's \\\"streaming\\\" capability.\\n Presence-tracked tri-state: unset means the default — completions\\n stream whenever the model has the capability, so live streams that\\n set includeDeltas receive text as it is generated; false opts this\\n variation out (for example, for a provider credential that is not\\n allowed to stream); true is an explicit opt-in (equivalent to unset).\",\"type\":\"boolean\"},\"temperature\":{\"description\":\"Sampling temperature for model inference (0.0 to 1.0)\\n Lower values produce more deterministic outputs, higher values increase randomness.\\n Presence-tracked so a deliberate 0.0 (fully deterministic) is\\n distinguishable from unset.\",\"type\":\"number\"},\"topK\":{\"description\":\"Only sample from the top_k most likely tokens.\\n Requires the model's \\\"topK\\\" capability.\",\"type\":\"integer\"},\"topP\":{\"description\":\"Nucleus sampling: only tokens comprising the top_p probability mass\\n are considered. Requires the model's \\\"topP\\\" capability.\",\"type\":\"number\"}},\"required\":[\"modelId\"],\"type\":\"object\"},\"AgentVariationSpec_ProgressiveDiscovery\":{\"properties\":{\"hints\":{\"description\":\"Free-text guidance appended to the discoverable-tools appendix in the\\n system prompt. Hints steer the model's choice of tool names; they do not\\n filter or rank anything, because tool_search matches names exactly rather\\n than searching.\",\"items\":{\"type\":\"string\"},\"type\":\"array\"},\"maxTools\":{\"description\":\"The most tool names tool_search will load in a single call. Requesting more\\n than this returns an error telling the model to retry in smaller batches --\\n it is a per-call batch limit, not a ceiling on how many tools an objective\\n may end up with.\",\"type\":\"integer\"}},\"type\":\"object\"},\"CompactionConfig_SummarizationStrategy\":{\"properties\":{\"instructions\":{\"description\":\"Custom instructions that guide what the summarizer preserves.\\n Replaces the default summarization prompt entirely.\\n Example: \\\"Preserve all code snippets, variable names, and technical decisions.\\\"\",\"type\":\"string\"}},\"type\":\"object\"},\"CompactionConfig_ToolResultClearingStrategy\":{\"properties\":{\"preserveRecentResults\":{\"description\":\"Number of most recent tool call results to keep intact.\\n Older tool results have their content replaced with \\\"[result cleared]\\\"\\n while preserving the assistant tool call message (function name, arguments).\\n Default: 2\",\"type\":\"integer\"}},\"type\":\"object\"},\"UpdateResourceMetadata\":{\"properties\":{\"externalId\":{\"description\":\"External ID for the resource (e.g., a workflow ID from an external system)\",\"type\":\"string\"},\"labels\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Key-value pairs for categorization and filtering. Values are 0-63\\n alphanumeric characters with \\\"-\\\", \\\"_\\\", or \\\".\\\" allowed between; keys\\n follow the same shape and additionally accept an optional DNS-subdomain\\n prefix (e.g. \\\"cadenya.com/\\\") of at most 253 characters.\\n Examples: {\\\"environment\\\": \\\"production\\\", \\\"team\\\": \\\"platform\\\", \\\"version\\\": \\\"v2\\\"}\",\"type\":\"object\"},\"name\":{\"description\":\"Human-readable name for the resource (e.g., \\\"Customer Support Agent\\\", \\\"Email Tool\\\")\",\"type\":\"string\"}},\"required\":[\"name\"],\"type\":\"object\"},\"VariationAssignment\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"VariationAssignment_ToolId\"},{\"$ref\":\"VariationAssignment_ToolSetId\"},{\"$ref\":\"VariationAssignment_SubAgentId\"},{\"$ref\":\"VariationAssignment_AgentPoolId\"}]},\"VariationAssignment_AgentPoolId\":{\"properties\":{\"agentPoolId\":{\"description\":\"Canonical agent pool ID. Attaches the pool as a single callable target.\",\"type\":\"string\"},\"type\":{\"const\":\"agentPoolId\"}},\"required\":[\"type\",\"agentPoolId\"],\"type\":\"object\"},\"VariationAssignment_SubAgentId\":{\"properties\":{\"subAgentId\":{\"description\":\"Canonical sub-agent ID.\",\"type\":\"string\"},\"type\":{\"const\":\"subAgentId\"}},\"required\":[\"type\",\"subAgentId\"],\"type\":\"object\"},\"VariationAssignment_ToolId\":{\"properties\":{\"toolId\":{\"description\":\"Canonical tool ID.\",\"type\":\"string\"},\"type\":{\"const\":\"toolId\"}},\"required\":[\"type\",\"toolId\"],\"type\":\"object\"},\"VariationAssignment_ToolSetId\":{\"properties\":{\"toolSetId\":{\"description\":\"Canonical tool set ID.\",\"type\":\"string\"},\"type\":{\"const\":\"toolSetId\"}},\"required\":[\"type\",\"toolSetId\"],\"type\":\"object\"},\"VariationSkillAssignment\":{\"properties\":{\"execution\":{\"$ref\":\"VariationSkillAssignmentExecution\",\"description\":\"How the skill runs on this variation. Unset on input means inline. Reads\\n always return the mode in effect.\"},\"skillId\":{\"description\":\"Accepts the canonical agentskill_… ID or external_id:<value> on input.\\n Reads always return the canonical ID.\",\"type\":\"string\"}},\"required\":[\"skillId\",\"execution\"],\"type\":\"object\"},\"VariationSkillAssignmentExecution\":{\"enum\":[\"SKILL_EXECUTION_INLINE\",\"SKILL_EXECUTION_SUB_AGENT\"],\"enumShort\":{\"inline\":\"SKILL_EXECUTION_INLINE\",\"sub-agent\":\"SKILL_EXECUTION_SUB_AGENT\"},\"type\":\"string\"}},\"properties\":{\"metadata\":{\"$ref\":\"UpdateResourceMetadata\"},\"spec\":{\"$ref\":\"AgentVariationSpec\"},\"updateMask\":{\"type\":\"string\"}},\"type\":\"object\"}"

// AgentVariationsUpdateConversion is the typed request produced from one urfave command.
type AgentVariationsUpdateConversion struct {
	Params sdk.AgentVariationUpdateParams
	Body   any
}

// ConvertAgentVariationsUpdate reads urfave values according to Redwood's operation IR.
func ConvertAgentVariationsUpdate(cmd *cli.Command, out *AgentVariationsUpdateConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	_schema := parseBodySchema(bodySchemaAgentVariationsUpdate)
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
	if cmd.IsSet("discovery") {
		if err := _body.applyDoc("discovery", []string{"spec", "progressiveDiscovery"}, cmd.String("discovery"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("constraints") {
		if err := _body.applyDoc("constraints", []string{"spec", "constraints"}, cmd.String("constraints"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model") {
		if err := _body.applyDoc("model", []string{"spec", "modelConfig"}, cmd.String("model"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("compaction") {
		if err := _body.applyDoc("compaction", []string{"spec", "compactionConfig"}, cmd.String("compaction"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("compaction-summarization") {
		if err := _body.applyDoc("compaction-summarization", []string{"spec", "compactionConfig", "summarization"}, cmd.String("compaction-summarization"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("compaction-tool-result-clearing") {
		if err := _body.applyDoc("compaction-tool-result-clearing", []string{"spec", "compactionConfig", "toolResultClearing"}, cmd.String("compaction-tool-result-clearing"), _schema, _strict); err != nil {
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
	if cmd.IsSet("system-prompt-template") {
		_v, err := stringArg("system-prompt-template", cmd.String("system-prompt-template"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("system-prompt-template", []string{"spec", "systemPromptTemplate"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("discovery-max-tools") {
		if err := _body.set("discovery-max-tools", []string{"spec", "progressiveDiscovery", "maxTools"}, cmd.Int32("discovery-max-tools")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("discovery-hint") {
		if err := _body.applyScalarItems("discovery-hint", []string{"spec", "progressiveDiscovery", "hints"}, cmd.StringSlice("discovery-hint"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("constraints-max-tool-calls") {
		if err := _body.set("constraints-max-tool-calls", []string{"spec", "constraints", "maxToolCalls"}, cmd.Int32("constraints-max-tool-calls")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("constraints-max-sub-objectives") {
		if err := _body.set("constraints-max-sub-objectives", []string{"spec", "constraints", "maxSubObjectives"}, cmd.Int32("constraints-max-sub-objectives")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("constraints-inactivity-timeout") {
		_v, err := stringArg("constraints-inactivity-timeout", cmd.String("constraints-inactivity-timeout"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("constraints-inactivity-timeout", []string{"spec", "constraints", "inactivityTimeout"}, _v); err != nil {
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
	if cmd.IsSet("model-id") {
		_v, err := stringArg("model-id", cmd.String("model-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("model-id", []string{"spec", "modelConfig", "modelId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-temperature") {
		if err := _body.set("model-temperature", []string{"spec", "modelConfig", "temperature"}, cmd.Float32("model-temperature")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-top-p") {
		if err := _body.set("model-top-p", []string{"spec", "modelConfig", "topP"}, cmd.Float32("model-top-p")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-top-k") {
		if err := _body.set("model-top-k", []string{"spec", "modelConfig", "topK"}, cmd.Int32("model-top-k")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-stop-sequence") {
		if err := _body.applyScalarItems("model-stop-sequence", []string{"spec", "modelConfig", "stopSequences"}, cmd.StringSlice("model-stop-sequence"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-max-output-tokens") {
		if err := _body.set("model-max-output-tokens", []string{"spec", "modelConfig", "maxOutputTokens"}, cmd.Int32("model-max-output-tokens")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-reasoning-effort") {
		_v, err := enumSpec{Values: []string{"REASONING_EFFORT_NONE", "REASONING_EFFORT_LOW", "REASONING_EFFORT_MEDIUM", "REASONING_EFFORT_HIGH"}, Short: []string{"none", "low", "medium", "high"}}.parse("model-reasoning-effort", cmd.String("model-reasoning-effort"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("model-reasoning-effort", []string{"spec", "modelConfig", "reasoningEffort"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-caching-enabled") {
		if err := _body.set("model-caching-enabled", []string{"spec", "modelConfig", "cachingEnabled"}, cmd.Bool("model-caching-enabled")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-streaming-enabled") {
		if err := _body.set("model-streaming-enabled", []string{"spec", "modelConfig", "streamingEnabled"}, cmd.Bool("model-streaming-enabled")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("compaction-trigger-threshold") {
		if err := _body.set("compaction-trigger-threshold", []string{"spec", "compactionConfig", "triggerThreshold"}, cmd.Float32("compaction-trigger-threshold")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("compaction-summarization-instructions") {
		_v, err := stringArg("compaction-summarization-instructions", cmd.String("compaction-summarization-instructions"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("compaction-summarization-instructions", []string{"spec", "compactionConfig", "summarization", "instructions"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("compaction-tool-result-clearing-preserve-recent-results") {
		if err := _body.set("compaction-tool-result-clearing-preserve-recent-results", []string{"spec", "compactionConfig", "toolResultClearing", "preserveRecentResults"}, cmd.Int32("compaction-tool-result-clearing-preserve-recent-results")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("first-user-message-template") {
		_v, err := stringArg("first-user-message-template", cmd.String("first-user-message-template"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("first-user-message-template", []string{"spec", "firstUserMessageTemplate"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("assignment") {
		if err := _body.applyDocItems("assignment", []string{"spec", "assignments"}, cmd.StringSlice("assignment")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("sub-agent-events") {
		_v, err := enumSpec{Values: []string{"SUB_AGENT_EVENTS_NONE", "SUB_AGENT_EVENTS_INTERACTIVE", "SUB_AGENT_EVENTS_ALL"}, Short: []string{"none", "interactive", "all"}}.parse("sub-agent-events", cmd.String("sub-agent-events"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("sub-agent-events", []string{"spec", "subAgentEvents"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("skill-assignment") {
		if err := _body.applyShorthandItems("skill-assignment", []string{"spec", "skillAssignments"}, cmd.StringSlice("skill-assignment"), shorthandSpec{Fields: []shorthandField{{Wire: "skillId", Key: "skill-id", Kind: scalarString, Enum: nil, Required: true}, {Wire: "execution", Key: "execution", Kind: scalarString, Enum: &enumSpec{Values: []string{"SKILL_EXECUTION_INLINE", "SKILL_EXECUTION_SUB_AGENT"}, Short: []string{"inline", "sub-agent"}}, Required: true}}}); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("update-mask") {
		_v, err := stringArg("update-mask", cmd.String("update-mask"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("update-mask", []string{"updateMask"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	// A partial update names the paths it changes; a mask supplied
	// by flag or document wins.
	if _, _given := _body.lookup([]string{"updateMask"}); !_given {
		if _mask := _body.updateMask("updateMask"); _mask != "" {
			_ = _body.set("update-mask", []string{"updateMask"}, _mask)
		}
	}
	if err := _body.finish(_schema, map[string]string{"metadata": "--metadata", "metadata.name": "--name", "metadata.externalId": "--external-id", "metadata.labels": "--label", "spec": "--spec", "spec.systemPromptTemplate": "--system-prompt-template", "spec.progressiveDiscovery": "--discovery", "spec.progressiveDiscovery.maxTools": "--discovery-max-tools", "spec.progressiveDiscovery.hints": "--discovery-hint", "spec.constraints": "--constraints", "spec.constraints.maxToolCalls": "--constraints-max-tool-calls", "spec.constraints.maxSubObjectives": "--constraints-max-sub-objectives", "spec.constraints.inactivityTimeout": "--constraints-inactivity-timeout", "spec.description": "--description", "spec.modelConfig": "--model", "spec.modelConfig.modelId": "--model-id", "spec.modelConfig.temperature": "--model-temperature", "spec.modelConfig.topP": "--model-top-p", "spec.modelConfig.topK": "--model-top-k", "spec.modelConfig.stopSequences": "--model-stop-sequence", "spec.modelConfig.maxOutputTokens": "--model-max-output-tokens", "spec.modelConfig.reasoningEffort": "--model-reasoning-effort", "spec.modelConfig.cachingEnabled": "--model-caching-enabled", "spec.modelConfig.streamingEnabled": "--model-streaming-enabled", "spec.compactionConfig": "--compaction", "spec.compactionConfig.triggerThreshold": "--compaction-trigger-threshold", "spec.compactionConfig.summarization": "--compaction-summarization", "spec.compactionConfig.summarization.instructions": "--compaction-summarization-instructions", "spec.compactionConfig.toolResultClearing": "--compaction-tool-result-clearing", "spec.compactionConfig.toolResultClearing.preserveRecentResults": "--compaction-tool-result-clearing-preserve-recent-results", "spec.firstUserMessageTemplate": "--first-user-message-template", "spec.assignments": "--assignment", "spec.subAgentEvents": "--sub-agent-events", "spec.skillAssignments": "--skill-assignment", "updateMask": "--update-mask"}, _strict); err != nil {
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
