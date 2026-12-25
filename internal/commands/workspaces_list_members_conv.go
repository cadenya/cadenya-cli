package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

// WorkspacesListMembersConversion is the typed request produced from one urfave command.
type WorkspacesListMembersConversion struct {
	Params sdk.WorkspaceListMembersParams
	Body   any
}

// ConvertWorkspacesListMembers reads urfave values according to Redwood's operation IR.
func ConvertWorkspacesListMembers(cmd *cli.Command, out *WorkspacesListMembersConversion) error {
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
	if cmd.IsSet("query") {
		values["query"] = cmd.String("query")
	}
	if err := decodeParams(values, &out.Params); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	return nil
}
