package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaWidgetSessionsCreate = "{\"$defs\":{\"CreateOperationMetadata\":{\"properties\":{\"externalId\":{\"description\":\"External ID for the operation (e.g., a workflow ID from an external system)\",\"type\":\"string\"},\"labels\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Key-value pairs for categorization and filtering. Values are 0-63\\n alphanumeric characters with \\\"-\\\", \\\"_\\\", or \\\".\\\" allowed between; keys\\n follow the same shape and additionally accept an optional DNS-subdomain\\n prefix (e.g. \\\"cadenya.com/\\\") of at most 253 characters.\\n Examples: {\\\"priority\\\": \\\"high\\\", \\\"source\\\": \\\"api\\\", \\\"workflow\\\": \\\"onboarding\\\"}\",\"type\":\"object\"}},\"type\":\"object\"},\"CreateWidgetSessionRequestSecretSubAgentInheritance\":{\"enum\":[\"SUB_AGENT_INHERITANCE_NONE\",\"SUB_AGENT_INHERITANCE_DIRECT\",\"SUB_AGENT_INHERITANCE_ALL\"],\"enumShort\":{\"all\":\"SUB_AGENT_INHERITANCE_ALL\",\"direct\":\"SUB_AGENT_INHERITANCE_DIRECT\",\"none\":\"SUB_AGENT_INHERITANCE_NONE\"},\"type\":\"string\"},\"CreateWidgetSessionRequest_Secret\":{\"properties\":{\"name\":{\"type\":\"string\"},\"remote\":{\"$ref\":\"RemoteSecretSource\",\"description\":\"Fetch the value from a URL instead of storing it. Nothing is fetched\\n when the session is minted. Each tool call in a conversation the session\\n creates fetches it, and the request carries the session's tenant and\\n subject, so the URL can return a token for this visitor. Set exactly one\\n of value or remote.\"},\"subAgentInheritance\":{\"$ref\":\"CreateWidgetSessionRequestSecretSubAgentInheritance\",\"description\":\"Whether the sub-agents a conversation starts receive a copy of this\\n secret. Unset means none do. A value rotated by updating the session\\n reaches the copies on the conversation's next turn.\"},\"value\":{\"description\":\"The secret's value. Set exactly one of value or remote.\",\"type\":\"string\"}},\"type\":\"object\"},\"RemoteSecretSource\":{\"properties\":{\"url\":{\"description\":\"The HTTPS endpoint Cadenya sends the request to. Its host must be one of\\n the account's trusted endpoints. The URL may not contain credentials, a\\n fragment or template syntax. It is returned on reads and kept in\\n revisions: put nothing secret in it.\",\"type\":\"string\"}},\"required\":[\"url\"],\"type\":\"object\"},\"SubjectAssertion\":{\"properties\":{\"id\":{\"description\":\"The subject identifier in the customer's namespace (e.g. their user id).\\n Stored as the subject record's external_id; unique within the tenant.\",\"type\":\"string\"},\"name\":{\"description\":\"Optional human-readable name for the subject. Updates the subject\\n record's name on every assertion that provides it.\",\"type\":\"string\"}},\"required\":[\"id\"],\"type\":\"object\"},\"TenantAssertion\":{\"properties\":{\"id\":{\"description\":\"The tenant identifier in the customer's namespace (e.g. \\\"acme-corp\\\").\\n Stored as the tenant record's external_id; stable across requests.\",\"type\":\"string\"},\"name\":{\"description\":\"Optional human-readable name for the tenant. Updates the tenant record's\\n name on every assertion that provides it.\",\"type\":\"string\"}},\"required\":[\"id\"],\"type\":\"object\"},\"WidgetSessionSpec\":{\"properties\":{\"expiresAt\":{\"description\":\"Hard session expiry. Tokens never outlive it; after it passes the session\\n transitions to STATE_EXPIRED. Defaults to a server-chosen horizon when\\n unset.\",\"format\":\"date-time\",\"type\":\"string\"},\"pinnedParameters\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Parameters forced onto tool calls made by this session's conversations.\\n A pinned parameter is removed from the tool schema the LLM sees, and its\\n value is always overwritten server-side with the pinned value — so the\\n model cannot be tricked into calling a tool with a different id than the\\n one the session was minted for (e.g. pin \\\"workspaceId\\\" for an OpenAPI\\n tool with a /workspaces/{workspaceId} path). Flows to every objective\\n the session creates. See ToolRule for binding pinned keys to nested or\\n differently named parameters.\",\"type\":\"object\"},\"subAgentInheritance\":{\"$ref\":\"WidgetSessionSpecSubAgentInheritance\",\"description\":\"Whether the sub-agents a conversation starts receive the session's\\n pinned_parameters. Unset means none do, so a sub-agent's tool calls are\\n not held to the pinned values. Flows to every objective the session\\n creates, as CreateObjectiveRequest.sub_agent_inheritance.\"},\"subject\":{\"$ref\":\"SubjectAssertion\",\"description\":\"Required subject assertion — the visitor's ID within the tenant.\\n Sessions with the same tenant and subject share conversation history on\\n the same widget and agent, subject to the current session's permissions.\\n A static ID deliberately shares that history; use a distinct ID per\\n visitor when their conversations should be separate.\"},\"tenant\":{\"$ref\":\"TenantAssertion\",\"description\":\"Required tenant assertion — the customer's organization identifier.\\n Upserts the tenant record in the workspace. Every conversation created\\n through this session inherits the tenant and subject identity.\"},\"widgetId\":{\"description\":\"Widget this session is minted against. Accepts the canonical `wgt_…` form\\n or the `external_id:<value>` form.\",\"type\":\"string\"}},\"required\":[\"widgetId\",\"tenant\",\"subject\"],\"type\":\"object\"},\"WidgetSessionSpecSubAgentInheritance\":{\"enum\":[\"SUB_AGENT_INHERITANCE_NONE\",\"SUB_AGENT_INHERITANCE_DIRECT\",\"SUB_AGENT_INHERITANCE_ALL\"],\"enumShort\":{\"all\":\"SUB_AGENT_INHERITANCE_ALL\",\"direct\":\"SUB_AGENT_INHERITANCE_DIRECT\",\"none\":\"SUB_AGENT_INHERITANCE_NONE\"},\"type\":\"string\"}},\"properties\":{\"metadata\":{\"$ref\":\"CreateOperationMetadata\"},\"secrets\":{\"items\":{\"$ref\":\"CreateWidgetSessionRequest_Secret\"},\"type\":\"array\"},\"spec\":{\"$ref\":\"WidgetSessionSpec\"}},\"required\":[\"spec\"],\"type\":\"object\"}"

