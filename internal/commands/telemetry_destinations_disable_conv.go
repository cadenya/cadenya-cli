package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

// TelemetryDestinationsDisableConversion is the typed request produced from one urfave command.
type TelemetryDestinationsDisableConversion struct {
	Params sdk.TelemetryDestinationDisableParams
	Body   any
}

// ConvertTelemetryDestinationsDisable reads urfave values according to Redwood's operation IR.
func ConvertTelemetryDestinationsDisable(cmd *cli.Command, out *TelemetryDestinationsDisableConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	if err := decodeParams(values, &out.Params); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	return nil
}
