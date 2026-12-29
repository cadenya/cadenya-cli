package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

// ModelsListConversion is the typed request produced from one urfave command.
type ModelsListConversion struct {
	Params sdk.ModelListParams
	Body   any
}

// ConvertModelsList reads urfave values according to Redwood's operation IR.
func ConvertModelsList(cmd *cli.Command, out *ModelsListConversion) error {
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
	if cmd.IsSet("prefix") {
		values["prefix"] = cmd.String("prefix")
	}
	if cmd.IsSet("query") {
		values["query"] = cmd.String("query")
	}
	if cmd.IsSet("type") {
		values["type"] = cmd.String("type")
	}
	if cmd.IsSet("state") {
		values["state"] = cmd.String("state")
	}
	if cmd.IsSet("ai-provider-key-id") {
		values["aiProviderKeyId"] = cmd.String("ai-provider-key-id")
	}
	if cmd.IsSet("is-assigned") {
		values["isAssigned"] = cmd.Bool("is-assigned")
	}
	if cmd.IsSet("labels") {
		values["labels"] = cmd.String("labels")
	}
	if cmd.IsSet("sort-order") {
		values["sortOrder"] = cmd.String("sort-order")
	}
	if cmd.IsSet("include-info") {
		values["includeInfo"] = cmd.Bool("include-info")
	}
	if err := decodeParams(values, &out.Params); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	return nil
}
