package main

import (
	"encoding/json"
	"strings"
	"testing"
)

const scheduleJSON = `{"metadata":{"id":"as_1","name":"Morning summary"},"spec":{"schedule":{}}}`

func TestSchedulesUpdateSendsCompletionNotification(t *testing.T) {
	api := newFakeSecretsAPI(t, 200, scheduleJSON)
	res := runAPI(t, api, "agents", "schedules", "update", "agent_1", "as_1",
		"--completion-notification-destination", `{"type":"email","email":{"address":"ada@example.com"}}`,
		"--completion-notification-include-last-assistant-message")
	if res.code != 0 {
		t.Fatalf("update failed: %s", res.stderr)
	}
	reqs := api.recorded()
	if len(reqs) != 1 {
		t.Fatalf("got %d requests, want 1", len(reqs))
	}
	var got struct {
		CompletionNotification struct {
			Destinations []struct {
				Type  string
				Email struct{ Address string }
			}
			IncludeLastAssistantMessage bool
		}
	}
	if err := json.Unmarshal([]byte(specOf(t, reqs[0])), &got); err != nil {
		t.Fatal(err)
	}
	n := got.CompletionNotification
	if len(n.Destinations) != 1 || n.Destinations[0].Type != "email" || n.Destinations[0].Email.Address != "ada@example.com" || !n.IncludeLastAssistantMessage {
		t.Fatalf("unexpected completion notification: %+v", n)
	}
	if mask, _ := reqs[0].body["updateMask"].(string); !strings.Contains(mask, "spec.completionNotification") {
		t.Fatalf("update mask %q does not cover the notification", mask)
	}
}

func TestWorkspacesListMembersShowsATable(t *testing.T) {
	api := newFakeSecretsAPI(t, 200, `{"items":[{"profileId":"profile_1","actorId":"actor_1","name":"Ada Lovelace","email":"ada@example.com"}]}`)
	res := runAPI(t, api, "workspaces", "list-members", "--query", "ada")
	if res.code != 0 {
		t.Fatalf("list-members failed: %s", res.stderr)
	}
	for _, want := range []string{"PROFILE", "NAME", "EMAIL", "profile_1", "Ada Lovelace", "ada@example.com"} {
		if !strings.Contains(res.stdout, want) {
			t.Errorf("output does not contain %q:\n%s", want, res.stdout)
		}
	}
	if reqs := api.recorded(); len(reqs) != 1 || reqs[0].path != "/v1/workspaces/ws_1/members" {
		t.Fatalf("unexpected requests: %+v", reqs)
	}
}
