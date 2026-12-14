package commands

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"unicode/utf8"

	cli "github.com/urfave/cli/v3"
)

// maxRemoteURLLength matches the API's limit on spec.remote.url.
const maxRemoteURLLength = 2048

// checkSecretSource enforces that a workspace or tool set secret has one
// source: a stored value or a remote URL. A flag for one source replaces the
// other source when that came from a document (-f or --spec), with a warning,
// so a body saved from a read can be sent back with a new source. Create
// requires a source; update may leave it unchanged. Any remote URL is checked
// against the API's static rules before a request is sent.
func checkSecretSource(b *bodyBuilder, cmd *cli.Command, create bool) error {
	valueFlag := cmd.IsSet("value")
	remoteFlag := ""
	switch {
	case cmd.IsSet("remote-url"):
		remoteFlag = "--remote-url"
	case cmd.IsSet("remote"):
		remoteFlag = "--remote"
	}
	if valueFlag && remoteFlag != "" {
		return fmt.Errorf("--value and %s cannot be used together: a secret either stores a value or is fetched from a URL", remoteFlag)
	}
	valuePath := []string{"spec", "value"}
	remotePath := []string{"spec", "remote"}
	_, hasValue := b.lookup(valuePath)
	_, hasRemote := b.lookup(remotePath)
	switch {
	case valueFlag && hasRemote:
		fmt.Fprintf(os.Stderr, "warning: --value replaces spec.remote from %s\n", b.sourceOf(remotePath))
		b.unset(remotePath)
		hasRemote = false
	case remoteFlag != "" && hasValue:
		fmt.Fprintf(os.Stderr, "warning: %s replaces spec.value from %s\n", remoteFlag, b.sourceOf(valuePath))
		b.unset(valuePath)
		hasValue = false
	case hasValue && hasRemote:
		return fmt.Errorf("spec.value (from %s) and spec.remote (from %s) cannot be used together",
			b.sourceOf(valuePath), b.sourceOf(remotePath))
	}
	if create && !hasValue && !hasRemote {
		return fmt.Errorf("one of --value or --remote-url is required")
	}
	urlPath := []string{"spec", "remote", "url"}
	raw, ok := b.lookup(urlPath)
	if !ok {
		return nil
	}
	label := "--remote-url"
	if source := b.sourceOf(urlPath); source != "--remote-url" {
		label = source + ": spec.remote.url"
	}
	s, isString := raw.(string)
	if !isString {
		return fmt.Errorf("%s: must be a string", label)
	}
	return validateRemoteURL(label, s)
}

// validateRemoteURL mirrors the API's static URL rules so mistakes fail
// before a request is sent. Reachability and the trusted-endpoints
// allowlist are left to the server, which checks them on write and on every
// fetch.
func validateRemoteURL(label, raw string) error {
	if utf8.RuneCountInString(raw) > maxRemoteURLLength {
		return fmt.Errorf("%s: must be at most %d characters", label, maxRemoteURLLength)
	}
	if strings.Contains(raw, "{{") || strings.Contains(raw, "{%") || strings.Contains(raw, "${") {
		return fmt.Errorf("%s: must not contain a template; the URL is used exactly as written", label)
	}
	u, err := url.Parse(raw)
	switch {
	case err != nil:
		return fmt.Errorf("%s: not a valid URL: %v", label, err)
	case u.Scheme != "https":
		return fmt.Errorf("%s: must use https, got %q", label, u.Scheme)
	case u.Host == "":
		return fmt.Errorf("%s: must include a host", label)
	case u.User != nil:
		return fmt.Errorf("%s: must not contain a user name or password", label)
	case u.Fragment != "" || strings.Contains(raw, "#"):
		return fmt.Errorf("%s: must not contain a fragment (#…)", label)
	}
	return nil
}
