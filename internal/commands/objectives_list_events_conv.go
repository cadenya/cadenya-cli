package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

// ObjectivesListEventsConversion is the typed request produced from one urfave command.
type ObjectivesListEventsConversion struct {
	Params sdk.ObjectiveListEventsParams
	Body   any
}

// ConvertObjectivesListEvents reads urfave values according to Redwood's operation IR.
func ConvertObjectivesListEvents(cmd *cli.Command, out *ObjectivesListEventsConversion) error {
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
	if cmd.IsSet("sort-order") {
		values["sortOrder"] = cmd.String("sort-order")
	}
	if cmd.IsSet("include-info") {
		values["includeInfo"] = cmd.Bool("include-info")
	}
	if cmd.IsSet("window-id") {
		values["windowId"] = cmd.String("window-id")
	}
	if cmd.IsSet("since-event-id") {
		values["sinceEventId"] = cmd.String("since-event-id")
	}
	if cmd.IsSet("labels") {
		values["labels"] = cmd.String("labels")
	}
	if cmd.IsSet("judgement-feedback-id") {
		values["judgementFeedbackId"] = cmd.String("judgement-feedback-id")
	}
	if err := decodeParams(values, &out.Params); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	return nil
}
