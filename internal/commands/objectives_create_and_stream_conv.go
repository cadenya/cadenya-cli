package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaObjectivesCreateAndStream = "{\"$defs\":{\"ClientToolDefinition\":{\"properties\":{\"description\":{\"description\":\"What the tool does, shown to the model.\",\"type\":\"string\"},\"name\":{\"description\":\"The function name the model calls, also the name callers match calls\\n on. Letters, digits, \\\"_\\\" and \\\"-\\\", at most 64 characters, neither starting\\n nor ending with \\\"_\\\". A client tool takes precedence over a tool from the\\n agent variation with the same function name; names reserved by\\n Cadenya-provided tools are rejected.\",\"type\":\"string\"},\"parameters\":{\"additionalProperties\":{},\"description\":\"JSON Schema for the tool's arguments. Omitted means the tool takes no\\n arguments.\",\"type\":\"object\"},\"requiresApproval\":{\"description\":\"When true, each call waits for ApproveToolCall before it is handed to\\n the caller to execute.\",\"type\":\"boolean\"}},\"required\":[\"name\"],\"type\":\"object\"},\"ClientTools\":{\"properties\":{\"definitions\":{\"description\":\"The tool definitions. Names must be unique within the list.\",\"items\":{\"$ref\":\"ClientToolDefinition\"},\"type\":\"array\"}},\"required\":[\"definitions\"],\"type\":\"object\"},\"CreateAndStreamObjectiveRequestSubAgentInheritance2\":{\"enum\":[\"SUB_AGENT_INHERITANCE_NONE\",\"SUB_AGENT_INHERITANCE_DIRECT\",\"SUB_AGENT_INHERITANCE_ALL\"],\"enumShort\":{\"all\":\"SUB_AGENT_INHERITANCE_ALL\",\"direct\":\"SUB_AGENT_INHERITANCE_DIRECT\",\"none\":\"SUB_AGENT_INHERITANCE_NONE\"},\"type\":\"string\"},\"CreateAndStreamObjectiveRequest_Metadata\":{\"properties\":{\"externalId\":{\"description\":\"External ID for the objective (e.g., a workflow ID from an external\\n system), and this request's idempotency key. Required here, though\\n Create objective leaves it optional. Reusing a value that already\\n exists in the workspace attaches to that objective and streams it\\n rather than creating another; Create objective instead rejects a\\n duplicate with AlreadyExists.\",\"type\":\"string\"},\"labels\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Key-value pairs for categorization and filtering. Values are 0-63\\n alphanumeric characters with \\\"-\\\", \\\"_\\\", or \\\".\\\" allowed between; keys\\n follow the same shape and additionally accept an optional DNS-subdomain\\n prefix (e.g. \\\"cadenya.com/\\\") of at most 253 characters.\\n Examples: {\\\"priority\\\": \\\"high\\\", \\\"source\\\": \\\"api\\\", \\\"workflow\\\": \\\"onboarding\\\"}\",\"type\":\"object\"}},\"required\":[\"externalId\"],\"type\":\"object\"},\"CreateObjectiveRequestSecretSubAgentInheritance\":{\"enum\":[\"SUB_AGENT_INHERITANCE_NONE\",\"SUB_AGENT_INHERITANCE_DIRECT\",\"SUB_AGENT_INHERITANCE_ALL\"],\"enumShort\":{\"all\":\"SUB_AGENT_INHERITANCE_ALL\",\"direct\":\"SUB_AGENT_INHERITANCE_DIRECT\",\"none\":\"SUB_AGENT_INHERITANCE_NONE\"},\"type\":\"string\"},\"CreateObjectiveRequest_Secret\":{\"properties\":{\"name\":{\"type\":\"string\"},\"remote\":{\"$ref\":\"RemoteSecretSource\",\"description\":\"Fetch the value from a URL instead of storing it. Cadenya calls the URL\\n when a tool call first reads the secret, not when the objective is\\n created. Set exactly one of value or remote. Sub-agents that inherit the\\n secret call the same URL.\"},\"subAgentInheritance\":{\"$ref\":\"CreateObjectiveRequestSecretSubAgentInheritance\",\"description\":\"Whether the sub-agents this objective starts receive a copy of this\\n secret. Unset means none do. A sub-agent's copy resolves in its tool\\n calls the same way the secret does here.\"},\"value\":{\"description\":\"The secret's value. Set exactly one of value or remote.\",\"type\":\"string\"}},\"type\":\"object\"},\"MemoryReference\":{\"properties\":{\"memoryEntryId\":{\"description\":\"When set, inserts only this entry from memory_layer_id into the cascade —\\n behaves as a single-entry layer (only this key resolves at this\\n position). The entry must belong to memory_layer_id; mismatches are\\n rejected with InvalidArgument.\",\"type\":\"string\"},\"memoryLayerId\":{\"type\":\"string\"}},\"required\":[\"memoryLayerId\"],\"type\":\"object\"},\"ObjectiveEpisodicConfig\":{\"properties\":{\"key\":{\"description\":\"The caller-supplied episodic key. Objectives created with the same key\\n (for the same agent, tenant and subject) share one episodic memory layer.\\n Empty on a response when the agent's always_include_subject_memories let\\n the objective rely on its subject instead of a key.\",\"type\":\"string\"}},\"required\":[\"key\"],\"type\":\"object\"},\"RemoteSecretSource\":{\"properties\":{\"url\":{\"description\":\"The HTTPS endpoint Cadenya sends the request to. Its host must be one of\\n the account's trusted endpoints. The URL may not contain credentials, a\\n fragment or template syntax. It is returned on reads and kept in\\n revisions: put nothing secret in it.\",\"type\":\"string\"}},\"required\":[\"url\"],\"type\":\"object\"},\"SubjectAssertion\":{\"properties\":{\"id\":{\"description\":\"The subject identifier in the customer's namespace (e.g. their user id).\\n Stored as the subject record's external_id; unique within the tenant.\",\"type\":\"string\"},\"name\":{\"description\":\"Optional human-readable name for the subject. Updates the subject\\n record's name on every assertion that provides it.\",\"type\":\"string\"}},\"required\":[\"id\"],\"type\":\"object\"},\"TenantAssertion\":{\"properties\":{\"id\":{\"description\":\"The tenant identifier in the customer's namespace (e.g. \\\"acme-corp\\\").\\n Stored as the tenant record's external_id; stable across requests.\",\"type\":\"string\"},\"name\":{\"description\":\"Optional human-readable name for the tenant. Updates the tenant record's\\n name on every assertion that provides it.\",\"type\":\"string\"}},\"required\":[\"id\"],\"type\":\"object\"},\"TracingContext\":{\"properties\":{\"baggage\":{\"description\":\"The W3C baggage header value. Stored with the objective.\",\"type\":\"string\"},\"traceparent\":{\"description\":\"The W3C traceparent header value: version, trace ID, span ID and flags.\",\"type\":\"string\"},\"tracestate\":{\"description\":\"The W3C tracestate header value. Passed along unchanged on the link.\",\"type\":\"string\"}},\"type\":\"object\"}},\"properties\":{\"agentId\":{\"type\":\"string\"},\"clientTools\":{\"$ref\":\"ClientTools\"},\"episodicMemory\":{\"$ref\":\"ObjectiveEpisodicConfig\"},\"firstUserMessage\":{\"type\":\"string\"},\"firstUserMessageData\":{\"additionalProperties\":{},\"type\":\"object\"},\"includeDeltas\":{\"type\":\"boolean\"},\"memoryCascade\":{\"items\":{\"$ref\":\"MemoryReference\"},\"type\":\"array\"},\"metadata\":{\"$ref\":\"CreateAndStreamObjectiveRequest_Metadata\"},\"pinnedParameters\":{\"additionalProperties\":{\"type\":\"string\"},\"type\":\"object\"},\"secrets\":{\"items\":{\"$ref\":\"CreateObjectiveRequest_Secret\"},\"type\":\"array\"},\"subAgentInheritance\":{\"$ref\":\"CreateAndStreamObjectiveRequestSubAgentInheritance2\"},\"subject\":{\"$ref\":\"SubjectAssertion\"},\"systemPrompt\":{\"type\":\"string\"},\"systemPromptData\":{\"additionalProperties\":{},\"type\":\"object\"},\"tenant\":{\"$ref\":\"TenantAssertion\"},\"tracingContext\":{\"$ref\":\"TracingContext\"},\"variationId\":{\"type\":\"string\"}},\"required\":[\"agentId\",\"metadata\"],\"type\":\"object\"}"

