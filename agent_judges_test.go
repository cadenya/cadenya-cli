package main

import (
	"strings"
	"testing"
)

func TestJudgeRun(t *testing.T) {
	api := newFakeSecretsAPI(t, 200, `{"workflowId":"wf_1"}`)
	res := runAPI(t, api, "agents", "judges", "run", "judge_1", "--agent-id", "agent_1", "--objective-id", "obj_1", "--request-id", "req_1")
	if res.code != 0 || !strings.Contains(res.stdout, "wf_1") {
		t.Fatalf("run failed: %s %s", res.stderr, res.stdout)
	}
	reqs := api.recorded()
	if len(reqs) != 1 || reqs[0].method != "POST" || reqs[0].path != "/v1/workspaces/ws_1/agents/agent_1/judges/judge_1/run" || reqs[0].body["objectiveId"] != "obj_1" || reqs[0].body["requestId"] != "req_1" {
		t.Fatalf("unexpected requests: %+v", reqs)
	}
}

func TestJudgeListDefaultDisplay(t *testing.T) {
	api := newFakeSecretsAPI(t, 200, `{"items":[{"metadata":{"id":"judge_1","name":"Quality"},"state":"STATE_ENABLED"}]}`)
	res := runAPI(t, api, "agents", "judges", "list", "--agent-id", "agent_1")
	if res.code != 0 || !strings.Contains(res.stdout, "Quality") || !strings.Contains(res.stdout, "STATE") {
		t.Fatalf("list failed: %s %s", res.stderr, res.stdout)
	}
}
