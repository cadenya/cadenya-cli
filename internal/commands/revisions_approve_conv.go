package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaRevisionsApprove = "{\"$defs\":{},\"properties\":{\"validateOnly\":{\"type\":\"boolean\"}},\"type\":\"object\"}"

// RevisionsApproveConversion is the typed request produced from one urfave command.
type RevisionsApproveConversion struct {
	Params sdk.RevisionApproveParams
	Body   any
}

// ConvertRevisionsApprove reads urfave values according to Redwood's operation IR.
func ConvertRevisionsApprove(cmd *cli.Command, out *RevisionsApproveConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	_schema := parseBodySchema(bodySchemaRevisionsApprove)
	_body := newBodyBuilder()
	_strict := cmd.Bool("strict")
	var _rawBody any
	if cmd.IsSet("file") {
		if err := _body.applyFile("file", cmd.String("file"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("validate-only") {
		if err := _body.set("validate-only", []string{"validateOnly"}, cmd.Bool("validate-only")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if err := _body.finish(_schema, map[string]string{"validateOnly": "--validate-only"}, _strict); err != nil {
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
