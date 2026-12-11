package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaAgentSkillsUpdate = "{\"$defs\":{\"AgentSkillSpec\":{\"properties\":{\"description\":{\"description\":\"When to use the skill. Shown to the model next to the key.\",\"type\":\"string\"},\"frontmatter\":{\"$ref\":\"SkillFrontmatter\",\"description\":\"Optional fields of the Agent Skills format. They are stored and returned\\n unchanged and do not affect how the skill runs.\"},\"key\":{\"description\":\"What the model sees and passes to use the skill. 1 to 64 characters of\\n lowercase letters, digits and single hyphens, with no hyphen at either\\n end. Two skills of one agent may share a key, so that a variation can try\\n a replacement for a skill under the same key.\",\"type\":\"string\"}},\"required\":[\"key\",\"description\"],\"type\":\"object\"},\"SkillFrontmatter\":{\"properties\":{\"compatibility\":{\"description\":\"What the skill needs from its environment.\",\"type\":\"string\"},\"license\":{\"description\":\"The license the skill is offered under.\",\"type\":\"string\"},\"metadata\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Free-form key-value pairs.\",\"type\":\"object\"}},\"type\":\"object\"},\"UpdateResourceMetadata\":{\"properties\":{\"externalId\":{\"description\":\"External ID for the resource (e.g., a workflow ID from an external system)\",\"type\":\"string\"},\"labels\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Key-value pairs for categorization and filtering. Values are 0-63\\n alphanumeric characters with \\\"-\\\", \\\"_\\\", or \\\".\\\" allowed between; keys\\n follow the same shape and additionally accept an optional DNS-subdomain\\n prefix (e.g. \\\"cadenya.com/\\\") of at most 253 characters.\\n Examples: {\\\"environment\\\": \\\"production\\\", \\\"team\\\": \\\"platform\\\", \\\"version\\\": \\\"v2\\\"}\",\"type\":\"object\"},\"name\":{\"description\":\"Human-readable name for the resource (e.g., \\\"Customer Support Agent\\\", \\\"Email Tool\\\")\",\"type\":\"string\"}},\"required\":[\"name\"],\"type\":\"object\"}},\"properties\":{\"content\":{\"type\":\"string\"},\"metadata\":{\"$ref\":\"UpdateResourceMetadata\"},\"spec\":{\"$ref\":\"AgentSkillSpec\"},\"updateMask\":{\"type\":\"string\"}},\"type\":\"object\"}"

// AgentSkillsUpdateConversion is the typed request produced from one urfave command.
type AgentSkillsUpdateConversion struct {
	Params sdk.AgentSkillUpdateParams
	Body   any
}

// ConvertAgentSkillsUpdate reads urfave values according to Redwood's operation IR.
func ConvertAgentSkillsUpdate(cmd *cli.Command, out *AgentSkillsUpdateConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	_schema := parseBodySchema(bodySchemaAgentSkillsUpdate)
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
	if cmd.IsSet("frontmatter") {
		if err := _body.applyDoc("frontmatter", []string{"spec", "frontmatter"}, cmd.String("frontmatter"), _schema, _strict); err != nil {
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
	if cmd.IsSet("key") {
		_v, err := stringArg("key", cmd.String("key"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("key", []string{"spec", "key"}, _v); err != nil {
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
	if cmd.IsSet("frontmatter-license") {
		_v, err := stringArg("frontmatter-license", cmd.String("frontmatter-license"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("frontmatter-license", []string{"spec", "frontmatter", "license"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("frontmatter-compatibility") {
		_v, err := stringArg("frontmatter-compatibility", cmd.String("frontmatter-compatibility"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("frontmatter-compatibility", []string{"spec", "frontmatter", "compatibility"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("frontmatter-metadata") {
		if err := _body.applyEntries("frontmatter-metadata", []string{"spec", "frontmatter", "metadata"}, cmd.StringSlice("frontmatter-metadata"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("content") {
		_v, err := stringArg("content", cmd.String("content"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("content", []string{"content"}, _v); err != nil {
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
	if err := _body.finish(_schema, map[string]string{"metadata": "--metadata", "metadata.name": "--name", "metadata.externalId": "--external-id", "metadata.labels": "--label", "spec": "--spec", "spec.key": "--key", "spec.description": "--description", "spec.frontmatter": "--frontmatter", "spec.frontmatter.license": "--frontmatter-license", "spec.frontmatter.compatibility": "--frontmatter-compatibility", "spec.frontmatter.metadata": "--frontmatter-metadata", "content": "--content", "updateMask": "--update-mask"}, _strict); err != nil {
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
