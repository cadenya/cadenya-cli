package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaMemoryLayersCreate = "{\"$defs\":{\"CreateResourceMetadata\":{\"properties\":{\"externalId\":{\"description\":\"External ID for the resource (e.g., a workflow ID from an external system)\",\"type\":\"string\"},\"labels\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Key-value pairs for categorization and filtering. Values are 0-63\\n alphanumeric characters with \\\"-\\\", \\\"_\\\", or \\\".\\\" allowed between; keys\\n follow the same shape and additionally accept an optional DNS-subdomain\\n prefix (e.g. \\\"cadenya.com/\\\") of at most 253 characters.\\n Examples: {\\\"environment\\\": \\\"production\\\", \\\"team\\\": \\\"platform\\\", \\\"version\\\": \\\"v2\\\"}\",\"type\":\"object\"},\"name\":{\"description\":\"Human-readable name for the resource (e.g., \\\"Customer Support Agent\\\", \\\"Email Tool\\\")\",\"type\":\"string\"}},\"required\":[\"name\"],\"type\":\"object\"},\"MemoryLayerSpec\":{\"properties\":{\"agentId\":{\"description\":\"The agent this memory belongs to. Required on create, where it accepts\\n the canonical agent_… ID or external_id:<value>; reads return the\\n canonical ID. Cannot be changed. Empty only on layers created before\\n layers belonged to agents; no objective reads those by scope.\",\"type\":\"string\"},\"description\":{\"description\":\"Human-readable description of the layer's purpose. Layers the runtime\\n creates have a generated description.\",\"type\":\"string\"},\"episodicKey\":{\"description\":\"Separates several layers of the same agent, tenant and subject. An\\n objective created with this episodic_memory key reads and writes the\\n layer; a layer with no key is read by every objective in its scope.\\n Optional on create; cannot be changed.\",\"type\":\"string\"}},\"required\":[\"agentId\",\"episodicKey\"],\"type\":\"object\"},\"SubjectAssertion\":{\"properties\":{\"id\":{\"description\":\"The subject identifier in the customer's namespace (e.g. their user id).\\n Stored as the subject record's external_id; unique within the tenant.\",\"type\":\"string\"},\"name\":{\"description\":\"Optional human-readable name for the subject. Updates the subject\\n record's name on every assertion that provides it.\",\"type\":\"string\"}},\"required\":[\"id\"],\"type\":\"object\"},\"TenantAssertion\":{\"properties\":{\"id\":{\"description\":\"The tenant identifier in the customer's namespace (e.g. \\\"acme-corp\\\").\\n Stored as the tenant record's external_id; stable across requests.\",\"type\":\"string\"},\"name\":{\"description\":\"Optional human-readable name for the tenant. Updates the tenant record's\\n name on every assertion that provides it.\",\"type\":\"string\"}},\"required\":[\"id\"],\"type\":\"object\"}},\"properties\":{\"metadata\":{\"$ref\":\"CreateResourceMetadata\"},\"spec\":{\"$ref\":\"MemoryLayerSpec\"},\"subject\":{\"$ref\":\"SubjectAssertion\"},\"tenant\":{\"$ref\":\"TenantAssertion\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"}"

// MemoryLayersCreateConversion is the typed request produced from one urfave command.
type MemoryLayersCreateConversion struct {
	Params sdk.MemoryLayerCreateParams
	Body   any
}

// ConvertMemoryLayersCreate reads urfave values according to Redwood's operation IR.
func ConvertMemoryLayersCreate(cmd *cli.Command, out *MemoryLayersCreateConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	_schema := parseBodySchema(bodySchemaMemoryLayersCreate)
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
		if err := _body.applyDoc("tenant", []string{"tenant"}, cmd.String("tenant"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("subject") {
		if err := _body.applyDoc("subject", []string{"subject"}, cmd.String("subject"), _schema, _strict); err != nil {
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
	if cmd.IsSet("agent-id") {
		_v, err := stringArg("agent-id", cmd.String("agent-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-id", []string{"spec", "agentId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("episodic-key") {
		_v, err := stringArg("episodic-key", cmd.String("episodic-key"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("episodic-key", []string{"spec", "episodicKey"}, _v); err != nil {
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
	if err := _body.finish(_schema, map[string]string{"metadata": "--metadata", "metadata.name": "--name", "metadata.externalId": "--external-id", "metadata.labels": "--label", "spec": "--spec", "spec.description": "--description", "spec.agentId": "--agent-id", "spec.episodicKey": "--episodic-key", "tenant": "--tenant", "tenant.id": "--tenant-id", "tenant.name": "--tenant-name", "subject": "--subject", "subject.id": "--subject-id", "subject.name": "--subject-name"}, _strict); err != nil {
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
