package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

// ObjectivesListElicitationsConversion is the typed request produced from one urfave command.
type ObjectivesListElicitationsConversion struct {
	Params sdk.ObjectiveListElicitationsParams
	Body   any
}

// ConvertObjectivesListElicitations reads urfave values according to Redwood's operation IR.
func ConvertObjectivesListElicitations(cmd *cli.Command, out *ObjectivesListElicitationsConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	if cmd.IsSet("limit") {
		values["limit"] = cmd.Int32("limit")
	}
	if cmd.IsSet("cursor") {
		values["cursor"] = cmd.String("cursor")
	}
	if cmd.IsSet("tool-call-id") {
		values["toolCallId"] = cmd.String("tool-call-id")
	}
	if cmd.IsSet("state") {
		values["state"] = cmd.String("state")
	}
	if err := decodeParams(values, &out.Params); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	return nil
}
