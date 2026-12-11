package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaAgentVariationsRemoveSkill = "{\"$defs\":{},\"properties\":{\"skillId\":{\"type\":\"string\"}},\"required\":[\"skillId\"],\"type\":\"object\"}"

// AgentVariationsRemoveSkillConversion is the typed request produced from one urfave command.
type AgentVariationsRemoveSkillConversion struct {
	Params sdk.AgentVariationRemoveSkillParams
	Body   any
}

// ConvertAgentVariationsRemoveSkill reads urfave values according to Redwood's operation IR.
func ConvertAgentVariationsRemoveSkill(cmd *cli.Command, out *AgentVariationsRemoveSkillConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	_schema := parseBodySchema(bodySchemaAgentVariationsRemoveSkill)
	_body := newBodyBuilder()
	_strict := cmd.Bool("strict")
	var _rawBody any
	if cmd.IsSet("file") {
		if err := _body.applyFile("file", cmd.String("file"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("skill-id") {
		_v, err := stringArg("skill-id", cmd.String("skill-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("skill-id", []string{"skillId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if err := _body.finish(_schema, map[string]string{"skillId": "--skill-id"}, _strict); err != nil {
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
