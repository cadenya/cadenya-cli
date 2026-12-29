package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaAgentsUpdate = "{\"$defs\":{\"AgentSpec\":{\"properties\":{\"alwaysIncludeSubjectMemories\":{\"description\":\"Always load the asserted subject's memories. Requires\\n enable_episodic_memory. When an objective asserts a subject:\\n\\n * Every memory layer this agent has for that subject loads into the\\n   cascade whatever its episodic key, followed by the agent's layers for\\n   the tenant that have no subject. Without this setting an objective\\n   reads only the layers with its own key or with no key. They rank below\\n   the objective's own memory_cascade references.\\n * The episodic_memory key becomes optional. Without one, the agent stores\\n   memories in its layer for (agent, tenant, subject),\\n   so it remembers the person across objectives with no key from the\\n   caller. With one, the keyed layer receives writes and the subject's\\n   other layers, including that keyless one, still load beneath it.\",\"type\":\"boolean\"},\"description\":{\"description\":\"Description of the agent's purpose\",\"type\":\"string\"},\"enableEpisodicMemory\":{\"description\":\"Enable episodic memory for objectives created for this agent.\\n When true, objective creation requires an episodic_memory key (unless\\n always_include_subject_memories covers it) and the system finds or creates\\n a memory layer for that (agent, tenant, subject, key), letting the agent\\n store and retrieve memories across objectives that share them.\\n Memory is agent-level so all variations of the agent share the same layers.\",\"type\":\"boolean\"},\"episodicMemoryTtl\":{\"description\":\"How long episodic memories should be retained.\\n Each new objective slides the layer's expiry forward by this duration, and\\n stored entries expire this long after they are written.\\n If not set, episodic memories are retained indefinitely.\\n A duration string in seconds, such as \\\"604800s\\\".\",\"type\":\"string\"},\"objectiveIdleTimeout\":{\"description\":\"Continuous time in WAITING before an objective becomes IDLE.\\n Defaults to three hours. Each objective keeps its creation-time setting.\",\"type\":\"string\"},\"outputDefinition\":{\"additionalProperties\":{},\"description\":\"Optional output definition for objectives created for this agent.\\n When provided, Cadenya will append a tool to that will be called by the LLM in use by the variant to extract information in the format provided here.\\n Use this option when you want structured data to be created by your objectives.\",\"type\":\"object\"},\"systemPromptDataSchema\":{\"additionalProperties\":{},\"description\":\"SystemPromptDataSchema enforces the shape of system_prompt_data when objectives are created. This is valuable when using liquid formatting in agent\\n variation system prompt templates. The schema is also used when the agent is attached as a sub-agent, as it becomes the tool's input parameter schema.\\n If omitted, the sub-agent schema will be loaded with a simple \\\"prompt\\\" free text string as its schema.\",\"type\":\"object\"},\"telemetry\":{\"$ref\":\"AgentTelemetryConfig\",\"description\":\"What this agent's objectives send to the workspace's telemetry\\n destinations. An objective keeps the setting its agent had when the\\n objective was created.\"},\"variationSelectionMode\":{\"$ref\":\"AgentSpecVariationSelectionMode\",\"description\":\"Controls how variations are automatically selected when creating objectives\\n Defaults to WEIGHTED when unspecified\"},\"webhookEventsUrl\":{\"description\":\"The URL that Cadenya will send events for any objective assigned to the agent.\",\"type\":\"string\"}},\"type\":\"object\"},\"AgentSpecVariationSelectionMode\":{\"enum\":[\"VARIATION_SELECTION_MODE_RANDOM\",\"VARIATION_SELECTION_MODE_WEIGHTED\"],\"enumShort\":{\"random\":\"VARIATION_SELECTION_MODE_RANDOM\",\"weighted\":\"VARIATION_SELECTION_MODE_WEIGHTED\"},\"type\":\"string\"},\"AgentTelemetryConfig\":{\"properties\":{\"contentCapture\":{\"$ref\":\"AgentTelemetryConfigContentCapture\",\"description\":\"How much content spans carry. Defaults to CONTENT_CAPTURE_METADATA.\"}},\"type\":\"object\"},\"AgentTelemetryConfigContentCapture\":{\"enum\":[\"CONTENT_CAPTURE_NONE\",\"CONTENT_CAPTURE_METADATA\",\"CONTENT_CAPTURE_FULL\"],\"enumShort\":{\"full\":\"CONTENT_CAPTURE_FULL\",\"metadata\":\"CONTENT_CAPTURE_METADATA\",\"none\":\"CONTENT_CAPTURE_NONE\"},\"type\":\"string\"},\"UpdateResourceMetadata\":{\"properties\":{\"externalId\":{\"description\":\"External ID for the resource (e.g., a workflow ID from an external system)\",\"type\":\"string\"},\"labels\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Key-value pairs for categorization and filtering. Values are 0-63\\n alphanumeric characters with \\\"-\\\", \\\"_\\\", or \\\".\\\" allowed between; keys\\n follow the same shape and additionally accept an optional DNS-subdomain\\n prefix (e.g. \\\"cadenya.com/\\\") of at most 253 characters.\\n Examples: {\\\"environment\\\": \\\"production\\\", \\\"team\\\": \\\"platform\\\", \\\"version\\\": \\\"v2\\\"}\",\"type\":\"object\"},\"name\":{\"description\":\"Human-readable name for the resource (e.g., \\\"Customer Support Agent\\\", \\\"Email Tool\\\")\",\"type\":\"string\"}},\"required\":[\"name\"],\"type\":\"object\"}},\"properties\":{\"metadata\":{\"$ref\":\"UpdateResourceMetadata\"},\"spec\":{\"$ref\":\"AgentSpec\"},\"updateMask\":{\"type\":\"string\"}},\"type\":\"object\"}"

// AgentsUpdateConversion is the typed request produced from one urfave command.
type AgentsUpdateConversion struct {
	Params sdk.AgentUpdateParams
	Body   any
}

// ConvertAgentsUpdate reads urfave values according to Redwood's operation IR.
func ConvertAgentsUpdate(cmd *cli.Command, out *AgentsUpdateConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	_schema := parseBodySchema(bodySchemaAgentsUpdate)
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
	if err := _body.finish(_schema, map[string]string{"metadata": "--metadata", "metadata.name": "--name", "metadata.externalId": "--external-id", "metadata.labels": "--label", "spec": "--spec", "spec.description": "--description", "spec.webhookEventsUrl": "--webhook-events-url", "spec.variationSelectionMode": "--variation-selection-mode", "spec.systemPromptDataSchema": "--system-prompt-data-schema", "spec.outputDefinition": "--output-definition", "spec.enableEpisodicMemory": "--enable-episodic-memory", "spec.episodicMemoryTtl": "--episodic-memory-ttl", "spec.alwaysIncludeSubjectMemories": "--always-include-subject-memories", "spec.telemetry": "--telemetry", "spec.telemetry.contentCapture": "--telemetry-content-capture", "spec.objectiveIdleTimeout": "--objective-idle-timeout", "updateMask": "--update-mask"}, _strict); err != nil {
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
