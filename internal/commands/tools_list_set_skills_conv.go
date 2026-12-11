package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

// ToolsListSetSkillsConversion is the typed request produced from one urfave command.
type ToolsListSetSkillsConversion struct {
	Params sdk.ToolListSetSkillsParams
	Body   any
}

// ConvertToolsListSetSkills reads urfave values according to Redwood's operation IR.
func ConvertToolsListSetSkills(cmd *cli.Command, out *ToolsListSetSkillsConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	if cmd.IsSet("tool-set-id") {
		values["toolSetId"] = cmd.String("tool-set-id")
	}
	if cmd.IsSet("limit") {
		values["limit"] = cmd.Int32("limit")
	}
	if cmd.IsSet("cursor") {
		values["cursor"] = cmd.String("cursor")
	}
	if cmd.IsSet("query") {
		values["query"] = cmd.String("query")
	}
	if cmd.IsSet("states") {
		values["states"] = cmd.StringSlice("states")
	}
	if cmd.IsSet("sort-order") {
		values["sortOrder"] = cmd.String("sort-order")
	}
	if err := decodeParams(values, &out.Params); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	return nil
}
