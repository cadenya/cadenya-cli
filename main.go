package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/urfave/cli/v3"
	"go.cadenya.com/cadenya-cli/internal/configaction"
	"go.cadenya.com/cadenya-cli/internal/configcommand"

	sdk "go.cadenya.com/cadenya-go"
)

// version is the binary release version. Release builds override it with
// -ldflags "-X main.version=<semver>" (goreleaser); this default is the
// generator's configured version and is what `go install` builds report.
// The trailing marker lets release-please bump it in the published repo.
var version = "1.18.0" // x-release-please-version

func main() {
	// SIGINT/SIGTERM cancel the command context so long-lived streams close
	// their connections cleanly instead of dying mid-read. The FIRST signal
	// cancels; stop() then restores default handling so a second Ctrl-C
	// terminates the process outright even if shutdown were to hang.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		stop()
	}()
	if len(os.Args) >= 3 && os.Args[1] == "config" && os.Args[2] == "github-action" {
		if len(os.Args) != 3 {
			fmt.Fprintln(os.Stderr, "error: github-action takes its inputs from INPUT_* environment variables")
			os.Exit(configcommand.ExitUsage)
		}
		err := configaction.Run(ctx, version, os.Getenv, os.Stdout, os.Stderr)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
		}
		if code := configcommand.ExitCode(err, ctx.Err() != nil); code != configcommand.ExitOK {
			os.Exit(code)
		}
		return
	}
	root := newRootCommand()
	if err := root.Run(ctx, os.Args); err != nil {
		// An interrupted command (Ctrl-C mid-stream) is not an API failure:
		// exit 130 (128+SIGINT) with no error line, the shell convention.
		if ctx.Err() != nil {
			os.Exit(130)
		}
		os.Exit(reportError(os.Stderr, err))
	}
}

func newRootCommand() *cli.Command {
	root := &cli.Command{
		Name:    "cadenya",
		Usage:   "Command-line interface for the Cadenya API",
		Version: version + " (api 1.0)",
		// Slice flags carry JSON documents; never split values on commas.
		DisableSliceFlagSeparator: true,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "display", Usage: "Output mode for ordinary commands (one of: json, yaml, table, extended); command-local --display overrides"},
			&cli.StringFlag{Name: "api-key", Sources: cli.EnvVars("CADENYA_API_KEY"), Usage: "API key (default: $CADENYA_API_KEY, then the stored login, then .cadenya/temporary.json)"},
			&cli.StringFlag{Name: "profile", Value: "default", Usage: "Stored-credentials profile"},
			&cli.StringFlag{Name: "base-url", Sources: cli.EnvVars("CADENYA_BASE_URL"), Usage: "API base URL"},
			&cli.BoolFlag{Name: "debug", Sources: cli.EnvVars("CADENYA_DEBUG"), Usage: "Dump every HTTP exchange (redacted credentials) to stderr"},
			&cli.StringFlag{Name: "workspace-id", Sources: cli.EnvVars("CADENYA_WORKSPACE_ID"), Usage: "Default workspace-id for commands that take one (default: $CADENYA_WORKSPACE_ID)"},
		},
		Commands: []*cli.Command{
			schemaCommand(),
			authCommand(),
			configCommand(),
			accountsCommand(),
			aPIKeysCommand(),
			workspaceAdminCommand(),
			profilesCommand(),
			withTemporaryWorkspaceCommands(workspacesCommand()),
			agentPoolsCommand(),
			agentsCommand(),
			aIProviderKeysCommand(),
			modelsCommand(),
			memoryLayersCommand(),
			objectivesCommand(),
			revisionsCommand(),
			toolSearchCommand(),
			tenantsCommand(),
			telemetryDestinationsCommand(),
			trustedEndpointsCommand(),
			toolSetsCommand(),
			uploadsCommand(),
			widgetSessionsCommand(),
			widgetsCommand(),
			workspaceSecretsCommand(),
		},
	}
	// Top-level alias ([lang.cli.aliases]), validated at generation.
	addAlias(root, "whoami", "profiles", "whoami")
	return root
}

// reportError prints a failed command's error and returns the process exit
// code. Temporary-workspace errors get their own guidance first: a claimed
// workspace's revoked key cleans up the local file and exits
// exitTemporaryWorkspaceClaimed.
func reportError(w io.Writer, err error) int {
	if code, handled := reportTemporaryWorkspaceError(w, err); handled {
		return code
	}
	fmt.Fprintln(w, "error:", err)
	// A structured API error often carries the actionable part (e.g.
	// field violations for "validation failed") in details — show it.
	var apiErr *sdk.APIError
	if errors.As(err, &apiErr) && len(apiErr.Details) > 0 {
		if pretty, jsonErr := json.MarshalIndent(apiErr.Details, "", "  "); jsonErr == nil {
			fmt.Fprintf(w, "details:\n%s\n", pretty)
		}
	}
	return configcommand.ExitCode(err, false)
}

