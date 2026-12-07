package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

// ObjectivesRetrieveElicitationConversion is the typed request produced from one urfave command.
type ObjectivesRetrieveElicitationConversion struct {
	Params sdk.ObjectiveRetrieveElicitationParams
	Body   any
}

// ConvertObjectivesRetrieveElicitation reads urfave values according to Redwood's operation IR.
func ConvertObjectivesRetrieveElicitation(cmd *cli.Command, out *ObjectivesRetrieveElicitationConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	if cmd.IsSet("elicitation-id") {
		values["elicitationId"] = cmd.String("elicitation-id")
	}
	if err := decodeParams(values, &out.Params); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	return nil
}
