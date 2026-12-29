package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

// AgentJudgesListConversion is the typed request produced from one urfave command.
type AgentJudgesListConversion struct {
	Params sdk.AgentJudgeListParams
	Body   any
}

// ConvertAgentJudgesList reads urfave values according to Redwood's operation IR.
func ConvertAgentJudgesList(cmd *cli.Command, out *AgentJudgesListConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	if cmd.IsSet("agent-id") {
		values["agentId"] = cmd.String("agent-id")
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
	if cmd.IsSet("labels") {
		values["labels"] = cmd.String("labels")
	}
	if cmd.IsSet("include-archived") {
		values["includeArchived"] = cmd.Bool("include-archived")
	}
	if cmd.IsSet("sort-order") {
		values["sortOrder"] = cmd.String("sort-order")
	}
	if err := decodeParams(values, &out.Params); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	return nil
}
