package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

// ToolsRetrieveSetSkillConversion is the typed request produced from one urfave command.
type ToolsRetrieveSetSkillConversion struct {
	Params sdk.ToolRetrieveSetSkillParams
	Body   any
}

// ConvertToolsRetrieveSetSkill reads urfave values according to Redwood's operation IR.
func ConvertToolsRetrieveSetSkill(cmd *cli.Command, out *ToolsRetrieveSetSkillConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	if cmd.IsSet("tool-set-id") {
		values["toolSetId"] = cmd.String("tool-set-id")
	}
	if err := decodeParams(values, &out.Params); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	return nil
}
