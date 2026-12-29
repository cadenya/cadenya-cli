package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaAgentJudgesRun = "{\"$defs\":{},\"properties\":{\"objectiveId\":{\"type\":\"string\"},\"requestId\":{\"type\":\"string\"}},\"required\":[\"objectiveId\",\"requestId\"],\"type\":\"object\"}"

// AgentJudgesRunConversion is the typed request produced from one urfave command.
type AgentJudgesRunConversion struct {
	Params sdk.AgentJudgeRunParams
	Body   any
}

// ConvertAgentJudgesRun reads urfave values according to Redwood's operation IR.
func ConvertAgentJudgesRun(cmd *cli.Command, out *AgentJudgesRunConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	if cmd.IsSet("agent-id") {
		values["agentId"] = cmd.String("agent-id")
	}
	_schema := parseBodySchema(bodySchemaAgentJudgesRun)
	_body := newBodyBuilder()
	_strict := cmd.Bool("strict")
	var _rawBody any
	if cmd.IsSet("file") {
		if err := _body.applyFile("file", cmd.String("file"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("objective-id") {
		_v, err := stringArg("objective-id", cmd.String("objective-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("objective-id", []string{"objectiveId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("request-id") {
		_v, err := stringArg("request-id", cmd.String("request-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("request-id", []string{"requestId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if err := _body.finish(_schema, map[string]string{"objectiveId": "--objective-id", "requestId": "--request-id"}, _strict); err != nil {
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
