package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaWorkspaceSecretsUpdate = "{\"$defs\":{\"RemoteSecretSource\":{\"properties\":{\"url\":{\"description\":\"The HTTPS endpoint Cadenya sends the request to. Its host must be one of\\n the account's trusted endpoints. The URL may not contain credentials, a\\n fragment or template syntax. It is returned on reads and kept in\\n revisions: put nothing secret in it.\",\"type\":\"string\"}},\"required\":[\"url\"],\"type\":\"object\"},\"UpdateResourceMetadata\":{\"properties\":{\"externalId\":{\"description\":\"External ID for the resource (e.g., a workflow ID from an external system)\",\"type\":\"string\"},\"labels\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Key-value pairs for categorization and filtering. Values are 0-63\\n alphanumeric characters with \\\"-\\\", \\\"_\\\", or \\\".\\\" allowed between; keys\\n follow the same shape and additionally accept an optional DNS-subdomain\\n prefix (e.g. \\\"cadenya.com/\\\") of at most 253 characters.\\n Examples: {\\\"environment\\\": \\\"production\\\", \\\"team\\\": \\\"platform\\\", \\\"version\\\": \\\"v2\\\"}\",\"type\":\"object\"},\"name\":{\"description\":\"Human-readable name for the resource (e.g., \\\"Customer Support Agent\\\", \\\"Email Tool\\\")\",\"type\":\"string\"}},\"required\":[\"name\"],\"type\":\"object\"},\"WorkspaceSecretSpec\":{\"properties\":{\"remote\":{\"$ref\":\"RemoteSecretSource\",\"description\":\"Fetch the value from an endpoint you host each time a template needs it,\\n instead of storing it. Cadenya POSTs a signed RemoteSecretRequest to the\\n URL and uses the value in the RemoteSecretResponse. Set this or `value`,\\n not both. Setting it on an update erases the stored value. Reads return\\n it.\"},\"value\":{\"description\":\"The secret value. It is write-only: no read returns it, and a revision\\n snapshot never holds it. Set this or `remote`, not both; on create one of\\n them is required. On update, a non-empty value replaces the stored value\\n or the remote source, and an empty value keeps the current source.\",\"type\":\"string\"}},\"type\":\"object\"}},\"properties\":{\"metadata\":{\"$ref\":\"UpdateResourceMetadata\"},\"spec\":{\"$ref\":\"WorkspaceSecretSpec\"},\"updateMask\":{\"type\":\"string\"}},\"type\":\"object\"}"

// WorkspaceSecretsUpdateConversion is the typed request produced from one urfave command.
type WorkspaceSecretsUpdateConversion struct {
	Params sdk.WorkspaceSecretUpdateParams
	Body   any
}

// ConvertWorkspaceSecretsUpdate reads urfave values according to Redwood's operation IR.
func ConvertWorkspaceSecretsUpdate(cmd *cli.Command, out *WorkspaceSecretsUpdateConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	_schema := parseBodySchema(bodySchemaWorkspaceSecretsUpdate)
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
	if cmd.IsSet("remote") {
		if err := _body.applyDoc("remote", []string{"spec", "remote"}, cmd.String("remote"), _schema, _strict); err != nil {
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
	if cmd.IsSet("value") {
		_v, err := stringArg("value", cmd.String("value"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("value", []string{"spec", "value"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("remote-url") {
		_v, err := stringArg("remote-url", cmd.String("remote-url"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("remote-url", []string{"spec", "remote", "url"}, _v); err != nil {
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
	if err := checkSecretSource(_body, cmd, false); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	// A partial update names the paths it changes; a mask supplied
	// by flag or document wins.
	if _, _given := _body.lookup([]string{"updateMask"}); !_given {
		if _mask := _body.updateMask("updateMask"); _mask != "" {
			_ = _body.set("update-mask", []string{"updateMask"}, _mask)
		}
	}
	if err := _body.finish(_schema, map[string]string{"metadata": "--metadata", "metadata.name": "--name", "metadata.externalId": "--external-id", "metadata.labels": "--label", "spec": "--spec", "spec.value": "--value", "spec.remote": "--remote", "spec.remote.url": "--remote-url", "updateMask": "--update-mask"}, _strict); err != nil {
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
