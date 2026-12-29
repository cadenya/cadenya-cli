package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

// AgentJudgesDisableConversion is the typed request produced from one urfave command.
type AgentJudgesDisableConversion struct {
	Params sdk.AgentJudgeDisableParams
	Body   any
}

// ConvertAgentJudgesDisable reads urfave values according to Redwood's operation IR.
func ConvertAgentJudgesDisable(cmd *cli.Command, out *AgentJudgesDisableConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	if cmd.IsSet("agent-id") {
		values["agentId"] = cmd.String("agent-id")
	}
	if err := decodeParams(values, &out.Params); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	return nil
}
