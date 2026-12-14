package commands

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"

	cli "github.com/urfave/cli/v3"
)

// secretCommandFlags are the inputs the workspace secret create and update
// commands declare.
func secretCommandFlags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{Name: "workspace-id"},
		&cli.StringFlag{Name: "metadata"},
		&cli.StringFlag{Name: "name"},
		&cli.StringFlag{Name: "external-id"},
		&cli.StringSliceFlag{Name: "label"},
		&cli.StringFlag{Name: "spec"},
		&cli.StringFlag{Name: "value"},
		&cli.StringFlag{Name: "remote"},
		&cli.StringFlag{Name: "remote-url"},
		&cli.StringFlag{Name: "update-mask"},
		&cli.StringFlag{Name: "file", Aliases: []string{"f"}},
		&cli.BoolFlag{Name: "strict"},
	}
}

// converted is what a converter produced: the request body, the SDK params
// it decoded into (as JSON), and what it wrote to stderr.
type converted struct {
	body   map[string]any
	params string
	stderr string
}

// convertSecret runs a workspace secret converter over args.
func convertSecret(t *testing.T, create bool, args ...string) (converted, error) {
	t.Helper()
	var out converted
	cmd := &cli.Command{
		Name:           "secret",
		Flags:          secretCommandFlags(),
		ExitErrHandler: func(context.Context, *cli.Command, error) {},
		Action: func(_ context.Context, cmd *cli.Command) error {
			var params any
			if create {
				var c WorkspaceSecretsCreateConversion
				if err := ConvertWorkspaceSecretsCreate(cmd, &c); err != nil {
					return err
				}
				out.body, params = c.Body.(map[string]any), c.Params
			} else {
				var c WorkspaceSecretsUpdateConversion
				if err := ConvertWorkspaceSecretsUpdate(cmd, &c); err != nil {
					return err
				}
				out.body, params = c.Body.(map[string]any), c.Params
			}
			raw, err := json.Marshal(params)
			if err != nil {
				return err
			}
			out.params = string(raw)
			return nil
		},
	}
	var err error
	out.stderr = captureStderr(t, func() {
		err = cmd.Run(context.Background(), append([]string{"secret"}, args...))
	})
	return out, err
}

// captureStderr returns what fn wrote to os.Stderr, where the body builder
// prints its warnings.
func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	saved := os.Stderr
	os.Stderr = w
	done := make(chan string)
	go func() {
		raw, _ := io.ReadAll(r)
		done <- string(raw)
	}()
	fn()
	os.Stderr = saved
	_ = w.Close()
	return <-done
}

// wantUsageError checks for an exit-2 usage error containing want.
func wantUsageError(t *testing.T, err error, want string) {
	t.Helper()
	exit, ok := err.(cli.ExitCoder)
	if !ok || exit.ExitCode() != 2 {
		t.Fatalf("want a usage error (exit 2), got %v", err)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("error %q does not contain %q", err.Error(), want)
	}
}

func TestSecretSourceFlagsAreExclusive(t *testing.T) {
	_, err := convertSecret(t, true, "--name", "X", "--value", "v", "--remote-url", "https://h.example.com/p")
	wantUsageError(t, err, "--value and --remote-url cannot be used together")
}

func TestSecretSourceRequiredOnCreate(t *testing.T) {
	_, err := convertSecret(t, true, "--name", "X")
	wantUsageError(t, err, "one of --value or --remote-url is required")
}

func TestSecretCreateSendsRemoteURL(t *testing.T) {
	out, err := convertSecret(t, true, "--name", "CRM_TOKEN", "--remote-url", "https://secrets.example.com/crm")
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, out.body["spec"]); got != `{"remote":{"url":"https://secrets.example.com/crm"}}` {
		t.Fatalf("spec: %s", got)
	}
	if !strings.Contains(out.params, `"remote":{"url":"https://secrets.example.com/crm"}`) {
		t.Fatalf("the SDK params dropped the remote source: %s", out.params)
	}
}

func TestSecretSourceOptionalOnUpdate(t *testing.T) {
	out, err := convertSecret(t, false, "--name", "Y")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := out.body["spec"]; ok {
		t.Fatalf("spec must be absent: %s", mustJSON(t, out.body))
	}
	if out.body["updateMask"] != "metadata.name" {
		t.Fatalf("updateMask: %v", out.body["updateMask"])
	}
}

func TestSecretUpdateSwitchesToRemote(t *testing.T) {
	out, err := convertSecret(t, false, "--remote-url", "https://h.example.com/p")
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, out.body["spec"]); got != `{"remote":{"url":"https://h.example.com/p"}}` {
		t.Fatalf("spec: %s", got)
	}
	if out.body["updateMask"] != "spec.remote.url" {
		t.Fatalf("updateMask: %v", out.body["updateMask"])
	}
}

func TestSecretUpdateSwitchesToValue(t *testing.T) {
	out, err := convertSecret(t, false, "--value", "s3cret")
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, out.body["spec"]); got != `{"value":"s3cret"}` {
		t.Fatalf("spec: %s", got)
	}
	if out.body["updateMask"] != "spec.value" {
		t.Fatalf("updateMask: %v", out.body["updateMask"])
	}
}

