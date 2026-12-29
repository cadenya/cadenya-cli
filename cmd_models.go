package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"

	commands "go.cadenya.com/cadenya-cli/internal/commands"
)

func modelsCommand() *cli.Command {
	return &cli.Command{
		Name:                      "models",
		DisableSliceFlagSeparator: true,
		Commands: []*cli.Command{
			{
				Name:                      "create",
				DisableSliceFlagSeparator: true,
				Usage:                     "Create a model",
				ArgsUsage:                 "<ai-provider-key-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "metadata", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "name", Usage: "Required. Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\")."},
					&cli.StringFlag{Name: "external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system)."},
					&cli.StringSliceFlag{Name: "label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document)."},
					&cli.StringFlag{Name: "spec", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "type", Usage: "Defaults to TYPE_LLM. Only language models can run agent variations. One of: llm, decision."},
					&cli.StringFlag{Name: "provider", Usage: "Required. The model provider (e.g., \"anthropic\", \"openai\", \"google\")."},
					&cli.StringFlag{Name: "family", Usage: "Required. The model family (e.g., \"claude-sonnet-4.6\", \"gpt-5.4\", \"gemini-2.5-flash\")."},
					&cli.Int32Flag{Name: "max-input-tokens", Usage: "Required. Maximum input tokens. Required for LLMs, zero if unknown for decision models."},
					&cli.Int32Flag{Name: "max-output-tokens", Usage: "Required. Maximum output tokens. Required for LLMs, zero if unused for decision models."},
					&cli.StringFlag{Name: "input-price-per-million-tokens", Usage: "Required. Cost per million input tokens in cents (e.g., 300 = $3.00). On reads this is the effective price: the catalog price unless Model.pricing_override replaces it.…."},
					&cli.StringFlag{Name: "output-price-per-million-tokens", Usage: "Required. Cost per million output tokens in cents (e.g., 1500 = $15.00). Effective price on reads, see input_price_per_million_tokens."},
					&cli.StringFlag{Name: "cached-input-price-per-million-tokens", Usage: "Cost per million input tokens served from the provider's prompt cache, in cents (e.g., 30 = $0.30). Cached tokens are a subset of the input tokens and are…."},
					&cli.StringSliceFlag{Name: "capability", Usage: "Required. The inference knobs this model supports. Catalog data; drives which ModelConfig fields a variation on this model may set. Reasoning support (and its mode)…. One YAML/JSON document per occurrence (literal, @path, or -)."},
					&cli.StringFlag{Name: "provider-model-id", Usage: "Required. The identifier the provider expects in inference requests, exactly as the provider spells it: an OpenAI model name, a Vertex publisher model resource, a…."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<ai-provider-key-id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<ai-provider-key-id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					_stdinInputs := []string{cmd.String("file"), cmd.String("metadata"), cmd.String("name"), cmd.String("external-id"), cmd.String("spec"), cmd.String("provider"), cmd.String("family"), cmd.String("input-price-per-million-tokens"), cmd.String("output-price-per-million-tokens"), cmd.String("cached-input-price-per-million-tokens"), cmd.String("provider-model-id")}
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("capability")...)
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // ai-provider-key-id
					var converted commands.ModelsCreateConversion
					if err := commands.ConvertModelsCreate(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Models().Create(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "list",
				DisableSliceFlagSeparator: true,
				Usage:                     "List models",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.Int32Flag{Name: "limit", Usage: "Maximum number of results to return"},
					&cli.StringFlag{Name: "cursor", Usage: "Pagination cursor from previous response"},
					&cli.StringFlag{Name: "prefix", Usage: "Filter by a prefix of the model's display name, external id, or id (case-insensitive). A model's external id is the form used in modelConfig.modelId, so a…"},
					&cli.StringFlag{Name: "query", Usage: "Free-form search query"},
					&cli.StringFlag{Name: "type", Usage: "Filter by provider operation. Omit to include both types. (one of: TYPE_UNSPECIFIED, TYPE_LLM, TYPE_DECISION)"},
					&cli.StringFlag{Name: "state", Usage: "Filter by model state (one of: STATE_UNSPECIFIED, STATE_ENABLED, STATE_DISABLED)"},
					&cli.StringFlag{Name: "ai-provider-key-id", Usage: "Filter to models provisioned on a specific AI provider key. Accepts the key's id or an \"external_id:\"-prefixed slug."},
					&cli.BoolFlag{Name: "is-assigned", Usage: "Filter models to only ones assigned to an active agent variation/agent. Draft agents count as assigned; archived agents do not. Assignment does not imply…"},
					&cli.StringFlag{Name: "labels", Usage: "Filters by metadata labels. Comma-separated key=value pairs, e.g. \"env=prod,team=ai\". A resource matches only if every pair matches exactly (AND semantics)."},
					&cli.StringFlag{Name: "sort-order", Usage: "Sort order for results (asc or desc by creation time)"},
					&cli.BoolFlag{Name: "include-info", Usage: "When true, populate each item's info (e.g. the AI provider), at the cost of extra lookups."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 0 {
						return cli.Exit(fmt.Sprintf("unexpected positional arguments: %v", cmd.Args().Slice()), 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}, {header: "PROVIDER", path: []string{"spec", "provider"}}, {header: "FAMILY", path: []string{"spec", "family"}}}
					if cmd.IsSet("type") && !isOneOf(cmd.String("type"), []string{"TYPE_UNSPECIFIED", "TYPE_LLM", "TYPE_DECISION"}) {
						return cli.Exit(fmt.Sprintf("--type: invalid value %q (valid: TYPE_UNSPECIFIED, TYPE_LLM, TYPE_DECISION)", cmd.String("type")), 2)
					}
					if cmd.IsSet("state") && !isOneOf(cmd.String("state"), []string{"STATE_UNSPECIFIED", "STATE_ENABLED", "STATE_DISABLED"}) {
						return cli.Exit(fmt.Sprintf("--state: invalid value %q (valid: STATE_UNSPECIFIED, STATE_ENABLED, STATE_DISABLED)", cmd.String("state")), 2)
					}
					var converted commands.ModelsListConversion
					if err := commands.ConvertModelsList(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					page, err := client.Models().List(ctx, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, true, map[string]any{"items": page.Items, "nextCursor": page.NextCursor})
				},
			},
			{
				Name:                      "retrieve",
				DisableSliceFlagSeparator: true,
				Usage:                     "Get a model by ID",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					pos0 := cmd.Args().Get(0) // id
					var converted commands.ModelsRetrieveConversion
					if err := commands.ConvertModelsRetrieve(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Models().Retrieve(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "update",
				DisableSliceFlagSeparator: true,
				Usage:                     "Update a model",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringFlag{Name: "metadata", Usage: "YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "name", Usage: "Human-readable name for the resource (e.g., \"Customer Support Agent\", \"Email Tool\")."},
					&cli.StringFlag{Name: "external-id", Usage: "External ID for the resource (e.g., a workflow ID from an external system)."},
					&cli.StringSliceFlag{Name: "label", Usage: "Key-value pairs for categorization and filtering. Values are 0-63 alphanumeric characters with \"-\", \"_\", or \".\" allowed between; keys follow the same shape and…. KEY=VALUE (repeatable; or a document)."},
					&cli.StringFlag{Name: "spec", Usage: "When any spec.* path is masked, send the complete spec (current values plus edits); it is validated as a whole. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "type", Usage: "Defaults to TYPE_LLM. Only language models can run agent variations. One of: llm, decision."},
					&cli.StringFlag{Name: "provider", Usage: "The model provider (e.g., \"anthropic\", \"openai\", \"google\")."},
					&cli.StringFlag{Name: "family", Usage: "The model family (e.g., \"claude-sonnet-4.6\", \"gpt-5.4\", \"gemini-2.5-flash\")."},
					&cli.Int32Flag{Name: "max-input-tokens", Usage: "Maximum input tokens. Required for LLMs, zero if unknown for decision models."},
					&cli.Int32Flag{Name: "max-output-tokens", Usage: "Maximum output tokens. Required for LLMs, zero if unused for decision models."},
					&cli.StringFlag{Name: "input-price-per-million-tokens", Usage: "Cost per million input tokens in cents (e.g., 300 = $3.00). On reads this is the effective price: the catalog price unless Model.pricing_override replaces it.…."},
					&cli.StringFlag{Name: "output-price-per-million-tokens", Usage: "Cost per million output tokens in cents (e.g., 1500 = $15.00). Effective price on reads, see input_price_per_million_tokens."},
					&cli.StringFlag{Name: "cached-input-price-per-million-tokens", Usage: "Cost per million input tokens served from the provider's prompt cache, in cents (e.g., 30 = $0.30). Cached tokens are a subset of the input tokens and are…."},
					&cli.StringSliceFlag{Name: "capability", Usage: "The inference knobs this model supports. Catalog data; drives which ModelConfig fields a variation on this model may set. Reasoning support (and its mode)…. One YAML/JSON document per occurrence (literal, @path, or -)."},
					&cli.StringFlag{Name: "provider-model-id", Usage: "The identifier the provider expects in inference requests, exactly as the provider spells it: an OpenAI model name, a Vertex publisher model resource, a…."},
					&cli.StringFlag{Name: "pricing-override", Usage: "Customer price overrides, applied per masked path. YAML/JSON document (literal, @path, or - for stdin).", TakesFile: true},
					&cli.StringFlag{Name: "pricing-override-input-price-per-million-tokens", Usage: "Override for input token price, in cents per million tokens."},
					&cli.StringFlag{Name: "pricing-override-output-price-per-million-tokens", Usage: "Override for output token price, in cents per million tokens."},
					&cli.StringFlag{Name: "pricing-override-cached-input-price-per-million-tokens", Usage: "Override for cached input token price, in cents per million tokens."},
					&cli.StringFlag{Name: "update-mask", Usage: "Fields to update. Required; leaf paths only."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					_stdinInputs := []string{cmd.String("file"), cmd.String("metadata"), cmd.String("name"), cmd.String("external-id"), cmd.String("spec"), cmd.String("provider"), cmd.String("family"), cmd.String("input-price-per-million-tokens"), cmd.String("output-price-per-million-tokens"), cmd.String("cached-input-price-per-million-tokens"), cmd.String("provider-model-id"), cmd.String("pricing-override"), cmd.String("pricing-override-input-price-per-million-tokens"), cmd.String("pricing-override-output-price-per-million-tokens"), cmd.String("pricing-override-cached-input-price-per-million-tokens"), cmd.String("update-mask")}
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("label")...)
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("capability")...)
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					pos0 := cmd.Args().Get(0) // id
					var converted commands.ModelsUpdateConversion
					if err := commands.ConvertModelsUpdate(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Models().Update(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "disable",
				DisableSliceFlagSeparator: true,
				Usage:                     "Disable a model",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					pos0 := cmd.Args().Get(0) // id
					var converted commands.ModelsDisableConversion
					if err := commands.ConvertModelsDisable(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Models().Disable(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "enable",
				DisableSliceFlagSeparator: true,
				Usage:                     "Enable a model",
				ArgsUsage:                 "<id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return cli.Exit(fmt.Sprintf("expected exactly 1 positional argument(s) (<id>), got %d", cmd.Args().Len()), 2)
					}
					if strings.TrimSpace(cmd.Args().Get(0)) == "" {
						return cli.Exit("<id> must not be empty", 2)
					}
					_display := displayMode(cmd, "table")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					_columns := []displayColumn{{header: "ID", path: []string{"metadata", "id"}}, {header: "EXTERNAL ID", path: []string{"metadata", "externalId"}}, {header: "NAME", path: []string{"metadata", "name"}}, {header: "CREATED", path: []string{"metadata", "createdAt"}}, {header: "STATE", path: []string{"state"}}}
					pos0 := cmd.Args().Get(0) // id
					var converted commands.ModelsEnableConversion
					if err := commands.ConvertModelsEnable(cmd, &converted); err != nil {
						return err
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					out, err := client.Models().Enable(ctx, pos0, &converted.Params)
					if err != nil {
						return err
					}
					return renderDisplay(_display, _columns, false, out)
				},
			},
			{
				Name:                      "swap-on-variations",
				DisableSliceFlagSeparator: true,
				Usage:                     "Swap models on agent variations",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "display", Usage: "Output mode (one of: json, yaml, table, extended)"},
					&cli.StringFlag{Name: "workspace-id", Usage: "Workspace ID."},
					&cli.StringSliceFlag{Name: "model-swap", Usage: "The swaps to perform. key=value,... over current-model-id, next-model-id, disable-current-after-swap (repeatable; or a document)."},
					&cli.StringFlag{Name: "file", Aliases: []string{"f"}, TakesFile: true, Usage: "Whole request body from a YAML/JSON file (or - for stdin); other flags override its values"},
					&cli.BoolFlag{Name: "dry-run", Usage: "Print the assembled request body (YAML; JSON with --display json) and exit without calling the API"},
					&cli.BoolFlag{Name: "strict", Usage: "Reject fields the request does not accept in --file and document inputs instead of dropping them with a warning"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 0 {
						return cli.Exit(fmt.Sprintf("unexpected positional arguments: %v", cmd.Args().Slice()), 2)
					}
					_display := displayMode(cmd, "json")
					if !isOneOf(_display, []string{"json", "yaml", "table", "extended"}) {
						return cli.Exit(fmt.Sprintf("--display: invalid value %q (valid: json, yaml, table, extended)", _display), 2)
					}
					if _display != "json" && _display != "yaml" && !cmd.Bool("dry-run") {
						return cli.Exit("this command has no displayable response; use --display json", 2)
					}
					_stdinInputs := []string{cmd.String("file")}
					_stdinInputs = append(_stdinInputs, cmd.StringSlice("model-swap")...)
					if err := stdinBudget(_stdinInputs); err != nil {
						return cli.Exit(err.Error(), 2)
					}
					var converted commands.ModelsSwapOnVariationsConversion
					if err := commands.ConvertModelsSwapOnVariations(cmd, &converted); err != nil {
						return err
					}
					if cmd.Bool("dry-run") {
						return printDocument(_display, converted.Body)
					}
					client, err := newClient(cmd)
					if err != nil {
						return err
					}
					return client.Models().SwapOnVariations(ctx, &converted.Params)
				},
			},
		},
	}
}