// WidgetSessionsCreateConversion is the typed request produced from one urfave command.
type WidgetSessionsCreateConversion struct {
	Params sdk.WidgetSessionCreateParams
	Body   any
}

// ConvertWidgetSessionsCreate reads urfave values according to Redwood's operation IR.
func ConvertWidgetSessionsCreate(cmd *cli.Command, out *WidgetSessionsCreateConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	_schema := parseBodySchema(bodySchemaWidgetSessionsCreate)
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
	if cmd.IsSet("tenant") {
		if err := _body.applyDoc("tenant", []string{"spec", "tenant"}, cmd.String("tenant"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("subject") {
		if err := _body.applyDoc("subject", []string{"spec", "subject"}, cmd.String("subject"), _schema, _strict); err != nil {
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
	if cmd.IsSet("widget-id") {
		_v, err := stringArg("widget-id", cmd.String("widget-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("widget-id", []string{"spec", "widgetId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tenant-id") {
		_v, err := stringArg("tenant-id", cmd.String("tenant-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tenant-id", []string{"spec", "tenant", "id"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tenant-name") {
		_v, err := stringArg("tenant-name", cmd.String("tenant-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tenant-name", []string{"spec", "tenant", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("subject-id") {
		_v, err := stringArg("subject-id", cmd.String("subject-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("subject-id", []string{"spec", "subject", "id"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("subject-name") {
		_v, err := stringArg("subject-name", cmd.String("subject-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("subject-name", []string{"spec", "subject", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("expires-at") {
		if err := _body.set("expires-at", []string{"spec", "expiresAt"}, cmd.String("expires-at")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("pinned-parameter") {
		if err := _body.applyEntries("pinned-parameter", []string{"spec", "pinnedParameters"}, cmd.StringSlice("pinned-parameter"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("sub-agent-inheritance") {
		_v, err := enumSpec{Values: []string{"SUB_AGENT_INHERITANCE_NONE", "SUB_AGENT_INHERITANCE_DIRECT", "SUB_AGENT_INHERITANCE_ALL"}, Short: []string{"none", "direct", "all"}}.parse("sub-agent-inheritance", cmd.String("sub-agent-inheritance"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("sub-agent-inheritance", []string{"spec", "subAgentInheritance"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("secret") {
		if err := _body.applyShorthandItems("secret", []string{"secrets"}, cmd.StringSlice("secret"), shorthandSpec{Fields: []shorthandField{{Wire: "name", Key: "name", Kind: scalarString, Enum: nil, Required: false}, {Wire: "value", Key: "value", Kind: scalarString, Enum: nil, Required: false}, {Wire: "subAgentInheritance", Key: "sub-agent-inheritance", Kind: scalarString, Enum: &enumSpec{Values: []string{"SUB_AGENT_INHERITANCE_NONE", "SUB_AGENT_INHERITANCE_DIRECT", "SUB_AGENT_INHERITANCE_ALL"}, Short: []string{"none", "direct", "all"}}, Required: false}}}); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if err := _body.finish(_schema, map[string]string{"metadata": "--metadata", "metadata.labels": "--label", "metadata.externalId": "--external-id", "spec": "--spec", "spec.widgetId": "--widget-id", "spec.tenant": "--tenant", "spec.tenant.id": "--tenant-id", "spec.tenant.name": "--tenant-name", "spec.subject": "--subject", "spec.subject.id": "--subject-id", "spec.subject.name": "--subject-name", "spec.expiresAt": "--expires-at", "spec.pinnedParameters": "--pinned-parameter", "spec.subAgentInheritance": "--sub-agent-inheritance", "secrets": "--secret"}, _strict); err != nil {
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
