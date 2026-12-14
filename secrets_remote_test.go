package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

// fakeSecretsAPI stands in for the Cadenya API: it records each request and
// answers with a canned status and body.
type fakeSecretsAPI struct {
	*httptest.Server
	mu       sync.Mutex
	requests []recordedRequest
	status   int
	response string
}

type recordedRequest struct {
	method, path string
	body         map[string]any
}

func newFakeSecretsAPI(t *testing.T, status int, response string) *fakeSecretsAPI {
	t.Helper()
	f := &fakeSecretsAPI{status: status, response: response}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.mu.Lock()
		f.requests = append(f.requests, recordedRequest{method: r.Method, path: r.URL.Path, body: body})
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(f.status)
		_, _ = io.WriteString(w, f.response)
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeSecretsAPI) recorded() []recordedRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]recordedRequest{}, f.requests...)
}

// runAPI runs the CLI against the fake API, capturing os.Stdout, where
// command output is printed.
func runAPI(t *testing.T, api *fakeSecretsAPI, args ...string) result {
	t.Helper()
	isolate(t)
	global := []string{"--base-url", api.URL, "--api-key", "sk_test", "--workspace-id", "ws_1"}
	var res result
	stdout := captureStdout(t, func() {
		res = run(t, append(global, args...)...)
	})
	res.stdout += stdout
	return res
}

// captureStdout returns what fn wrote to os.Stdout.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	saved := os.Stdout
	os.Stdout = w
	done := make(chan string)
	go func() {
		raw, _ := io.ReadAll(r)
		done <- string(raw)
	}()
	fn()
	os.Stdout = saved
	_ = w.Close()
	return <-done
}

const remoteSecretJSON = `{"metadata":{"id":"wsec_1","name":"CRM_TOKEN","createdAt":"2026-12-14T00:00:00Z"},"spec":{"remote":{"url":"https://secrets.example.com/crm"}}}`

