package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaTelemetryDestinationsUpdate = "{\"$defs\":{\"TelemetryDestinationSpec\":{\"properties\":{\"convention\":{\"$ref\":\"TelemetryDestinationSpecConvention\",\"description\":\"The attribute conventions spans are written in. Defaults to\\n ATTRIBUTE_CONVENTION_GEN_AI.\"},\"disableCompression\":{\"description\":\"Send request bodies uncompressed. By default they are gzipped, which\\n every provider tested accepts except Arize.\",\"type\":\"boolean\"},\"headers\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Headers sent with every export request, such as an API key. Values are\\n templates: reference a workspace secret with `{{ secrets.NAME }}`, and\\n build Basic credentials with the `base64_encode` filter, such as\\n `Basic {{ secrets.PUBLIC_KEY | append: \\\":\\\" | append: secrets.SECRET_KEY | base64_encode }}`.\\n Reads return the templates, never the resolved values.\",\"type\":\"object\"},\"resourceAttributes\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"OpenTelemetry resource attributes added to every export, such as\\n `service.name` or a provider's project attribute. Values are sent as\\n written; they are not templates.\",\"type\":\"object\"},\"sampleRatio\":{\"description\":\"The fraction of conversations sent, greater than 0 and at most 1.\\n Unset sends every conversation. A conversation is an objective and its\\n sub-agents: it is sent whole or not at all.\",\"type\":\"number\"},\"spanAttributes\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Attributes added to every span this destination receives, for receivers\\n that group or route by a span attribute of their own. Values are\\n templates rendered for the span's objective: `{{ objective.id }}`,\\n `{{ objective.external_id }}`, `{{ objective.root_id }}`,\\n `{{ objective.parent_id }}` and `{{ objective.labels.NAME }}`. Braintrust,\\n for example, groups an objective's traces into one conversation by\\n `braintrust.metadata.conversation_id` set to `{{ objective.id }}`. They\\n cannot read secrets: an attribute is data the receiver stores. An\\n attribute that renders empty is left off.\",\"type\":\"object\"},\"tracesEndpoint\":{\"description\":\"The full OTLP/HTTP traces URL, including its path, such as\\n `https://api.honeycomb.io/v1/traces`. Nothing is appended to it. It must\\n use https, carry no credentials or fragment, and its host must be one of\\n the account's trusted endpoints.\",\"type\":\"string\"}},\"required\":[\"tracesEndpoint\"],\"type\":\"object\"},\"TelemetryDestinationSpecConvention\":{\"enum\":[\"ATTRIBUTE_CONVENTION_GEN_AI\",\"ATTRIBUTE_CONVENTION_OPENINFERENCE\"],\"enumShort\":{\"gen-ai\":\"ATTRIBUTE_CONVENTION_GEN_AI\",\"openinference\":\"ATTRIBUTE_CONVENTION_OPENINFERENCE\"},\"type\":\"string\"},\"UpdateResourceMetadata\":{\"properties\":{\"externalId\":{\"description\":\"External ID for the resource (e.g., a workflow ID from an external system)\",\"type\":\"string\"},\"labels\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Key-value pairs for categorization and filtering. Values are 0-63\\n alphanumeric characters with \\\"-\\\", \\\"_\\\", or \\\".\\\" allowed between; keys\\n follow the same shape and additionally accept an optional DNS-subdomain\\n prefix (e.g. \\\"cadenya.com/\\\") of at most 253 characters.\\n Examples: {\\\"environment\\\": \\\"production\\\", \\\"team\\\": \\\"platform\\\", \\\"version\\\": \\\"v2\\\"}\",\"type\":\"object\"},\"name\":{\"description\":\"Human-readable name for the resource (e.g., \\\"Customer Support Agent\\\", \\\"Email Tool\\\")\",\"type\":\"string\"}},\"required\":[\"name\"],\"type\":\"object\"}},\"properties\":{\"metadata\":{\"$ref\":\"UpdateResourceMetadata\"},\"spec\":{\"$ref\":\"TelemetryDestinationSpec\"},\"updateMask\":{\"type\":\"string\"}},\"type\":\"object\"}"

// TelemetryDestinationsUpdateConversion is the typed request produced from one urfave command.
type TelemetryDestinationsUpdateConversion struct {
	Params sdk.TelemetryDestinationUpdateParams
	Body   any
}

// ConvertTelemetryDestinationsUpdate reads urfave values according to Redwood's operation IR.
func ConvertTelemetryDestinationsUpdate(cmd *cli.Command, out *TelemetryDestinationsUpdateConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	_schema := parseBodySchema(bodySchemaTelemetryDestinationsUpdate)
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
	if cmd.IsSet("traces-endpoint") {
		_v, err := stringArg("traces-endpoint", cmd.String("traces-endpoint"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("traces-endpoint", []string{"spec", "tracesEndpoint"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("header") {
		if err := _body.applyEntries("header", []string{"spec", "headers"}, cmd.StringSlice("header"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("resource-attribute") {
		if err := _body.applyEntries("resource-attribute", []string{"spec", "resourceAttributes"}, cmd.StringSlice("resource-attribute"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("convention") {
		_v, err := enumSpec{Values: []string{"ATTRIBUTE_CONVENTION_GEN_AI", "ATTRIBUTE_CONVENTION_OPENINFERENCE"}, Short: []string{"gen-ai", "openinference"}}.parse("convention", cmd.String("convention"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("convention", []string{"spec", "convention"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("sample-ratio") {
		if err := _body.set("sample-ratio", []string{"spec", "sampleRatio"}, cmd.Float64("sample-ratio")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("disable-compression") {
		if err := _body.set("disable-compression", []string{"spec", "disableCompression"}, cmd.Bool("disable-compression")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("span-attribute") {
		if err := _body.applyEntries("span-attribute", []string{"spec", "spanAttributes"}, cmd.StringSlice("span-attribute"), scalarString, nil); err != nil {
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
	if err := _body.finish(_schema, map[string]string{"metadata": "--metadata", "metadata.name": "--name", "metadata.externalId": "--external-id", "metadata.labels": "--label", "spec": "--spec", "spec.tracesEndpoint": "--traces-endpoint", "spec.headers": "--header", "spec.resourceAttributes": "--resource-attribute", "spec.convention": "--convention", "spec.sampleRatio": "--sample-ratio", "spec.disableCompression": "--disable-compression", "spec.spanAttributes": "--span-attribute", "updateMask": "--update-mask"}, _strict); err != nil {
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
