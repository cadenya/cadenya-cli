package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func episodicKeyOf(t *testing.T, r recordedRequest) string {
	t.Helper()
	var spec struct{ EpisodicMemoryKey string }
	if err := json.Unmarshal([]byte(specOf(t, r)), &spec); err != nil {
		t.Fatal(err)
	}
	return spec.EpisodicMemoryKey
}

func TestSchedulesCreateSendsEpisodicMemoryKey(t *testing.T) {
	api := newFakeSecretsAPI(t, 200, scheduleJSON)
	res := runAPI(t, api, "agents", "schedules", "create", "agent_1", "--name", "Digest",
		"--schedule-timezone", "UTC", "--episodic-memory-key", "digest")
	if res.code != 0 {
		t.Fatalf("create failed: %s", res.stderr)
	}
	reqs := api.recorded()
	if len(reqs) != 1 {
		t.Fatalf("got %d requests, want 1", len(reqs))
	}
	if got := episodicKeyOf(t, reqs[0]); got != "digest" {
		t.Fatalf("episodicMemoryKey = %q, want digest", got)
	}
}

func TestSchedulesUpdateMasksOnlyTheEpisodicMemoryKey(t *testing.T) {
	api := newFakeSecretsAPI(t, 200, scheduleJSON)
	res := runAPI(t, api, "agents", "schedules", "update", "agent_1", "as_1", "--episodic-memory-key", "digest")
	if res.code != 0 {
		t.Fatalf("update failed: %s", res.stderr)
	}
	reqs := api.recorded()
	if len(reqs) != 1 {
		t.Fatalf("got %d requests, want 1", len(reqs))
	}
	if got := episodicKeyOf(t, reqs[0]); got != "digest" {
		t.Fatalf("episodicMemoryKey = %q, want digest", got)
	}
	if mask, _ := reqs[0].body["updateMask"].(string); mask != "spec.episodicMemoryKey" {
		t.Fatalf("update mask = %q", mask)
	}
}

// The API refuses a proposal whose remote URL differs from the live secret's,
// so renaming a remote secret has to carry the URL it already has.
func TestRevisionsCreateSendsASecretsRemoteURL(t *testing.T) {
	for _, tc := range []struct {
		name, arm string
		args      []string
	}{
		{"workspace secret flags", "workspaceSecret", []string{"--snapshot", "workspace-secret",
			"--workspace-secret-name", "KEY", "--workspace-secret-remote-url", "https://auth.example.com/key"}},
		{"tool set secret flags", "toolSetSecret", []string{"--snapshot", "tool-set-secret",
			"--tool-set-secret-name", "KEY", "--tool-set-secret-remote-url", "https://auth.example.com/key"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := newFakeSecretsAPI(t, 200, `{"metadata":{"id":"rev_1"}}`)
			res := runAPI(t, api, append([]string{"revisions", "create", "--resource-id", "sec_1"}, tc.args...)...)
			if res.code != 0 {
				t.Fatalf("create failed: %s", res.stderr)
			}
			raw, _ := json.Marshal(api.recorded()[0].body["snapshot"])
			if !strings.Contains(string(raw), `"remote":{"url":"https://auth.example.com/key"}`) || !strings.Contains(string(raw), tc.arm) {
				t.Fatalf("snapshot = %s", raw)
			}
		})
	}
}

func TestRevisionsCreateAcceptsARemoteInlineSecret(t *testing.T) {
	api := newFakeSecretsAPI(t, 200, `{"metadata":{"id":"rev_1"}}`)
	res := runAPI(t, api, "revisions", "create", "--resource-id", "ts_1", "--snapshot", "tool-set", "--tool-set-name", "Petstore", "--tool-set-adapter", "bare",
		"--tool-set-inline-secret", `{"name":"KEY","remote":{"url":"https://auth.example.com/key"}}`,
		"--tool-set-inline-secret", "OTHER=")
	if res.code != 0 {
		t.Fatalf("create failed: %s", res.stderr)
	}
	raw, _ := json.Marshal(api.recorded()[0].body["snapshot"])
	if !strings.Contains(string(raw), `"remote":{"url":"https://auth.example.com/key"}`) {
		t.Fatalf("snapshot = %s", raw)
	}
}
