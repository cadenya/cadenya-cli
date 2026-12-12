package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

// RevisionsRetrieveConversion is the typed request produced from one urfave command.
type RevisionsRetrieveConversion struct {
	Params sdk.RevisionRetrieveParams
	Body   any
}

// ConvertRevisionsRetrieve reads urfave values according to Redwood's operation IR.
func ConvertRevisionsRetrieve(cmd *cli.Command, out *RevisionsRetrieveConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	if cmd.IsSet("include-base") {
		values["includeBase"] = cmd.Bool("include-base")
	}
	if err := decodeParams(values, &out.Params); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	return nil
}
