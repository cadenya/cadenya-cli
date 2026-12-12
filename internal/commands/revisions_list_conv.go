package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

// RevisionsListConversion is the typed request produced from one urfave command.
type RevisionsListConversion struct {
	Params sdk.RevisionListParams
	Body   any
}

// ConvertRevisionsList reads urfave values according to Redwood's operation IR.
func ConvertRevisionsList(cmd *cli.Command, out *RevisionsListConversion) error {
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
	if cmd.IsSet("resource-type") {
		values["resourceType"] = cmd.String("resource-type")
	}
	if cmd.IsSet("resource-id") {
		values["resourceId"] = cmd.String("resource-id")
	}
	if cmd.IsSet("profile-id") {
		values["profileId"] = cmd.String("profile-id")
	}
	if cmd.IsSet("action") {
		values["action"] = cmd.String("action")
	}
	if cmd.IsSet("state") {
		values["state"] = cmd.String("state")
	}
	if cmd.IsSet("created-after") {
		values["createdAfter"] = cmd.String("created-after")
	}
	if cmd.IsSet("created-before") {
		values["createdBefore"] = cmd.String("created-before")
	}
	if cmd.IsSet("owner-id") {
		values["ownerId"] = cmd.String("owner-id")
	}
	if cmd.IsSet("sort-order") {
		values["sortOrder"] = cmd.String("sort-order")
	}
	if err := decodeParams(values, &out.Params); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	return nil
}
