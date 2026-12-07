package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaObjectivesRespondToElicitation = "{\"$defs\":{\"RespondToObjectiveElicitationRequestAction2\":{\"enum\":[\"ELICITATION_ACTION_ACCEPT\",\"ELICITATION_ACTION_DECLINE\",\"ELICITATION_ACTION_CANCEL\"],\"enumShort\":{\"accept\":\"ELICITATION_ACTION_ACCEPT\",\"cancel\":\"ELICITATION_ACTION_CANCEL\",\"decline\":\"ELICITATION_ACTION_DECLINE\"},\"type\":\"string\"}},\"properties\":{\"action\":{\"$ref\":\"RespondToObjectiveElicitationRequestAction2\"},\"content\":{\"additionalProperties\":{},\"type\":\"object\"}},\"required\":[\"action\"],\"type\":\"object\"}"

// ObjectivesRespondToElicitationConversion is the typed request produced from one urfave command.
type ObjectivesRespondToElicitationConversion struct {
	Params sdk.ObjectiveRespondToElicitationParams
	Body   any
}

// ConvertObjectivesRespondToElicitation reads urfave values according to Redwood's operation IR.
func ConvertObjectivesRespondToElicitation(cmd *cli.Command, out *ObjectivesRespondToElicitationConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	if cmd.IsSet("elicitation-id") {
		values["elicitationId"] = cmd.String("elicitation-id")
	}
	_schema := parseBodySchema(bodySchemaObjectivesRespondToElicitation)
	_body := newBodyBuilder()
	_strict := cmd.Bool("strict")
	var _rawBody any
	if cmd.IsSet("file") {
		if err := _body.applyFile("file", cmd.String("file"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("action") {
		_v, err := enumSpec{Values: []string{"ELICITATION_ACTION_ACCEPT", "ELICITATION_ACTION_DECLINE", "ELICITATION_ACTION_CANCEL"}, Short: []string{"accept", "decline", "cancel"}}.parse("action", cmd.String("action"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("action", []string{"action"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("content") {
		if err := _body.applyEntryDocs("content", []string{"content"}, cmd.StringSlice("content")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if err := _body.finish(_schema, map[string]string{"action": "--action", "content": "--content"}, _strict); err != nil {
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
