package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

// ObjectivesListSkillsConversion is the typed request produced from one urfave command.
type ObjectivesListSkillsConversion struct {
	Params sdk.ObjectiveListSkillsParams
	Body   any
}

// ConvertObjectivesListSkills reads urfave values according to Redwood's operation IR.
func ConvertObjectivesListSkills(cmd *cli.Command, out *ObjectivesListSkillsConversion) error {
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
	if err := decodeParams(values, &out.Params); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	return nil
}
