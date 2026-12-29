package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaAgentJudgesUpdate = "{\"$defs\":{\"AgentJudgeRubric\":{\"properties\":{\"criterion\":{\"type\":\"string\"},\"flagBelow\":{\"type\":\"integer\"},\"levels\":{\"items\":{\"$ref\":\"AgentJudgeRubric_Level\"},\"type\":\"array\"},\"notApplicable\":{\"type\":\"string\"}},\"required\":[\"criterion\",\"levels\",\"flagBelow\"],\"type\":\"object\"},\"AgentJudgeRubric_Level\":{\"properties\":{\"description\":{\"type\":\"string\"},\"name\":{\"type\":\"string\"}},\"required\":[\"name\",\"description\"],\"type\":\"object\"},\"AgentJudgeSpec\":{\"properties\":{\"modelConfigs\":{\"items\":{\"$ref\":\"AgentVariationSpec_ModelConfig\"},\"type\":\"array\"},\"rubric\":{\"$ref\":\"AgentJudgeRubric\"},\"trigger\":{\"$ref\":\"AgentJudgeTrigger\"}},\"required\":[\"trigger\",\"rubric\",\"modelConfigs\"],\"type\":\"object\"},\"AgentJudgeTrigger\":{\"properties\":{\"maxJudgementsPerObjective\":{\"description\":\"Automatic runs only. Defaults to one per judge and source objective.\",\"type\":\"integer\"},\"samplingPercentage\":{\"type\":\"number\"},\"type\":{\"$ref\":\"AgentJudgeTriggerType\"}},\"required\":[\"type\"],\"type\":\"object\"},\"AgentJudgeTriggerType\":{\"enum\":[\"TYPE_MANUAL\",\"TYPE_IDLE\"],\"enumShort\":{\"idle\":\"TYPE_IDLE\",\"manual\":\"TYPE_MANUAL\"},\"type\":\"string\"},\"AgentVariationSpecModelConfigReasoningEffort\":{\"enum\":[\"REASONING_EFFORT_NONE\",\"REASONING_EFFORT_LOW\",\"REASONING_EFFORT_MEDIUM\",\"REASONING_EFFORT_HIGH\"],\"enumShort\":{\"high\":\"REASONING_EFFORT_HIGH\",\"low\":\"REASONING_EFFORT_LOW\",\"medium\":\"REASONING_EFFORT_MEDIUM\",\"none\":\"REASONING_EFFORT_NONE\"},\"type\":\"string\"},\"AgentVariationSpec_ModelConfig\":{\"properties\":{\"cachingEnabled\":{\"description\":\"Prompt/token caching. Requires the model's \\\"caching\\\" capability.\\n Presence-tracked tri-state: unset means the default — caching is ON\\n whenever the model has the capability; false opts this variation\\n out; true is an explicit opt-in (equivalent to unset).\",\"type\":\"boolean\"},\"maxOutputTokens\":{\"description\":\"Cap on output tokens per LLM call. Must not exceed the model's\\n spec.max_output_tokens. Requires the model's \\\"maxOutputTokens\\\"\\n capability.\",\"type\":\"integer\"},\"modelId\":{\"description\":\"The model identifier for the agent variation to use. Should be either the reference key (ai-provider.model-name) or the canonical model ID (e.g.: \\\"model_ABC123\\\")\",\"type\":\"string\"},\"reasoningEffort\":{\"$ref\":\"AgentVariationSpecModelConfigReasoningEffort\",\"description\":\"Reasoning effort. Requires the model's \\\"reasoning\\\" capability.\"},\"stopSequences\":{\"description\":\"Sequences that stop generation when produced. Empty means none.\\n No count cap here — providers impose their own limits (surfaced as\\n the \\\"stopSequences\\\" capability's `limit` on the model spec), and it\\n is the caller's responsibility to stay within the selected model's\\n limit. Requires the model's \\\"stopSequences\\\" capability.\",\"items\":{\"type\":\"string\"},\"type\":\"array\"},\"streamingEnabled\":{\"description\":\"Token streaming. Requires the model's \\\"streaming\\\" capability.\\n Presence-tracked tri-state: unset means the default — completions\\n stream whenever the model has the capability, so live streams that\\n set includeDeltas receive text as it is generated; false opts this\\n variation out (for example, for a provider credential that is not\\n allowed to stream); true is an explicit opt-in (equivalent to unset).\",\"type\":\"boolean\"},\"temperature\":{\"description\":\"Sampling temperature for model inference (0.0 to 1.0)\\n Lower values produce more deterministic outputs, higher values increase randomness.\\n Presence-tracked so a deliberate 0.0 (fully deterministic) is\\n distinguishable from unset.\",\"type\":\"number\"},\"topK\":{\"description\":\"Only sample from the top_k most likely tokens.\\n Requires the model's \\\"topK\\\" capability.\",\"type\":\"integer\"},\"topP\":{\"description\":\"Nucleus sampling: only tokens comprising the top_p probability mass\\n are considered. Requires the model's \\\"topP\\\" capability.\",\"type\":\"number\"}},\"required\":[\"modelId\"],\"type\":\"object\"},\"UpdateResourceMetadata\":{\"properties\":{\"externalId\":{\"description\":\"External ID for the resource (e.g., a workflow ID from an external system)\",\"type\":\"string\"},\"labels\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Key-value pairs for categorization and filtering. Values are 0-63\\n alphanumeric characters with \\\"-\\\", \\\"_\\\", or \\\".\\\" allowed between; keys\\n follow the same shape and additionally accept an optional DNS-subdomain\\n prefix (e.g. \\\"cadenya.com/\\\") of at most 253 characters.\\n Examples: {\\\"environment\\\": \\\"production\\\", \\\"team\\\": \\\"platform\\\", \\\"version\\\": \\\"v2\\\"}\",\"type\":\"object\"},\"name\":{\"description\":\"Human-readable name for the resource (e.g., \\\"Customer Support Agent\\\", \\\"Email Tool\\\")\",\"type\":\"string\"}},\"required\":[\"name\"],\"type\":\"object\"}},\"properties\":{\"metadata\":{\"$ref\":\"UpdateResourceMetadata\"},\"spec\":{\"$ref\":\"AgentJudgeSpec\"},\"updateMask\":{\"type\":\"string\"}},\"required\":[\"updateMask\"],\"type\":\"object\"}"