func TestSecretSourceFlagReplacesDocumentField(t *testing.T) {
	saved := tempDoc(t, "metadata:\n  name: CRM_TOKEN\nspec:\n  remote:\n    url: https://h.example.com/p\n")
	out, err := convertSecret(t, false, "-f", saved, "--value", "v")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.stderr, "warning: --value replaces spec.remote from --file") {
		t.Fatalf("stderr: %q", out.stderr)
	}
	if got := mustJSON(t, out.body["spec"]); got != `{"value":"v"}` {
		t.Fatalf("spec: %s", got)
	}
	if mask, _ := out.body["updateMask"].(string); strings.Contains(mask, "spec.remote") {
		t.Fatalf("updateMask still names the replaced source: %s", mask)
	}
}

func TestSecretSourceRemoteFlagReplacesSpecValue(t *testing.T) {
	out, err := convertSecret(t, false, "--spec", `{"value": "old"}`, "--remote-url", "https://h.example.com/p")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.stderr, "warning: --remote-url replaces spec.value from --spec") {
		t.Fatalf("stderr: %q", out.stderr)
	}
	if out.body["updateMask"] != "spec.remote.url" {
		t.Fatalf("updateMask: %v", out.body["updateMask"])
	}
}

func TestSecretSourceDocumentsConflict(t *testing.T) {
	saved := tempDoc(t, "metadata:\n  name: X\nspec:\n  value: v\n")
	_, err := convertSecret(t, true, "-f", saved, "--spec", `{"remote": {"url": "https://h.example.com/p"}}`)
	wantUsageError(t, err, "spec.value (from --file) and spec.remote (from --spec) cannot be used together")
}

func TestSecretSourceDocumentURLNamesItsInput(t *testing.T) {
	_, err := convertSecret(t, true, "--name", "X", "--spec", `{"remote": {"url": "http://h.example.com/p"}}`)
	wantUsageError(t, err, `--spec: spec.remote.url: must use https, got "http"`)
}

func TestSecretSourceRemoteDocumentFlag(t *testing.T) {
	out, err := convertSecret(t, true, "--name", "X", "--remote", `{"url": "https://h.example.com/p"}`)
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, out.body["spec"]); got != `{"remote":{"url":"https://h.example.com/p"}}` {
		t.Fatalf("spec: %s", got)
	}
}

func TestValidateRemoteURLRejectsHTTP(t *testing.T) {
	err := validateRemoteURL("--remote-url", "http://h.example.com/p")
	if err == nil || err.Error() != `--remote-url: must use https, got "http"` {
		t.Fatalf("got %v", err)
	}
}

func TestValidateRemoteURLRejectsUserInfo(t *testing.T) {
	err := validateRemoteURL("--remote-url", "https://u:p@h.example.com/p")
	if err == nil || !strings.Contains(err.Error(), "must not contain a user name or password") {
		t.Fatalf("got %v", err)
	}
}

func TestValidateRemoteURLRejectsFragment(t *testing.T) {
	for _, raw := range []string{"https://h.example.com/p#x", "https://h.example.com/p#"} {
		err := validateRemoteURL("--remote-url", raw)
		if err == nil || !strings.Contains(err.Error(), "must not contain a fragment") {
			t.Fatalf("%s: got %v", raw, err)
		}
	}
}

func TestValidateRemoteURLRejectsTemplate(t *testing.T) {
	for _, raw := range []string{"https://h.example.com/{{ secrets.A }}", "https://h.example.com/{% if x %}", "https://h.example.com/${A}"} {
		err := validateRemoteURL("--remote-url", raw)
		if err == nil || !strings.Contains(err.Error(), "must not contain a template") {
			t.Fatalf("%s: got %v", raw, err)
		}
	}
}

func TestValidateRemoteURLRequiresHost(t *testing.T) {
	err := validateRemoteURL("--remote-url", "https:///p")
	if err == nil || !strings.Contains(err.Error(), "must include a host") {
		t.Fatalf("got %v", err)
	}
}

func TestValidateRemoteURLRejectsLongURL(t *testing.T) {
	raw := "https://h.example.com/" + strings.Repeat("a", maxRemoteURLLength)
	err := validateRemoteURL("--remote-url", raw)
	if err == nil || !strings.Contains(err.Error(), "must be at most 2048 characters") {
		t.Fatalf("got %v", err)
	}
}

func TestValidateRemoteURLAcceptsHTTPSWithQuery(t *testing.T) {
	if err := validateRemoteURL("--remote-url", "https://h.example.com:8443/cadenya/secret?name=crm"); err != nil {
		t.Fatal(err)
	}
}

func TestUnsetForgetsPathsBeneath(t *testing.T) {
	b := newBodyBuilder()
	if err := b.merge("spec", []string{"spec"}, map[string]any{"remote": map[string]any{"url": "u"}, "value": "v"}); err != nil {
		t.Fatal(err)
	}
	b.unset([]string{"spec", "remote"})
	if got := mustJSON(t, b.body); got != `{"spec":{"value":"v"}}` {
		t.Fatalf("body: %s", got)
	}
	if got := b.updateMask("updateMask"); got != "spec.value" {
		t.Fatalf("mask: %s", got)
	}
}