func newClient(cmd *cli.Command) (*sdk.Client, error) {
	// Presence, not truthiness: an explicitly supplied flag is forwarded even
	// when blank so the SDK rejects it and never silently falls back to the
	// ambient environment value.
	opts := []sdk.Option{}
	if cmd.Root().IsSet("api-key") {
		opts = append(opts, sdk.WithAPIKey(cmd.Root().String("api-key")))
	}
	if cmd.Root().IsSet("base-url") {
		opts = append(opts, sdk.WithBaseURL(cmd.Root().String("base-url")))
	}
	if cmd.Root().Bool("debug") {
		opts = append(opts, sdk.WithDebugLog(os.Stderr))
	}
	if cmd.Root().IsSet("workspace-id") {
		opts = append(opts, sdk.WithWorkspaceID(cmd.Root().String("workspace-id")))
	}
	if !cmd.Root().IsSet("workspace-id") && os.Getenv("CADENYA_WORKSPACE_ID") == "" {
		if v := storedConfigValue(cmd, "workspace-id"); v != "" {
			opts = append(opts, sdk.WithWorkspaceID(v))
		}
	}
	// Stored-login fallback, after the --api-key flag and the environment.
	// An explicit source always wins.
	explicitKey := cmd.Root().IsSet("api-key") || os.Getenv("CADENYA_API_KEY") != ""
	prof := (*credProfile)(nil)
	if !explicitKey {
		prof = storedProfile(cmd)
	}
	if prof != nil {
		opts = append(opts, sdk.WithAPIKey(prof.Credential))
		// Exactly one authorized workspace: its id becomes the
		// default workspace-id, unless the flag, env, or a stored
		// `config set` default supplied one.
		if len(prof.Workspaces) == 1 && !workspaceIDConfigured(cmd) {
			opts = append(opts, sdk.WithWorkspaceID(prof.Workspaces[0].ID))
		}
	}
	// This directory's temporary workspace is the last resort. When an
	// account credential outranks it, say so: the user may expect the
	// temporary workspace.
	temporaryCredentialUsed = ""
	if tw := liveTemporaryWorkspace(cmd); tw != nil {
		if explicitKey || prof != nil {
			fmt.Fprintf(cmd.Root().ErrWriter, "warning: using %s; ignoring the temporary workspace %s in .cadenya/temporary.json.\n", credentialSource(cmd), tw.WorkspaceID)
		} else {
			temporaryCredentialUsed = tw.WorkspaceID
			opts = append(opts, sdk.WithAPIKey(tw.APIKey))
			// The temporary key reaches only its own workspace, so a stored
			// `config set` default never applies; the flag or env still does.
			if !cmd.Root().IsSet("workspace-id") && os.Getenv("CADENYA_WORKSPACE_ID") == "" {
				opts = append(opts, sdk.WithWorkspaceID(tw.WorkspaceID))
			}
			if !cmd.Root().IsSet("base-url") && tw.BaseURL != "" {
				opts = append(opts, sdk.WithBaseURL(tw.BaseURL))
			}
			return sdk.NewClient(opts...)
		}
	}
	if !explicitKey && prof == nil {
		msg := "missing credentials: pass --api-key, set CADENYA_API_KEY, or run `cadenya auth login`"
		if !inCI() {
			msg += "\n" + temporaryCreateHint
		}
		return nil, errors.New(msg)
	}
	return sdk.NewClient(opts...)
}

// temporaryCredential returns this directory's live temporary workspace when
// it is the credential in effect: no --api-key, no $CADENYA_API_KEY and no
// stored login. MIRRORS newClient.
func temporaryCredential(cmd *cli.Command) *temporaryWorkspace {
	if cmd.Root().IsSet("api-key") || os.Getenv("CADENYA_API_KEY") != "" || storedProfile(cmd) != nil {
		return nil
	}
	return liveTemporaryWorkspace(cmd)
}

// workspaceIDConfigured reports a workspace-id from the flag, the
// environment or a stored `config set` default.
func workspaceIDConfigured(cmd *cli.Command) bool {
	return cmd.Root().IsSet("workspace-id") || os.Getenv("CADENYA_WORKSPACE_ID") != "" || storedConfigValue(cmd, "workspace-id") != ""
}
