package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

// TelemetryDestinationsDeleteConversion is the typed request produced from one urfave command.
type TelemetryDestinationsDeleteConversion struct {
	Params sdk.TelemetryDestinationDeleteParams
	Body   any
}

// ConvertTelemetryDestinationsDelete reads urfave values according to Redwood's operation IR.
func ConvertTelemetryDestinationsDelete(cmd *cli.Command, out *TelemetryDestinationsDeleteConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	if err := decodeParams(values, &out.Params); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	return nil
}