func specOf(t *testing.T, req recordedRequest) string {
	t.Helper()
	raw, err := json.Marshal(req.body["spec"])
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestWorkspaceSecretCreateSendsRemoteURL(t *testing.T) {
	api := newFakeSecretsAPI(t, http.StatusOK, remoteSecretJSON)
	res := runAPI(t, api, "workspace-secrets", "create", "--name", "CRM_TOKEN", "--remote-url", "https://secrets.example.com/crm")
	if res.code != 0 {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	reqs := api.recorded()
	if len(reqs) != 1 || reqs[0].method != http.MethodPost || reqs[0].path != "/v1/workspaces/ws_1/workspace_secrets" {
		t.Fatalf("requests: %+v", reqs)
	}
	if got := specOf(t, reqs[0]); got != `{"remote":{"url":"https://secrets.example.com/crm"}}` {
		t.Fatalf("spec: %s", got)
	}
	if !strings.Contains(res.stdout, "remote") || !strings.Contains(res.stdout, "https://secrets.example.com/crm") {
		t.Fatalf("stdout: %s", res.stdout)
	}
}

func TestToolSetSecretCreateSendsRemoteURL(t *testing.T) {
	api := newFakeSecretsAPI(t, http.StatusOK, remoteSecretJSON)
	res := runAPI(t, api, "tool-sets", "secrets", "create", "ts_1", "--name", "API_KEY", "--remote-url", "https://secrets.example.com/api-key")
	if res.code != 0 {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	reqs := api.recorded()
	if len(reqs) != 1 || reqs[0].path != "/v1/workspaces/ws_1/tool_sets/ts_1/secrets" {
		t.Fatalf("requests: %+v", reqs)
	}
	if got := specOf(t, reqs[0]); got != `{"remote":{"url":"https://secrets.example.com/api-key"}}` {
		t.Fatalf("spec: %s", got)
	}
}

func TestWorkspaceSecretCreateBothSourcesSendsNothing(t *testing.T) {
	api := newFakeSecretsAPI(t, http.StatusOK, remoteSecretJSON)
	res := runAPI(t, api, "workspace-secrets", "create", "--name", "X", "--value", "v", "--remote-url", "https://h.example.com/p")
	if res.code != 2 || !strings.Contains(res.stderr, "--value and --remote-url cannot be used together") {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	if n := len(api.recorded()); n != 0 {
		t.Fatalf("%d requests sent", n)
	}
}

func TestWorkspaceSecretCreateRejectsHTTPBeforeSending(t *testing.T) {
	api := newFakeSecretsAPI(t, http.StatusOK, remoteSecretJSON)
	res := runAPI(t, api, "workspace-secrets", "create", "--name", "X", "--remote-url", "http://h.example.com/p")
	if res.code != 2 || !strings.Contains(res.stderr, `--remote-url: must use https, got "http"`) {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	if n := len(api.recorded()); n != 0 {
		t.Fatalf("%d requests sent", n)
	}
}

func TestWorkspaceSecretCreateDryRunShowsRemote(t *testing.T) {
	api := newFakeSecretsAPI(t, http.StatusOK, remoteSecretJSON)
	res := runAPI(t, api, "workspace-secrets", "create", "--name", "X", "--remote-url", "https://h.example.com/p", "--dry-run", "--display", "json")
	if res.code != 0 {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(res.stdout), &body); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, res.stdout)
	}
	spec, _ := json.Marshal(body["spec"])
	if string(spec) != `{"remote":{"url":"https://h.example.com/p"}}` {
		t.Fatalf("spec: %s", spec)
	}
	if n := len(api.recorded()); n != 0 {
		t.Fatalf("%d requests sent", n)
	}
}

func TestWorkspaceSecretUpdateSendsDerivedMask(t *testing.T) {
	api := newFakeSecretsAPI(t, http.StatusOK, remoteSecretJSON)
	res := runAPI(t, api, "workspace-secrets", "update", "wsec_1", "--name", "CRM", "--remote-url", "https://h.example.com/p")
	if res.code != 0 {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	reqs := api.recorded()
	if len(reqs) != 1 || reqs[0].path != "/v1/workspaces/ws_1/workspace_secrets/wsec_1" {
		t.Fatalf("requests: %+v", reqs)
	}
	if mask := reqs[0].body["updateMask"]; mask != "metadata.name,spec.remote.url" {
		t.Fatalf("updateMask: %v", mask)
	}
}

func TestWorkspaceSecretCreateShowsRemoteFieldViolation(t *testing.T) {
	api := newFakeSecretsAPI(t, http.StatusBadRequest, `{"code":3,"message":"validation failed","details":[{"@type":"type.googleapis.com/google.rpc.BadRequest","fieldViolations":[{"field":"spec.remote.url","description":"host is not a trusted endpoint"}]}]}`)
	res := runAPI(t, api, "workspace-secrets", "create", "--name", "X", "--remote-url", "https://h.example.com/p")
	if res.code == 0 {
		t.Fatal("want a failure")
	}
	if !strings.Contains(res.stderr, "spec.remote.url") || !strings.Contains(res.stderr, "host is not a trusted endpoint") {
		t.Fatalf("stderr: %s", res.stderr)
	}
}

func TestWorkspaceSecretListShowsSource(t *testing.T) {
	api := newFakeSecretsAPI(t, http.StatusOK, `{"items":[`+remoteSecretJSON+`,{"metadata":{"id":"wsec_2","name":"OPENAI","createdAt":"2026-12-10T00:00:00Z"},"spec":{}}]}`)
	res := runAPI(t, api, "workspace-secrets", "list")
	if res.code != 0 {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	lines := strings.Split(strings.TrimSpace(res.stdout), "\n")
	if len(lines) != 3 {
		t.Fatalf("stdout:\n%s", res.stdout)
	}
	if fields := strings.Fields(lines[0]); strings.Join(fields, " ") != "ID EXTERNAL ID NAME SOURCE REMOTE URL CREATED" {
		t.Fatalf("header: %s", lines[0])
	}
	if !strings.Contains(lines[1], "wsec_1") || !strings.Contains(lines[1], "remote") || !strings.Contains(lines[1], "https://secrets.example.com/crm") {
		t.Fatalf("remote row: %s", lines[1])
	}
	if !strings.Contains(lines[2], "wsec_2") || !strings.Contains(lines[2], "stored") || strings.Contains(lines[2], "https://") {
		t.Fatalf("stored row: %s", lines[2])
	}

	res = runAPI(t, api, "workspace-secrets", "list", "--display", "json")
	if res.code != 0 || !strings.Contains(res.stdout, `"url": "https://secrets.example.com/crm"`) {
		t.Fatalf("json: exit %d\n%s", res.code, res.stdout)
	}
}

func TestToolSetSecretRetrieveShowsSource(t *testing.T) {
	api := newFakeSecretsAPI(t, http.StatusOK, remoteSecretJSON)
	res := runAPI(t, api, "tool-sets", "secrets", "retrieve", "ts_1", "wsec_1", "--display", "extended")
	if res.code != 0 {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	for _, want := range []string{"SOURCE      | remote", "REMOTE URL  | https://secrets.example.com/crm"} {
		if !strings.Contains(res.stdout, want) {
			t.Fatalf("missing %q in:\n%s", want, res.stdout)
		}
	}
}

func TestToolSetInlineSecretAcceptsRemote(t *testing.T) {
	api := newFakeSecretsAPI(t, http.StatusOK, `{}`)
	res := runAPI(t, api, "tool-sets", "create", "--name", "CRM", "--adapter", "bare",
		"--secret", `{name: API_KEY, remote: {url: "https://h.example.com/p"}}`, "--strict", "--dry-run", "--display", "json")
	if res.code != 0 {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	if !strings.Contains(res.stdout, `"url": "https://h.example.com/p"`) {
		t.Fatalf("stdout:\n%s", res.stdout)
	}
}

func TestObjectiveInlineSecretAcceptsRemoteAndShorthand(t *testing.T) {
	api := newFakeSecretsAPI(t, http.StatusOK, `{}`)
	res := runAPI(t, api, "objectives", "create", "--agent-id", "agent_1",
		"--secret", `{name: CRM, remote: {url: "https://h.example.com/p"}}`,
		"--secret", "name=OPENAI,value=sk",
		"--strict", "--dry-run", "--display", "json")
	if res.code != 0 {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	for _, want := range []string{`"url": "https://h.example.com/p"`, `"name": "OPENAI"`, `"value": "sk"`} {
		if !strings.Contains(res.stdout, want) {
			t.Fatalf("missing %s in:\n%s", want, res.stdout)
		}
	}
}

func TestAccountsClearRemoteSecretCache(t *testing.T) {
	api := newFakeSecretsAPI(t, http.StatusOK, `{}`)
	res := runAPI(t, api, "accounts", "clear-remote-secret-cache")
	if res.code != 0 {
		t.Fatalf("exit %d: %s", res.code, res.stderr)
	}
	reqs := api.recorded()
	if len(reqs) != 1 || reqs[0].method != http.MethodPost || reqs[0].path != "/v1/account:clearRemoteSecretCache" {
		t.Fatalf("requests: %+v", reqs)
	}
}