// ObjectivesCreateAndStreamConversion is the typed request produced from one urfave command.
type ObjectivesCreateAndStreamConversion struct {
	Params sdk.ObjectiveCreateAndStreamParams
	Body   any
}

// ConvertObjectivesCreateAndStream reads urfave values according to Redwood's operation IR.
func ConvertObjectivesCreateAndStream(cmd *cli.Command, out *ObjectivesCreateAndStreamConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	_schema := parseBodySchema(bodySchemaObjectivesCreateAndStream)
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
	if cmd.IsSet("episodic-memory") {
		if err := _body.applyDoc("episodic-memory", []string{"episodicMemory"}, cmd.String("episodic-memory"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tenant") {
		if err := _body.applyDoc("tenant", []string{"tenant"}, cmd.String("tenant"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("subject") {
		if err := _body.applyDoc("subject", []string{"subject"}, cmd.String("subject"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("client-tools") {
		if err := _body.applyDoc("client-tools", []string{"clientTools"}, cmd.String("client-tools"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tracing-context") {
		if err := _body.applyDoc("tracing-context", []string{"tracingContext"}, cmd.String("tracing-context"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-id") {
		_v, err := stringArg("agent-id", cmd.String("agent-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-id", []string{"agentId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("variation-id") {
		_v, err := stringArg("variation-id", cmd.String("variation-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("variation-id", []string{"variationId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("label") {
		if err := _body.applyEntries("label", []string{"metadata", "labels"}, cmd.StringSlice("label"), scalarString, nil); err != nil {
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
	if cmd.IsSet("system-prompt-data") {
		if err := _body.applyEntryDocs("system-prompt-data", []string{"systemPromptData"}, cmd.StringSlice("system-prompt-data")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("first-user-message") {
		_v, err := stringArg("first-user-message", cmd.String("first-user-message"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("first-user-message", []string{"firstUserMessage"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("secret") {
		if err := _body.applyShorthandItems("secret", []string{"secrets"}, cmd.StringSlice("secret"), shorthandSpec{Fields: []shorthandField{{Wire: "name", Key: "name", Kind: scalarString, Enum: nil, Required: false}, {Wire: "value", Key: "value", Kind: scalarString, Enum: nil, Required: false}, {Wire: "subAgentInheritance", Key: "sub-agent-inheritance", Kind: scalarString, Enum: &enumSpec{Values: []string{"SUB_AGENT_INHERITANCE_NONE", "SUB_AGENT_INHERITANCE_DIRECT", "SUB_AGENT_INHERITANCE_ALL"}, Short: []string{"none", "direct", "all"}}, Required: false}}}); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("memory-cascade") {
		if err := _body.applyShorthandItems("memory-cascade", []string{"memoryCascade"}, cmd.StringSlice("memory-cascade"), shorthandSpec{Fields: []shorthandField{{Wire: "memoryLayerId", Key: "memory-layer-id", Kind: scalarString, Enum: nil, Required: true}, {Wire: "memoryEntryId", Key: "memory-entry-id", Kind: scalarString, Enum: nil, Required: false}}}); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("first-user-message-data") {
		if err := _body.applyEntryDocs("first-user-message-data", []string{"firstUserMessageData"}, cmd.StringSlice("first-user-message-data")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("episodic-memory-key") {
		_v, err := stringArg("episodic-memory-key", cmd.String("episodic-memory-key"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("episodic-memory-key", []string{"episodicMemory", "key"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tenant-id") {
		_v, err := stringArg("tenant-id", cmd.String("tenant-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tenant-id", []string{"tenant", "id"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tenant-name") {
		_v, err := stringArg("tenant-name", cmd.String("tenant-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tenant-name", []string{"tenant", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("subject-id") {
		_v, err := stringArg("subject-id", cmd.String("subject-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("subject-id", []string{"subject", "id"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("subject-name") {
		_v, err := stringArg("subject-name", cmd.String("subject-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("subject-name", []string{"subject", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("pinned-parameter") {
		if err := _body.applyEntries("pinned-parameter", []string{"pinnedParameters"}, cmd.StringSlice("pinned-parameter"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("client-tools-definition") {
		if err := _body.applyDocItems("client-tools-definition", []string{"clientTools", "definitions"}, cmd.StringSlice("client-tools-definition")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("system-prompt") {
		_v, err := stringArg("system-prompt", cmd.String("system-prompt"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("system-prompt", []string{"systemPrompt"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("sub-agent-inheritance") {
		_v, err := enumSpec{Values: []string{"SUB_AGENT_INHERITANCE_NONE", "SUB_AGENT_INHERITANCE_DIRECT", "SUB_AGENT_INHERITANCE_ALL"}, Short: []string{"none", "direct", "all"}}.parse("sub-agent-inheritance", cmd.String("sub-agent-inheritance"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("sub-agent-inheritance", []string{"subAgentInheritance"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tracing-context-traceparent") {
		_v, err := stringArg("tracing-context-traceparent", cmd.String("tracing-context-traceparent"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tracing-context-traceparent", []string{"tracingContext", "traceparent"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tracing-context-tracestate") {
		_v, err := stringArg("tracing-context-tracestate", cmd.String("tracing-context-tracestate"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tracing-context-tracestate", []string{"tracingContext", "tracestate"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tracing-context-baggage") {
		_v, err := stringArg("tracing-context-baggage", cmd.String("tracing-context-baggage"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tracing-context-baggage", []string{"tracingContext", "baggage"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("include-deltas") {
		if err := _body.set("include-deltas", []string{"includeDeltas"}, cmd.Bool("include-deltas")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if err := _body.finish(_schema, map[string]string{"agentId": "--agent-id", "variationId": "--variation-id", "metadata": "--metadata", "metadata.labels": "--label", "metadata.externalId": "--external-id", "systemPromptData": "--system-prompt-data", "firstUserMessage": "--first-user-message", "secrets": "--secret", "memoryCascade": "--memory-cascade", "firstUserMessageData": "--first-user-message-data", "episodicMemory": "--episodic-memory", "episodicMemory.key": "--episodic-memory-key", "tenant": "--tenant", "tenant.id": "--tenant-id", "tenant.name": "--tenant-name", "subject": "--subject", "subject.id": "--subject-id", "subject.name": "--subject-name", "pinnedParameters": "--pinned-parameter", "clientTools": "--client-tools", "clientTools.definitions": "--client-tools-definition", "systemPrompt": "--system-prompt", "subAgentInheritance": "--sub-agent-inheritance", "tracingContext": "--tracing-context", "tracingContext.traceparent": "--tracing-context-traceparent", "tracingContext.tracestate": "--tracing-context-tracestate", "tracingContext.baggage": "--tracing-context-baggage", "includeDeltas": "--include-deltas"}, _strict); err != nil {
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