// AgentJudgesUpdateConversion is the typed request produced from one urfave command.
type AgentJudgesUpdateConversion struct {
	Params sdk.AgentJudgeUpdateParams
	Body   any
}

// ConvertAgentJudgesUpdate reads urfave values according to Redwood's operation IR.
func ConvertAgentJudgesUpdate(cmd *cli.Command, out *AgentJudgesUpdateConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	if cmd.IsSet("agent-id") {
		values["agentId"] = cmd.String("agent-id")
	}
	_schema := parseBodySchema(bodySchemaAgentJudgesUpdate)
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
	if cmd.IsSet("trigger") {
		if err := _body.applyDoc("trigger", []string{"spec", "trigger"}, cmd.String("trigger"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("rubric") {
		if err := _body.applyDoc("rubric", []string{"spec", "rubric"}, cmd.String("rubric"), _schema, _strict); err != nil {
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
	if cmd.IsSet("trigger-type") {
		_v, err := enumSpec{Values: []string{"TYPE_MANUAL", "TYPE_IDLE"}, Short: []string{"manual", "idle"}}.parse("trigger-type", cmd.String("trigger-type"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("trigger-type", []string{"spec", "trigger", "type"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("trigger-sampling-percentage") {
		if err := _body.set("trigger-sampling-percentage", []string{"spec", "trigger", "samplingPercentage"}, cmd.Float64("trigger-sampling-percentage")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("trigger-max-judgements-per-objective") {
		if err := _body.set("trigger-max-judgements-per-objective", []string{"spec", "trigger", "maxJudgementsPerObjective"}, cmd.Int32("trigger-max-judgements-per-objective")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("rubric-criterion") {
		_v, err := stringArg("rubric-criterion", cmd.String("rubric-criterion"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("rubric-criterion", []string{"spec", "rubric", "criterion"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("rubric-not-applicable") {
		_v, err := stringArg("rubric-not-applicable", cmd.String("rubric-not-applicable"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("rubric-not-applicable", []string{"spec", "rubric", "notApplicable"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("rubric-level") {
		if err := _body.applyShorthandItems("rubric-level", []string{"spec", "rubric", "levels"}, cmd.StringSlice("rubric-level"), shorthandSpec{Fields: []shorthandField{{Wire: "name", Key: "name", Kind: scalarString, Enum: nil, Required: true}, {Wire: "description", Key: "description", Kind: scalarString, Enum: nil, Required: true}}}); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("rubric-flag-below") {
		if err := _body.set("rubric-flag-below", []string{"spec", "rubric", "flagBelow"}, cmd.Int32("rubric-flag-below")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-config") {
		if err := _body.applyDocItems("model-config", []string{"spec", "modelConfigs"}, cmd.StringSlice("model-config")); err != nil {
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
	if err := _body.finish(_schema, map[string]string{"metadata": "--metadata", "metadata.name": "--name", "metadata.externalId": "--external-id", "metadata.labels": "--label", "spec": "--spec", "spec.trigger": "--trigger", "spec.trigger.type": "--trigger-type", "spec.trigger.samplingPercentage": "--trigger-sampling-percentage", "spec.trigger.maxJudgementsPerObjective": "--trigger-max-judgements-per-objective", "spec.rubric": "--rubric", "spec.rubric.criterion": "--rubric-criterion", "spec.rubric.notApplicable": "--rubric-not-applicable", "spec.rubric.levels": "--rubric-level", "spec.rubric.flagBelow": "--rubric-flag-below", "spec.modelConfigs": "--model-config", "updateMask": "--update-mask"}, _strict); err != nil {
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
