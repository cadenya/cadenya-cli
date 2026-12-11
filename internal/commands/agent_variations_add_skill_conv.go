package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaAgentVariationsAddSkill = "{\"$defs\":{\"AddAgentVariationSkillRequestExecution2\":{\"enum\":[\"SKILL_EXECUTION_INLINE\",\"SKILL_EXECUTION_SUB_AGENT\"],\"enumShort\":{\"inline\":\"SKILL_EXECUTION_INLINE\",\"sub-agent\":\"SKILL_EXECUTION_SUB_AGENT\"},\"type\":\"string\"}},\"properties\":{\"execution\":{\"$ref\":\"AddAgentVariationSkillRequestExecution2\"},\"skillId\":{\"type\":\"string\"}},\"required\":[\"skillId\"],\"type\":\"object\"}"

// AgentVariationsAddSkillConversion is the typed request produced from one urfave command.
type AgentVariationsAddSkillConversion struct {
	Params sdk.AgentVariationAddSkillParams
	Body   any
}

// ConvertAgentVariationsAddSkill reads urfave values according to Redwood's operation IR.
func ConvertAgentVariationsAddSkill(cmd *cli.Command, out *AgentVariationsAddSkillConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	_schema := parseBodySchema(bodySchemaAgentVariationsAddSkill)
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
	if cmd.IsSet("execution") {
		_v, err := enumSpec{Values: []string{"SKILL_EXECUTION_INLINE", "SKILL_EXECUTION_SUB_AGENT"}, Short: []string{"inline", "sub-agent"}}.parse("execution", cmd.String("execution"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("execution", []string{"execution"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if err := _body.finish(_schema, map[string]string{"skillId": "--skill-id", "execution": "--execution"}, _strict); err != nil {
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
