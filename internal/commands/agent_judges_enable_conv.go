package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

// AgentJudgesEnableConversion is the typed request produced from one urfave command.
type AgentJudgesEnableConversion struct {
	Params sdk.AgentJudgeEnableParams
	Body   any
}

// ConvertAgentJudgesEnable reads urfave values according to Redwood's operation IR.
func ConvertAgentJudgesEnable(cmd *cli.Command, out *AgentJudgesEnableConversion) error {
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
