# cadenya CLI reference

Request bodies are built from typed flags; any subtree also takes a YAML/JSON document (`@file`, `-` for stdin, or a literal; at most ONE input per invocation may read stdin) and `-f <doc>` supplies the whole body. Document flags are listed under `schema <command>`. See README.md for usage patterns.

## cadenya accounts

Retrieves the current account for the token accessing the API

```sh
cadenya accounts retrieve
```
Clears cached remote secret values for the account

```sh
cadenya accounts clear-remote-secret-cache
```
Rotates the challenge token for the account

```sh
cadenya accounts rotate-challenge-token
```
Rotates the webhook signing key for the account

```sh
cadenya accounts rotate-webhook-signing-key
```

## cadenya api-keys

List API keys

```sh
cadenya api-keys list [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--prefix <value>] [--query <value>] [--labels <value>] [--sort-order <value>] [--include-info[=true|false]]
```
Create a new API key

```sh
cadenya api-keys create --name <value> [--external-id <value>] [--label KEY=VALUE]... [--description <value>] [--permission <value>]... --all-workspaces[=true|false] --workspace-assignment k=v,...|<doc>... [-f <doc>] [--dry-run]
```
Get an API key by ID

```sh
cadenya api-keys retrieve <id>
```
Delete an API key

```sh
cadenya api-keys delete <id>
```
Update an API key

```sh
cadenya api-keys update <id> [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--description <value>] [--permission <value>]... [--all-workspaces[=true|false]] [--workspace-assignment k=v,...|<doc>]... [--update-mask <value>] [-f <doc>] [--dry-run]
```
Assign a workspace to an API key

```sh
cadenya api-keys add-workspace <id> --workspace-id <value> [-f <doc>] [--dry-run]
```
Disable an API key

```sh
cadenya api-keys disable <id>
```
Enable an API key

```sh
cadenya api-keys enable <id>
```
Remove a workspace from an API key

```sh
cadenya api-keys remove-workspace <id> --workspace-id <value> [-f <doc>] [--dry-run]
```
Reveal an API key's token

```sh
cadenya api-keys reveal <id>
```
Rotate an API key

```sh
cadenya api-keys rotate <id>
```

## cadenya workspace-admin

Search account profiles

```sh
cadenya workspace-admin list-profiles [--limit <value>] [--cursor <value>] [--query <value>] [--labels <value>]
```
List all workspaces in the account

```sh
cadenya workspace-admin list-account [--limit <value>] [--cursor <value>] [--include-archived[=true|false]] [--labels <value>]
```
Create a workspace

```sh
cadenya workspace-admin create --name <value> [--external-id <value>] [--label KEY=VALUE]... [--description <value>] [-f <doc>] [--dry-run]
```
Get a workspace by ID

```sh
cadenya workspace-admin retrieve [--workspace-id <value>]
```
Archive a workspace

```sh
cadenya workspace-admin archive [--workspace-id <value>]
```
Update a workspace

```sh
cadenya workspace-admin update [--workspace-id <value>] [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--description <value>] [--update-mask <value>] [-f <doc>] [--dry-run]
```
List workspace members

```sh
cadenya workspace-admin list-members [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--query <value>]
```
Add a member to a workspace

```sh
cadenya workspace-admin add-member [--workspace-id <value>] [--profile-id <value>] [--email <value>] [-f <doc>] [--dry-run]
```
Remove a member from a workspace

```sh
cadenya workspace-admin remove-member <profile-id> [--workspace-id <value>]
```

## cadenya trusted-endpoints

List trusted endpoints

```sh
cadenya trusted-endpoints list [--limit <value>] [--cursor <value>] [--labels <value>]
```
Create a trusted endpoint

```sh
cadenya trusted-endpoints create --name <value> [--external-id <value>] [--label KEY=VALUE]... --host <value> [-f <doc>] [--dry-run]
```
Get a trusted endpoint by ID

```sh
cadenya trusted-endpoints retrieve <id>
```
Delete a trusted endpoint

```sh
cadenya trusted-endpoints delete <id>
```
Verify a URL against the trusted endpoints

```sh
cadenya trusted-endpoints verify --url <value> [-f <doc>] [--dry-run]
```

## cadenya profiles

Retrieves the profile for the credentials accessing the API

```sh
cadenya profiles whoami
```

## cadenya workspaces

List workspaces

```sh
cadenya workspaces list [--limit <value>] [--cursor <value>] [--sort-order <value>] [--include-info[=true|false]] [--labels <value>]
```
List the members of a workspace

```sh
cadenya workspaces list-members [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--query <value>]
```
Create a temporary workspace without an account (alias: `new`)

```sh
cadenya workspaces create --temporary [--name <value>] [--expire-after <duration>] [--fresh] [--new-base-url <value>] [--display json]
cadenya workspaces create --instructions
```

Posts to the provisioning host (`https://new.cadenya.com`; `https://new.cadenya.dev` when `--base-url` is `https://api.cadenya.dev`; override with `--new-base-url` or `CADENYA_NEW_BASE_URL`). The credential is written to `./.cadenya/temporary.json` (mode 0600) and `.cadenya/temporary.json` is added to `.gitignore`. A live file in the directory for the same API is reused (`reused: true`, expiry unchanged, `.gitignore` re-checked) unless `--fresh` is passed. The `.gitignore` check uses `git check-ignore` when git is available. Refused when `--api-key`, `CADENYA_API_KEY` or a stored login is present, and when `CI` is set. `--expire-after` takes 1h to 24h. `--instructions` prints the agent guide and creates nothing. The claim notice goes to stderr. `--display json` prints one envelope:

```json
{
  "status": "created",
  "workspaceId": "workspace_01HXKD2E5NQM3T9AYWCF133E3Q",
  "claimUrl": "https://app.cadenya.com/claim/...",
  "expiresAt": "2026-11-09T15:04:05Z",
  "apiKey": "...",
  "reused": false,
  "nextStep": "A sentence to relay to the user.",
  "next": [
    {"command": "cadenya workspaces claim-status --display json", "when": "to check whether the workspace has been claimed"},
    {"command": "cadenya workspaces claim-status --wait", "when": "to wait until the user claims the workspace or it expires"},
    {"command": "cadenya auth login", "when": "the user wants to claim the workspace and log in in one step"}
  ]
}
```

`status` is `created` or `reused`. A rate-limited create (HTTP 429) prints the wait time and exits 1 without retrying.

Show whether this directory's temporary workspace has been claimed

```sh
cadenya workspaces claim-status [--wait] [--display json]
```

Calls `GET /v1/workspaces/{workspace_id}/temporary` with the temporary key. `--display json` prints `{workspaceId, state, expiresAt, claimedAt, pollInterval}`; `state` is `STATE_UNCLAIMED`, `STATE_PENDING`, `STATE_CLAIMED` or `STATE_EXPIRED`. `--wait` polls at `pollInterval` (clamped to 1s to 60s, never past the expiry) until `STATE_CLAIMED` or `STATE_EXPIRED`; network errors, 429 and 5xx answers are retried with backoff, and other 4xx answers end the wait. `STATE_EXPIRED` exits 4. Once claimed, `.cadenya/temporary.json` is removed.

Any command answered with `TEMPORARY_WORKSPACE_CLAIMED` prints how to get a new credential and exits 3. It removes `.cadenya/temporary.json` only when the request used that file or the error names its workspace. `REQUIRES_CLAIM` prints the claim URL from the file.

`.cadenya/temporary.json` is ignored, with a warning, unless it is a regular file (not a symlink) in a real `.cadenya` directory, owned by you with mode 0600 (Unix), its `baseUrl` is empty or `https://api.cadenya.dev`, and its `claimUrl` is an https link on `app.cadenya.com` or `app.cadenya.dev`. A committed or planted file therefore never redirects requests. `cadenya config validate/plan/apply` use the temporary credential, its workspace and its base URL like other commands.

## cadenya agent-pools

List agent pools

```sh
cadenya agent-pools list [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--prefix <value>] [--query <value>] [--state <value>] [--labels <value>] [--sort-order <value>] [--include-info[=true|false]]
```
Create a new agent pool

```sh
cadenya agent-pools create [--workspace-id <value>] --name <value> [--external-id <value>] [--label KEY=VALUE]... --description <value> [--state KEY=VALUE|<doc>]... --assignment k=v,...|<doc>... [--instructions <value>] [-f <doc>] [--dry-run]
```
Get an agent pool by ID

```sh
cadenya agent-pools retrieve <id> [--workspace-id <value>]
```
Delete an agent pool

```sh
cadenya agent-pools delete <id> [--workspace-id <value>]
```
Update an agent pool

```sh
cadenya agent-pools update <id> [--workspace-id <value>] [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--description <value>] [--state KEY=VALUE|<doc>]... [--assignment k=v,...|<doc>]... [--instructions <value>] [--update-mask <value>] [-f <doc>] [--dry-run]
```
Activate an agent pool

```sh
cadenya agent-pools activate <id> [--workspace-id <value>]
```
Archive an agent pool

```sh
cadenya agent-pools archive <id> [--workspace-id <value>]
```
Deactivate an agent pool

```sh
cadenya agent-pools deactivate <id> [--workspace-id <value>]
```
Unarchive an agent pool

```sh
cadenya agent-pools unarchive <id> [--workspace-id <value>]
```

## cadenya agents

List agents

```sh
cadenya agents list [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--prefix <value>] [--query <value>] [--state <value>] [--variation-selection-mode <value>] [--labels <value>] [--sort-order <value>] [--include-info[=true|false]]
```
Create a new agent

```sh
cadenya agents create [--workspace-id <value>] --name <value> [--external-id <value>] [--label KEY=VALUE]... [--description <value>] [--webhook-events-url <value>] [--variation-selection-mode <random|weighted>] [--system-prompt-data-schema KEY=VALUE|<doc>]... [--output-definition KEY=VALUE|<doc>]... [--enable-episodic-memory[=true|false]] [--episodic-memory-ttl <value>] [--always-include-subject-memories[=true|false]] [--telemetry-content-capture <none|metadata|full>] [--objective-idle-timeout <value>] [--default-variation-name <value>] [--default-variation-external-id <value>] [--default-variation-label KEY=VALUE]... [--default-variation-system-prompt-template <value>] [--default-variation-discovery-max-tools <value>] [--default-variation-discovery-hint <value>]... [--default-variation-constraints-max-tool-calls <value>] [--default-variation-constraints-max-sub-objectives <value>] [--default-variation-constraints-inactivity-timeout <value>] [--default-variation-description <value>] [--default-variation-model-id <value>] [--default-variation-model-temperature <value>] [--default-variation-model-top-p <value>] [--default-variation-model-top-k <value>] [--default-variation-model-stop-sequence <value>]... [--default-variation-model-max-output-tokens <value>] [--default-variation-model-reasoning-effort <none|low|medium|high>] [--default-variation-model-caching-enabled[=true|false]] [--default-variation-model-streaming-enabled[=true|false]] [--default-variation-compaction-trigger-threshold <value>] [--default-variation-compaction-summarization-instructions <value>] [--default-variation-compaction-tool-result-clearing-preserve-recent-results <value>] [--default-variation-first-user-message-template <value>] [--default-variation-assignment <doc>]... [--default-variation-sub-agent-events <none|interactive|all>] [--default-variation-skill-assignment k=v,...|<doc>]... [-f <doc>] [--dry-run]
```
List feedback for an agent

```sh
cadenya agents list-feedback <agent-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--query <value>] [--sentiment <value>] [--agent-variation-id <value>] [--created-after <value>] [--created-before <value>] [--labels <value>] [--submitted-by-type <value>] [--judge-id <value>] [--reviewable-only[=true|false]] [--include-info[=true|false]]
```
List webhook deliveries

```sh
cadenya agents list-webhook-deliveries <agent-id> [--workspace-id <value>] [--cursor <value>] [--limit <value>] [--objective-id <value>] [--event-type <value>] [--labels <value>]
```
Get an agent by ID

```sh
cadenya agents retrieve <id> [--workspace-id <value>]
```
Delete an agent

```sh
cadenya agents delete <id> [--workspace-id <value>]
```
Update an agent

```sh
cadenya agents update <id> [--workspace-id <value>] [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--description <value>] [--webhook-events-url <value>] [--variation-selection-mode <random|weighted>] [--system-prompt-data-schema KEY=VALUE|<doc>]... [--output-definition KEY=VALUE|<doc>]... [--enable-episodic-memory[=true|false]] [--episodic-memory-ttl <value>] [--always-include-subject-memories[=true|false]] [--telemetry-content-capture <none|metadata|full>] [--objective-idle-timeout <value>] [--update-mask <value>] [-f <doc>] [--dry-run]
```
Archive an agent

```sh
cadenya agents archive <id> [--workspace-id <value>]
```
Publish an agent

```sh
cadenya agents publish <id> [--workspace-id <value>]
```
Unarchive an agent

```sh
cadenya agents unarchive <id> [--workspace-id <value>]
```
Unpublish an agent

```sh
cadenya agents unpublish <id> [--workspace-id <value>]
```

## cadenya agents judges

List agent judges

```sh
cadenya agents judges list [--workspace-id <value>] --agent-id <value> [--limit <value>] [--cursor <value>] [--query <value>] [--labels <value>] [--include-archived[=true|false]] [--sort-order <value>]
```
Create an agent judge

```sh
cadenya agents judges create [--workspace-id <value>] --agent-id <value> --name <value> [--external-id <value>] [--label KEY=VALUE]... --trigger-type <manual|idle> [--trigger-sampling-percentage <value>] [--trigger-max-judgements-per-objective <value>] --rubric-criterion <value> [--rubric-not-applicable <value>] --rubric-level k=v,...|<doc>... --rubric-flag-below <value> --model-config <doc>... [-f <doc>] [--dry-run]
```
Get an agent judge

```sh
cadenya agents judges retrieve <id> [--workspace-id <value>] --agent-id <value>
```
Update an agent judge

```sh
cadenya agents judges update <id> [--workspace-id <value>] --agent-id <value> [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--trigger-type <manual|idle>] [--trigger-sampling-percentage <value>] [--trigger-max-judgements-per-objective <value>] [--rubric-criterion <value>] [--rubric-not-applicable <value>] [--rubric-level k=v,...|<doc>]... [--rubric-flag-below <value>] [--model-config <doc>]... --update-mask <value> [-f <doc>] [--dry-run]
```
Run an enabled judge on an objective

```sh
cadenya agents judges run <id> [--workspace-id <value>] --agent-id <value> --objective-id <value> --request-id <value> [-f <doc>] [--dry-run]
```
Archive an agent judge

```sh
cadenya agents judges archive <id> [--workspace-id <value>] --agent-id <value>
```
Disable an agent judge

```sh
cadenya agents judges disable <id> [--workspace-id <value>] --agent-id <value>
```
Enable an agent judge

```sh
cadenya agents judges enable <id> [--workspace-id <value>] --agent-id <value>
```

## cadenya agents schedules

List schedules

```sh
cadenya agents schedules list <agent-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--prefix <value>] [--query <value>] [--labels <value>] [--sort-order <value>] [--include-info[=true|false]]
```
Create a new schedule

```sh
cadenya agents schedules create <agent-id> [--workspace-id <value>] --name <value> [--external-id <value>] [--label KEY=VALUE]... [--schedule-calendar <doc>]... [--schedule-interval k=v,...|<doc>]... [--schedule-timezone <value>] [--overlap-policy <allow|skip>] [--first-user-message <value>] [--variation-id <value>] [--system-prompt-data KEY=VALUE|<doc>]... [--first-user-message-data KEY=VALUE|<doc>]... [--completion-notification-destination <doc>]... [--completion-notification-include-last-assistant-message[=true|false]] [--episodic-memory-key <value>] [-f <doc>] [--dry-run]
```
Get a schedule by ID

```sh
cadenya agents schedules retrieve <agent-id> <id> [--workspace-id <value>]
```
Delete a schedule

```sh
cadenya agents schedules delete <agent-id> <id> [--workspace-id <value>]
```
Update a schedule

```sh
cadenya agents schedules update <agent-id> <id> [--workspace-id <value>] [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--schedule-calendar <doc>]... [--schedule-interval k=v,...|<doc>]... [--schedule-timezone <value>] [--overlap-policy <allow|skip>] [--first-user-message <value>] [--variation-id <value>] [--system-prompt-data KEY=VALUE|<doc>]... [--first-user-message-data KEY=VALUE|<doc>]... [--completion-notification-destination <doc>]... [--completion-notification-include-last-assistant-message[=true|false]] [--episodic-memory-key <value>] [--update-mask <value>] [-f <doc>] [--dry-run]
```
Archive a schedule

```sh
cadenya agents schedules archive <agent-id> <id> [--workspace-id <value>]
```
Pause a schedule

```sh
cadenya agents schedules pause <agent-id> <id> [--workspace-id <value>]
```
Resume a schedule

```sh
cadenya agents schedules resume <agent-id> <id> [--workspace-id <value>]
```

## cadenya agents skills

List skills

```sh
cadenya agents skills list <agent-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--key <value>] [--query <value>] [--labels <value>] [--sort-order <value>]
```
Create a new skill

```sh
cadenya agents skills create <agent-id> [--workspace-id <value>] --name <value> [--external-id <value>] [--label KEY=VALUE]... --key <value> --description <value> [--frontmatter-license <value>] [--frontmatter-compatibility <value>] [--frontmatter-metadata KEY=VALUE]... --content <value> [-f <doc>] [--dry-run]
```
Get a skill by ID

```sh
cadenya agents skills retrieve <agent-id> <id> [--workspace-id <value>]
```
Delete a skill

```sh
cadenya agents skills delete <agent-id> <id> [--workspace-id <value>]
```
Update a skill

```sh
cadenya agents skills update <agent-id> <id> [--workspace-id <value>] [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--key <value>] [--description <value>] [--frontmatter-license <value>] [--frontmatter-compatibility <value>] [--frontmatter-metadata KEY=VALUE]... [--content <value>] [--update-mask <value>] [-f <doc>] [--dry-run]
```

## cadenya agents variations

List variations

```sh
cadenya agents variations list <agent-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--sort-order <value>] [--include-info[=true|false]] [--labels <value>]
```
Create a new variation

```sh
cadenya agents variations create <agent-id> [--workspace-id <value>] --name <value> [--external-id <value>] [--label KEY=VALUE]... [--system-prompt-template <value>] [--discovery-max-tools <value>] [--discovery-hint <value>]... [--constraints-max-tool-calls <value>] [--constraints-max-sub-objectives <value>] [--constraints-inactivity-timeout <value>] [--description <value>] [--model-id <value>] [--model-temperature <value>] [--model-top-p <value>] [--model-top-k <value>] [--model-stop-sequence <value>]... [--model-max-output-tokens <value>] [--model-reasoning-effort <none|low|medium|high>] [--model-caching-enabled[=true|false]] [--model-streaming-enabled[=true|false]] [--compaction-trigger-threshold <value>] [--compaction-summarization-instructions <value>] [--compaction-tool-result-clearing-preserve-recent-results <value>] [--first-user-message-template <value>] [--assignment <doc>]... [--sub-agent-events <none|interactive|all>] [--skill-assignment k=v,...|<doc>]... [-f <doc>] [--dry-run]
```
Get a variation by ID

```sh
cadenya agents variations retrieve <agent-id> <id> [--workspace-id <value>]
```
Delete a variation

```sh
cadenya agents variations delete <agent-id> <id> [--workspace-id <value>]
```
Update a variation

```sh
cadenya agents variations update <agent-id> <id> [--workspace-id <value>] [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--system-prompt-template <value>] [--discovery-max-tools <value>] [--discovery-hint <value>]... [--constraints-max-tool-calls <value>] [--constraints-max-sub-objectives <value>] [--constraints-inactivity-timeout <value>] [--description <value>] [--model-id <value>] [--model-temperature <value>] [--model-top-p <value>] [--model-top-k <value>] [--model-stop-sequence <value>]... [--model-max-output-tokens <value>] [--model-reasoning-effort <none|low|medium|high>] [--model-caching-enabled[=true|false]] [--model-streaming-enabled[=true|false]] [--compaction-trigger-threshold <value>] [--compaction-summarization-instructions <value>] [--compaction-tool-result-clearing-preserve-recent-results <value>] [--first-user-message-template <value>] [--assignment <doc>]... [--sub-agent-events <none|interactive|all>] [--skill-assignment k=v,...|<doc>]... [--update-mask <value>] [-f <doc>] [--dry-run]
```
Add an assignment to a variation

```sh
cadenya agents variations add-assignment <agent-id> <variation-id> [--workspace-id <value>] --type <tool-id|tool-set-id|sub-agent-id|agent-pool-id> [--tool-id <value>] [--tool-set-id <value>] [--sub-agent-id <value>] [--agent-pool-id <value>] [-f <doc>] [--dry-run]
```
Assign a skill to a variation

```sh
cadenya agents variations add-skill <agent-id> <variation-id> [--workspace-id <value>] --skill-id <value> [--execution <inline|sub-agent>] [-f <doc>] [--dry-run]
```
Remove an assignment from a variation

```sh
cadenya agents variations remove-assignment <agent-id> <variation-id> [--workspace-id <value>] --type <tool-id|tool-set-id|sub-agent-id|agent-pool-id> [--tool-id <value>] [--tool-set-id <value>] [--sub-agent-id <value>] [--agent-pool-id <value>] [-f <doc>] [--dry-run]
```
Remove a skill assignment from a variation

```sh
cadenya agents variations remove-skill <agent-id> <variation-id> [--workspace-id <value>] --skill-id <value> [-f <doc>] [--dry-run]
```
Update a variation's skill assignment

```sh
cadenya agents variations update-skill <agent-id> <variation-id> [--workspace-id <value>] --skill-id <value> --execution <inline|sub-agent> [-f <doc>] [--dry-run]
```

## cadenya ai-provider-keys

List AI provider keys

```sh
cadenya ai-provider-keys list [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--prefix <value>] [--query <value>] [--promotional[=true|false]] [--labels <value>] [--sort-order <value>] [--include-info[=true|false]]
```
Create a new AI provider key

```sh
cadenya ai-provider-keys create [--workspace-id <value>] --name <value> [--external-id <value>] [--label KEY=VALUE]... [--provider <value>] [--credentials <api-key|headers|google-service-account|aws-access-key>] [--api-key <value>] [--header KEY=VALUE]... [--google-service-account-json <value>] [--aws-access-key-access-key-id <value>] [--aws-access-key-secret-access-key <value>] [--aws-access-key-session-token <value>] [--config <openrouter|openai|openai-compatible|vertex|bedrock>] [--openrouter-region <value>] [--openai-organization-id <value>] [--openai-project-id <value>] [--openai-compatible-base-url <value>] [--vertex-project-id <value>] [--vertex-location <value>] [--bedrock-region <value>] [-f <doc>] [--dry-run]
```
Get an AI provider key by ID

```sh
cadenya ai-provider-keys retrieve <id> [--workspace-id <value>] [--include-info[=true|false]]
```
Delete an AI provider key

```sh
cadenya ai-provider-keys delete <id> [--workspace-id <value>]
```
Update an AI provider key

```sh
cadenya ai-provider-keys update <id> [--workspace-id <value>] [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--provider <value>] [--credentials <api-key|headers|google-service-account|aws-access-key>] [--api-key <value>] [--header KEY=VALUE]... [--google-service-account-json <value>] [--aws-access-key-access-key-id <value>] [--aws-access-key-secret-access-key <value>] [--aws-access-key-session-token <value>] [--config <openrouter|openai|openai-compatible|vertex|bedrock>] [--openrouter-region <value>] [--openai-organization-id <value>] [--openai-project-id <value>] [--openai-compatible-base-url <value>] [--vertex-project-id <value>] [--vertex-location <value>] [--bedrock-region <value>] [--update-mask <value>] [--credential-patch-credentials <api-key|headers|google-service-account|aws-access-key>] [--credential-patch-api-key <value>] [--credential-patch-header KEY=VALUE]... [--credential-patch-google-service-account-json <value>] [--credential-patch-aws-access-key-access-key-id <value>] [--credential-patch-aws-access-key-secret-access-key <value>] [--credential-patch-aws-access-key-session-token <value>] [--credential-patch-clear-field <value>]... [-f <doc>] [--dry-run]
```

## cadenya models

Create a model

```sh
cadenya models create <ai-provider-key-id> [--workspace-id <value>] --name <value> [--external-id <value>] [--label KEY=VALUE]... [--type <llm|decision>] --provider <value> --family <value> --max-input-tokens <value> --max-output-tokens <value> --input-price-per-million-tokens <value> --output-price-per-million-tokens <value> [--cached-input-price-per-million-tokens <value>] --capability <doc>... --provider-model-id <value> [-f <doc>] [--dry-run]
```
List models

```sh
cadenya models list [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--prefix <value>] [--query <value>] [--type <value>] [--state <value>] [--ai-provider-key-id <value>] [--is-assigned[=true|false]] [--labels <value>] [--sort-order <value>] [--include-info[=true|false]]
```
Get a model by ID

```sh
cadenya models retrieve <id> [--workspace-id <value>]
```
Update a model

```sh
cadenya models update <id> [--workspace-id <value>] [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--type <llm|decision>] [--provider <value>] [--family <value>] [--max-input-tokens <value>] [--max-output-tokens <value>] [--input-price-per-million-tokens <value>] [--output-price-per-million-tokens <value>] [--cached-input-price-per-million-tokens <value>] [--capability <doc>]... [--provider-model-id <value>] [--pricing-override-input-price-per-million-tokens <value>] [--pricing-override-output-price-per-million-tokens <value>] [--pricing-override-cached-input-price-per-million-tokens <value>] [--update-mask <value>] [-f <doc>] [--dry-run]
```
Disable a model

```sh
cadenya models disable <id> [--workspace-id <value>]
```
Enable a model

```sh
cadenya models enable <id> [--workspace-id <value>]
```
Swap models on agent variations

```sh
cadenya models swap-on-variations [--workspace-id <value>] [--model-swap k=v,...|<doc>]... [-f <doc>] [--dry-run]
```

## cadenya memory-layers

List memory layers

```sh
cadenya memory-layers list [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--prefix <value>] [--query <value>] [--agent-id <value>] [--episodic-key-prefix <value>] [--labels <value>] [--tenant-id <value>] [--subject-id <value>] [--sort-order <value>] [--include-info[=true|false]]
```
Create a new memory layer

```sh
cadenya memory-layers create [--workspace-id <value>] --name <value> [--external-id <value>] [--label KEY=VALUE]... [--description <value>] --agent-id <value> --episodic-key <value> [--tenant-id <value>] [--tenant-name <value>] [--subject-id <value>] [--subject-name <value>] [-f <doc>] [--dry-run]
```
Get a memory layer by ID

```sh
cadenya memory-layers retrieve <id> [--workspace-id <value>]
```
Delete a memory layer

```sh
cadenya memory-layers delete <id> [--workspace-id <value>]
```
Update a memory layer

```sh
cadenya memory-layers update <id> [--workspace-id <value>] [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--description <value>] [--agent-id <value>] [--episodic-key <value>] [--update-mask <value>] [-f <doc>] [--dry-run]
```

## cadenya memory-layers entries

List memory entries

```sh
cadenya memory-layers entries list <memory-layer-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--prefix <value>] [--query <value>] [--labels <value>] [--sort-order <value>] [--include-info[=true|false]]
```
Create a new memory entry

```sh
cadenya memory-layers entries create <memory-layer-id> [--workspace-id <value>] --name <value> [--external-id <value>] [--label KEY=VALUE]... --type <content|upload-id> [--content <value>] [--key <value>] [--description <value>] [--upload-id <value>] [-f <doc>] [--dry-run]
```
Get a memory entry by ID

```sh
cadenya memory-layers entries retrieve <memory-layer-id> <id> [--workspace-id <value>]
```
Delete a memory entry

```sh
cadenya memory-layers entries delete <memory-layer-id> <id> [--workspace-id <value>]
```
Update a memory entry

```sh
cadenya memory-layers entries update <memory-layer-id> <id> [--workspace-id <value>] [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--key <value>] [--description <value>] [--content <value>] [--upload-id <value>] [--update-mask <value>] [-f <doc>] [--dry-run]
```

## cadenya objectives

List objectives

```sh
cadenya objectives list [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--agent-id <value>] [--parent-objective-id <value>] [--state <value>] [--profile-id <value>] [--sort-order <value>] [--include-info[=true|false]] [--agent-schedule-id <value>] [--labels <value>] [--tenant-id <value>] [--subject-id <value>] [--widget-id <value>] [--widget-session-id <value>]
```
Create a new objective

```sh
cadenya objectives create [--workspace-id <value>] --agent-id <value> [--variation-id <value>] [--label KEY=VALUE]... [--external-id <value>] [--system-prompt-data KEY=VALUE|<doc>]... [--first-user-message <value>] [--secret k=v,...|<doc>]... [--memory-cascade k=v,...|<doc>]... [--first-user-message-data KEY=VALUE|<doc>]... [--episodic-memory-key <value>] [--tenant-id <value>] [--tenant-name <value>] [--subject-id <value>] [--subject-name <value>] [--pinned-parameter KEY=VALUE]... [--client-tools-definition <doc>]... [--system-prompt <value>] [--sub-agent-inheritance <none|direct|all>] [--tracing-context-traceparent <value>] [--tracing-context-tracestate <value>] [--tracing-context-baggage <value>] [-f <doc>] [--dry-run]
```
Get an objective by ID

```sh
cadenya objectives retrieve <id> [--workspace-id <value>]
```
List objective context windows

```sh
cadenya objectives list-context-windows <objective-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--include-info[=true|false]] [--labels <value>]
```
Get objective context usage

```sh
cadenya objectives retrieve-diagnostics <objective-id> [--workspace-id <value>]
```
List objective elicitations

```sh
cadenya objectives list-elicitations <objective-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--tool-call-id <value>] [--state <value>]
```
Get an objective elicitation by ID

```sh
cadenya objectives retrieve-elicitation <objective-id> [--workspace-id <value>] --elicitation-id <value>
```
Respond to an elicitation

```sh
cadenya objectives respond-to-elicitation <objective-id> [--workspace-id <value>] --elicitation-id <value> --action <accept|decline|cancel> [--content KEY=VALUE|<doc>]... [-f <doc>] [--dry-run]
```
List objective events

```sh
cadenya objectives list-events <objective-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--sort-order <value>] [--include-info[=true|false]] [--window-id <value>] [--since-event-id <value>] [--labels <value>] [--judgement-feedback-id <value>]
```
Stream objective events

```sh
cadenya objectives stream-events <objective-id> [--workspace-id <value>] [--include-deltas[=true|false]] [--last-event-id <id>]
```
List feedback for an objective

```sh
cadenya objectives list-feedback <objective-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--labels <value>]
```
Submit feedback for an objective

```sh
cadenya objectives create-feedback <objective-id> [--workspace-id <value>] [--label KEY=VALUE]... [--external-id <value>] [--data-score <value>] [--data-comment <value>] [-f <doc>] [--dry-run]
```
List objective queued actions

```sh
cadenya objectives list-queued-actions <objective-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--state <value>]
```
Remove a queued action

```sh
cadenya objectives remove-queued-action <objective-id> [--workspace-id <value>] --queued-action-id <value>
```
List objective skills

```sh
cadenya objectives list-skills <objective-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>]
```
Get an objective skill

```sh
cadenya objectives retrieve-skill <objective-id> <skill-id> [--workspace-id <value>]
```
List objective tool calls

```sh
cadenya objectives list-tool-calls <objective-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--status <value>] [--include-info[=true|false]] [--execution-status <value>] [--labels <value>]
```
Get an objective tool call by ID

```sh
cadenya objectives retrieve-tool-call <objective-id> <tool-call-id> [--workspace-id <value>]
```
Approve a tool call

```sh
cadenya objectives approve-tool-call <objective-id> <tool-call-id> [--workspace-id <value>]
```
Deny a tool call

```sh
cadenya objectives deny-tool-call <objective-id> <tool-call-id> [--workspace-id <value>] [--memo <value>] [-f <doc>] [--dry-run]
```
Set a bare tool call's content

```sh
cadenya objectives set-tool-call-content <objective-id> <tool-call-id> [--workspace-id <value>] --content <doc>... [-f <doc>] [--dry-run]
```
List objective tools

```sh
cadenya objectives list-tools <objective-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>]
```
Cancel an objective

```sh
cadenya objectives cancel <objective-id> [--workspace-id <value>] [--reason <value>] [-f <doc>] [--dry-run]
```
Compact an objective

```sh
cadenya objectives compact <objective-id> [--workspace-id <value>] [--compaction-config-trigger-threshold <value>] [--compaction-config-summarization-instructions <value>] [--compaction-config-tool-result-clearing-preserve-recent-results <value>] [-f <doc>] [--dry-run]
```
Continue an objective

```sh
cadenya objectives continue <objective-id> [--workspace-id <value>] --message <value> [--enqueue[=true|false]] [-f <doc>] [--dry-run]
```
Interrupt an objective

```sh
cadenya objectives interrupt <objective-id> [--workspace-id <value>]
```
Create an objective and stream its events

```sh
cadenya objectives create-and-stream [--workspace-id <value>] --agent-id <value> [--variation-id <value>] [--label KEY=VALUE]... --external-id <value> [--system-prompt-data KEY=VALUE|<doc>]... [--first-user-message <value>] [--secret k=v,...|<doc>]... [--memory-cascade k=v,...|<doc>]... [--first-user-message-data KEY=VALUE|<doc>]... [--episodic-memory-key <value>] [--tenant-id <value>] [--tenant-name <value>] [--subject-id <value>] [--subject-name <value>] [--pinned-parameter KEY=VALUE]... [--client-tools-definition <doc>]... [--system-prompt <value>] [--sub-agent-inheritance <none|direct|all>] [--tracing-context-traceparent <value>] [--tracing-context-tracestate <value>] [--tracing-context-baggage <value>] [--include-deltas[=true|false]] [-f <doc>] [--dry-run] [--last-event-id <id>]
```

## cadenya revisions

List revisions

```sh
cadenya revisions list [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--resource-type <value>] [--resource-id <value>] [--profile-id <value>] [--action <value>] [--state <value>] [--created-after <value>] [--created-before <value>] [--owner-id <value>] [--sort-order <value>]
```
Propose a change

```sh
cadenya revisions create [--workspace-id <value>] --resource-id <value> [--parent-id <value>] [--description <value>] --snapshot <agent|agent-variation|agent-skill|memory-layer|memory-entry|tool-set|tool|tool-set-skill|tool-set-secret|workspace-secret|ai-provider-key|widget|agent-pool|agent-schedule|model|telemetry-destination|agent-judge> [--agent-name <value>] [--agent-external-id <value>] [--agent-label KEY=VALUE]... [--agent-description <value>] [--agent-webhook-events-url <value>] [--agent-variation-selection-mode <random|weighted>] [--agent-system-prompt-data-schema KEY=VALUE|<doc>]... [--agent-output-definition KEY=VALUE|<doc>]... [--agent-enable-episodic-memory[=true|false]] [--agent-episodic-memory-ttl <value>] [--agent-always-include-subject-memories[=true|false]] [--agent-telemetry-content-capture <none|metadata|full>] [--agent-objective-idle-timeout <value>] [--agent-variation-name <value>] [--agent-variation-external-id <value>] [--agent-variation-label KEY=VALUE]... [--agent-variation-system-prompt-template <value>] [--agent-variation-progressive-discovery-max-tools <value>] [--agent-variation-progressive-discovery-hint <value>]... [--agent-variation-constraints-max-tool-calls <value>] [--agent-variation-constraints-max-sub-objectives <value>] [--agent-variation-constraints-inactivity-timeout <value>] [--agent-variation-description <value>] [--agent-variation-model-config-model-id <value>] [--agent-variation-model-config-temperature <value>] [--agent-variation-model-config-top-p <value>] [--agent-variation-model-config-top-k <value>] [--agent-variation-model-config-stop-sequence <value>]... [--agent-variation-model-config-max-output-tokens <value>] [--agent-variation-model-config-reasoning-effort <none|low|medium|high>] [--agent-variation-model-config-caching-enabled[=true|false]] [--agent-variation-model-config-streaming-enabled[=true|false]] [--agent-variation-compaction-config-trigger-threshold <value>] [--agent-variation-compaction-config-summarization-instructions <value>] [--agent-variation-compaction-config-tool-result-clearing-preserve-recent-results <value>] [--agent-variation-first-user-message-template <value>] [--agent-variation-assignment <doc>]... [--agent-variation-sub-agent-events <none|interactive|all>] [--agent-variation-skill-assignment k=v,...|<doc>]... [--agent-skill-name <value>] [--agent-skill-external-id <value>] [--agent-skill-label KEY=VALUE]... [--agent-skill-key <value>] [--agent-skill-description <value>] [--agent-skill-frontmatter-license <value>] [--agent-skill-frontmatter-compatibility <value>] [--agent-skill-frontmatter-metadata KEY=VALUE]... [--memory-layer-name <value>] [--memory-layer-external-id <value>] [--memory-layer-label KEY=VALUE]... [--memory-layer-description <value>] [--memory-layer-agent-id <value>] [--memory-layer-episodic-key <value>] [--memory-entry-name <value>] [--memory-entry-external-id <value>] [--memory-entry-label KEY=VALUE]... [--memory-entry-key <value>] [--memory-entry-description <value>] [--memory-entry-content <value>] [--tool-set-name <value>] [--tool-set-external-id <value>] [--tool-set-label KEY=VALUE]... [--tool-set-description <value>] [--tool-set-adapter <mcp|http|openapi|bare>] [--tool-set-adapter-mcp-url <value>] [--tool-set-adapter-mcp-header KEY=VALUE]... [--tool-set-adapter-mcp-include-tools-filter <doc>]... [--tool-set-adapter-mcp-include-tools-operator <and|or>] [--tool-set-adapter-mcp-exclude-tools-filter <doc>]... [--tool-set-adapter-mcp-exclude-tools-operator <and|or>] [--tool-set-adapter-mcp-tool-approvals <always|only>] [--tool-set-adapter-mcp-tool-approvals-always[=true|false]] [--tool-set-adapter-mcp-tool-approvals-only-filter <doc>]... [--tool-set-adapter-mcp-tool-approvals-only-operator <and|or>] [--tool-set-adapter-mcp-just-in-time-enabled[=true|false]] [--tool-set-adapter-mcp-just-in-time-fail-objective-on-tool-list-error[=true|false]] [--tool-set-adapter-mcp-elicitation-timeout <value>] [--tool-set-adapter-mcp-task-timeout <value>] [--tool-set-adapter-mcp-skills-enabled[=true|false]] [--tool-set-adapter-http-base-url <value>] [--tool-set-adapter-http-header KEY=VALUE]... [--tool-set-adapter-openapi <url|upload-id>] [--tool-set-adapter-openapi-url <value>] [--tool-set-adapter-openapi-header KEY=VALUE]... [--tool-set-adapter-openapi-include-tools-filter <doc>]... [--tool-set-adapter-openapi-include-tools-operator <and|or>] [--tool-set-adapter-openapi-exclude-tools-filter <doc>]... [--tool-set-adapter-openapi-exclude-tools-operator <and|or>] [--tool-set-adapter-openapi-tool-approvals <always|only>] [--tool-set-adapter-openapi-tool-approvals-always[=true|false]] [--tool-set-adapter-openapi-tool-approvals-only-filter <doc>]... [--tool-set-adapter-openapi-tool-approvals-only-operator <and|or>] [--tool-set-adapter-openapi-base-url <value>] [--tool-set-adapter-openapi-server-name <value>] [--tool-set-adapter-openapi-upload-id <value>] [--tool-set-adapter-bare-content-timeout <value>] [--tool-set-inline-secret k=v,...|<doc>]... [--tool-name <value>] [--tool-external-id <value>] [--tool-label KEY=VALUE]... [--tool-description <value>] [--tool-requires-approval[=true|false]] [--tool-parameter KEY=VALUE|<doc>]... [--tool-config <http|mcp|openapi|bare>] [--tool-config-http-request-method <get|post|put|patch|delete>] [--tool-config-http-path <value>] [--tool-config-http-query <value>] [--tool-config-http-header KEY=VALUE]... [--tool-config-http-request-body-template <value>] [--tool-config-http-request-body-content-type <value>] [--tool-config-mcp-annotations-title <value>] [--tool-config-mcp-annotations-read-only-hint[=true|false]] [--tool-config-mcp-annotations-destructive-hint[=true|false]] [--tool-config-mcp-annotations-idempotent-hint[=true|false]] [--tool-config-mcp-annotations-open-world-hint[=true|false]] [--tool-config-openapi-path <value>] [--tool-config-openapi-method <value>] [--tool-config-bare-always-set-result <value>] [--tool-llm-tool-name <value>] [--tool-actions-parameter-action <doc>]... [--tool-actions-result-action <doc>]... [--tool-actions-widget-argument-exposure-enabled[=true|false]] [--tool-actions-auto-mode-question k=v,...|<doc>]... [--tool-actions-auto-mode-passing-mode <all|none|most>] [--tool-actions-auto-mode-failure-message <value>] [--tool-set-skill-name <value>] [--tool-set-skill-external-id <value>] [--tool-set-skill-label KEY=VALUE]... [--tool-set-secret-name <value>] [--tool-set-secret-external-id <value>] [--tool-set-secret-label KEY=VALUE]... [--tool-set-secret-value <value>] [--tool-set-secret-remote-url <value>] [--workspace-secret-name <value>] [--workspace-secret-external-id <value>] [--workspace-secret-label KEY=VALUE]... [--workspace-secret-value <value>] [--workspace-secret-remote-url <value>] [--ai-provider-key-name <value>] [--ai-provider-key-external-id <value>] [--ai-provider-key-label KEY=VALUE]... [--ai-provider-key-provider <value>] [--ai-provider-key-credentials <api-key|headers|google-service-account|aws-access-key>] [--ai-provider-key-credentials-api-key <value>] [--ai-provider-key-credentials-header KEY=VALUE]... [--ai-provider-key-credentials-google-service-account-json <value>] [--ai-provider-key-credentials-aws-access-key-access-key-id <value>] [--ai-provider-key-credentials-aws-access-key-secret-access-key <value>] [--ai-provider-key-credentials-aws-access-key-session-token <value>] [--ai-provider-key-config <openrouter|openai|openai-compatible|vertex|bedrock>] [--ai-provider-key-config-openrouter-region <value>] [--ai-provider-key-config-openai-organization-id <value>] [--ai-provider-key-config-openai-project-id <value>] [--ai-provider-key-config-openai-compatible-base-url <value>] [--ai-provider-key-config-vertex-project-id <value>] [--ai-provider-key-config-vertex-location <value>] [--ai-provider-key-config-bedrock-region <value>] [--widget-name <value>] [--widget-external-id <value>] [--widget-label KEY=VALUE]... [--widget-agent-id <value>] [--widget-variation-id <value>] [--widget-origin-allowlist <value>]... [--agent-pool-name <value>] [--agent-pool-external-id <value>] [--agent-pool-label KEY=VALUE]... [--agent-pool-description <value>] [--agent-pool-state KEY=VALUE|<doc>]... [--agent-pool-assignment k=v,...|<doc>]... [--agent-pool-instructions <value>] [--agent-schedule-name <value>] [--agent-schedule-external-id <value>] [--agent-schedule-label KEY=VALUE]... [--agent-schedule-schedule-calendar <doc>]... [--agent-schedule-schedule-interval k=v,...|<doc>]... [--agent-schedule-schedule-timezone <value>] [--agent-schedule-overlap-policy <allow|skip>] [--agent-schedule-first-user-message <value>] [--agent-schedule-variation-id <value>] [--agent-schedule-system-prompt-data KEY=VALUE|<doc>]... [--agent-schedule-first-user-message-data KEY=VALUE|<doc>]... [--agent-schedule-completion-notification-destination <doc>]... [--agent-schedule-completion-notification-include-last-assistant-message[=true|false]] [--agent-schedule-episodic-memory-key <value>] [--model-name <value>] [--model-external-id <value>] [--model-label KEY=VALUE]... [--model-type <llm|decision>] [--model-provider <value>] [--model-family <value>] [--model-max-input-tokens <value>] [--model-max-output-tokens <value>] [--model-input-price-per-million-tokens <value>] [--model-output-price-per-million-tokens <value>] [--model-cached-input-price-per-million-tokens <value>] [--model-capability <doc>]... [--model-provider-model-id <value>] [--telemetry-destination-name <value>] [--telemetry-destination-external-id <value>] [--telemetry-destination-label KEY=VALUE]... [--telemetry-destination-traces-endpoint <value>] [--telemetry-destination-header KEY=VALUE]... [--telemetry-destination-resource-attribute KEY=VALUE]... [--telemetry-destination-convention <gen-ai|openinference>] [--telemetry-destination-sample-ratio <value>] [--telemetry-destination-disable-compression[=true|false]] [--telemetry-destination-span-attribute KEY=VALUE]... [--agent-judge-name <value>] [--agent-judge-external-id <value>] [--agent-judge-label KEY=VALUE]... [--agent-judge-trigger-type <manual|idle>] [--agent-judge-trigger-sampling-percentage <value>] [--agent-judge-trigger-max-judgements-per-objective <value>] [--agent-judge-rubric-criterion <value>] [--agent-judge-rubric-not-applicable <value>] [--agent-judge-rubric-level k=v,...|<doc>]... [--agent-judge-rubric-flag-below <value>] [--agent-judge-model-config <doc>]... [--agent-judge-info-agent-id <value>] [--agent-judge-info-model <doc>]... [-f <doc>] [--dry-run]
```
Get a revision by ID

```sh
cadenya revisions retrieve <id> [--workspace-id <value>] [--include-base[=true|false]]
```
Approve a proposed revision

```sh
cadenya revisions approve <id> [--workspace-id <value>] [--validate-only[=true|false]] [-f <doc>] [--dry-run]
```
Reject a proposed revision

```sh
cadenya revisions reject <id> [--workspace-id <value>]
```
Restore a revision

```sh
cadenya revisions restore <id> [--workspace-id <value>] [--validate-only[=true|false]] [-f <doc>] [--dry-run]
```

## cadenya tool-search

Search for tools or tool sets

```sh
cadenya tool-search search-or-sets [--workspace-id <value>] --query <value>
```

## cadenya telemetry-destinations

List telemetry destinations

```sh
cadenya telemetry-destinations list [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--prefix <value>] [--query <value>] [--state <value>] [--labels <value>] [--sort-order <value>] [--include-info[=true|false]]
```
Create a telemetry destination

```sh
cadenya telemetry-destinations create [--workspace-id <value>] --name <value> [--external-id <value>] [--label KEY=VALUE]... --traces-endpoint <value> [--header KEY=VALUE]... [--resource-attribute KEY=VALUE]... [--convention <gen-ai|openinference>] [--sample-ratio <value>] [--disable-compression[=true|false]] [--span-attribute KEY=VALUE]... [-f <doc>] [--dry-run]
```
Get a telemetry destination

```sh
cadenya telemetry-destinations retrieve <id> [--workspace-id <value>]
```
Delete a telemetry destination

```sh
cadenya telemetry-destinations delete <id> [--workspace-id <value>]
```
Update a telemetry destination

```sh
cadenya telemetry-destinations update <id> [--workspace-id <value>] [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--traces-endpoint <value>] [--header KEY=VALUE]... [--resource-attribute KEY=VALUE]... [--convention <gen-ai|openinference>] [--sample-ratio <value>] [--disable-compression[=true|false]] [--span-attribute KEY=VALUE]... [--update-mask <value>] [-f <doc>] [--dry-run]
```
Disable a telemetry destination

```sh
cadenya telemetry-destinations disable <id> [--workspace-id <value>]
```
Enable a telemetry destination

```sh
cadenya telemetry-destinations enable <id> [--workspace-id <value>]
```
Test a telemetry destination

```sh
cadenya telemetry-destinations test [--workspace-id <value>] --traces-endpoint <value> [--header KEY=VALUE]... [--resource-attribute KEY=VALUE]... [--convention <gen-ai|openinference>] [--sample-ratio <value>] [--disable-compression[=true|false]] [--span-attribute KEY=VALUE]... [-f <doc>] [--dry-run]
```

## cadenya tenants

List tenants

```sh
cadenya tenants list [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--query <value>] [--labels <value>] [--sort-order <value>] [--include-info[=true|false]]
```
Get a tenant by ID

```sh
cadenya tenants retrieve <id> [--workspace-id <value>] [--include-info[=true|false]]
```
Erase a tenant

```sh
cadenya tenants delete <id> [--workspace-id <value>]
```
List a tenant's subjects

```sh
cadenya tenants list-subjects <tenant-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--query <value>] [--sort-order <value>] [--include-info[=true|false]]
```

## cadenya tool-sets

List tool sets

```sh
cadenya tool-sets list [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--prefix <value>] [--query <value>] [--state <value>] [--labels <value>] [--sort-order <value>] [--include-info[=true|false]]
```
Create a new tool set

```sh
cadenya tool-sets create [--workspace-id <value>] --name <value> [--external-id <value>] [--label KEY=VALUE]... [--description <value>] --adapter <mcp|http|openapi|bare> [--mcp-url <value>] [--mcp-header KEY=VALUE]... [--mcp-include-tools-filter <doc>]... [--mcp-include-tools-operator <and|or>] [--mcp-exclude-tools-filter <doc>]... [--mcp-exclude-tools-operator <and|or>] [--mcp-tool-approvals <always|only>] [--mcp-tool-approvals-always[=true|false]] [--mcp-tool-approvals-only-filter <doc>]... [--mcp-tool-approvals-only-operator <and|or>] [--mcp-just-in-time-enabled[=true|false]] [--mcp-just-in-time-fail-objective-on-tool-list-error[=true|false]] [--mcp-elicitation-timeout <value>] [--mcp-task-timeout <value>] [--mcp-skills-enabled[=true|false]] [--http-base-url <value>] [--http-header KEY=VALUE]... [--openapi <url|upload-id>] [--openapi-url <value>] [--openapi-header KEY=VALUE]... [--openapi-include-tools-filter <doc>]... [--openapi-include-tools-operator <and|or>] [--openapi-exclude-tools-filter <doc>]... [--openapi-exclude-tools-operator <and|or>] [--openapi-tool-approvals <always|only>] [--openapi-tool-approvals-always[=true|false]] [--openapi-tool-approvals-only-filter <doc>]... [--openapi-tool-approvals-only-operator <and|or>] [--openapi-base-url <value>] [--openapi-server-name <value>] [--openapi-upload-id <value>] [--bare-content-timeout <value>] [--secret k=v,...|<doc>]... [-f <doc>] [--dry-run]
```
Get a tool set by ID

```sh
cadenya tool-sets retrieve <id> [--workspace-id <value>]
```
Delete a tool set

```sh
cadenya tool-sets delete <id> [--workspace-id <value>]
```
Update a tool set

```sh
cadenya tool-sets update <id> [--workspace-id <value>] [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--description <value>] [--adapter <mcp|http|openapi|bare>] [--mcp-url <value>] [--mcp-header KEY=VALUE]... [--mcp-include-tools-filter <doc>]... [--mcp-include-tools-operator <and|or>] [--mcp-exclude-tools-filter <doc>]... [--mcp-exclude-tools-operator <and|or>] [--mcp-tool-approvals <always|only>] [--mcp-tool-approvals-always[=true|false]] [--mcp-tool-approvals-only-filter <doc>]... [--mcp-tool-approvals-only-operator <and|or>] [--mcp-just-in-time-enabled[=true|false]] [--mcp-just-in-time-fail-objective-on-tool-list-error[=true|false]] [--mcp-elicitation-timeout <value>] [--mcp-task-timeout <value>] [--mcp-skills-enabled[=true|false]] [--http-base-url <value>] [--http-header KEY=VALUE]... [--openapi <url|upload-id>] [--openapi-url <value>] [--openapi-header KEY=VALUE]... [--openapi-include-tools-filter <doc>]... [--openapi-include-tools-operator <and|or>] [--openapi-exclude-tools-filter <doc>]... [--openapi-exclude-tools-operator <and|or>] [--openapi-tool-approvals <always|only>] [--openapi-tool-approvals-always[=true|false]] [--openapi-tool-approvals-only-filter <doc>]... [--openapi-tool-approvals-only-operator <and|or>] [--openapi-base-url <value>] [--openapi-server-name <value>] [--openapi-upload-id <value>] [--bare-content-timeout <value>] [--secret k=v,...|<doc>]... [--update-mask <value>] [-f <doc>] [--dry-run]
```
Archive a tool set

```sh
cadenya tool-sets archive <id> [--workspace-id <value>]
```
Sync a tool set

```sh
cadenya tool-sets sync <id> [--workspace-id <value>]
```
Unarchive a tool set

```sh
cadenya tool-sets unarchive <id> [--workspace-id <value>]
```
List tool set events

```sh
cadenya tool-sets list-events <tool-set-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--sort-order <value>] [--include-info[=true|false]] [--labels <value>]
```
Get consumed OpenAPI spec

```sh
cadenya tool-sets retrieve-open-api-spec <tool-set-id> [--workspace-id <value>]
```
List tool set usage

```sh
cadenya tool-sets list-usage <tool-set-id> [--workspace-id <value>] [--tool-id <value>] [--limit <value>] [--cursor <value>] [--sort-order <value>]
```

## cadenya tool-sets rules

List tool set rules

```sh
cadenya tool-sets rules list <tool-set-id> [--workspace-id <value>]
```
Create a tool set rule

```sh
cadenya tool-sets rules create <tool-set-id> [--workspace-id <value>] --name <value> [--description <value>] [--when <value>] [--actions-parameter-action <doc>]... [--actions-result-action <doc>]... [--actions-widget-argument-exposure-enabled[=true|false]] [--actions-auto-mode-question k=v,...|<doc>]... [--actions-auto-mode-passing-mode <all|none|most>] [--actions-auto-mode-failure-message <value>] [--disabled[=true|false]] [--position <value>] [-f <doc>] [--dry-run]
```
Get a tool set rule by ID

```sh
cadenya tool-sets rules retrieve <tool-set-id> <id> [--workspace-id <value>]
```
Delete a tool set rule

```sh
cadenya tool-sets rules delete <tool-set-id> <id> [--workspace-id <value>]
```
Update a tool set rule

```sh
cadenya tool-sets rules update <tool-set-id> <id> [--workspace-id <value>] [--name <value>] [--description <value>] [--when <value>] [--actions-parameter-action <doc>]... [--actions-result-action <doc>]... [--actions-widget-argument-exposure-enabled[=true|false]] [--actions-auto-mode-question k=v,...|<doc>]... [--actions-auto-mode-passing-mode <all|none|most>] [--actions-auto-mode-failure-message <value>] [--disabled[=true|false]] [--position <value>] [--update-mask <value>] [-f <doc>] [--dry-run]
```

## cadenya tool-sets secrets

List tool set secrets

```sh
cadenya tool-sets secrets list <tool-set-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--prefix <value>] [--query <value>] [--sort-order <value>] [--include-info[=true|false]]
```
Create a new tool set secret

```sh
cadenya tool-sets secrets create <tool-set-id> [--workspace-id <value>] --name <value> [--external-id <value>] [--label KEY=VALUE]... [--value <value>] [--remote-url <value>] [-f <doc>] [--dry-run]
```
Get a tool set secret by ID

```sh
cadenya tool-sets secrets retrieve <tool-set-id> <id> [--workspace-id <value>]
```
Delete a tool set secret

```sh
cadenya tool-sets secrets delete <tool-set-id> <id> [--workspace-id <value>]
```
Update a tool set secret

```sh
cadenya tool-sets secrets update <tool-set-id> <id> [--workspace-id <value>] [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--value <value>] [--remote-url <value>] [--update-mask <value>] [-f <doc>] [--dry-run]
```

## cadenya tool-sets tools

List a tool set's skills

```sh
cadenya tool-sets tools list-set-skills [--workspace-id <value>] --tool-set-id <value> [--limit <value>] [--cursor <value>] [--query <value>] [--states <value>]... [--sort-order <value>]
```
Get a tool set's skill

```sh
cadenya tool-sets tools retrieve-set-skill <id> [--workspace-id <value>] --tool-set-id <value>
```
Omit a tool set's skill

```sh
cadenya tool-sets tools omit-set-skill <id> [--workspace-id <value>] --tool-set-id <value>
```
Restore a tool set's skill

```sh
cadenya tool-sets tools restore-set-skill <id> [--workspace-id <value>] --tool-set-id <value>
```
List tools

```sh
cadenya tool-sets tools list <tool-set-id> [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--prefix <value>] [--query <value>] [--names <value>]... [--states <value>]... [--requires-approval[=true|false]] [--labels <value>] [--sort-order <value>] [--include-info[=true|false]]
```
Create a new tool

```sh
cadenya tool-sets tools create <tool-set-id> [--workspace-id <value>] --name <value> [--external-id <value>] [--label KEY=VALUE]... --description <value> --requires-approval[=true|false] --parameter KEY=VALUE|<doc>... --config <http|mcp|openapi|bare> [--http-request-method <get|post|put|patch|delete>] [--http-path <value>] [--http-query <value>] [--http-header KEY=VALUE]... [--http-request-body-template <value>] [--http-request-body-content-type <value>] [--mcp-annotations-title <value>] [--mcp-annotations-read-only-hint[=true|false]] [--mcp-annotations-destructive-hint[=true|false]] [--mcp-annotations-idempotent-hint[=true|false]] [--mcp-annotations-open-world-hint[=true|false]] [--openapi-path <value>] [--openapi-method <value>] [--bare-always-set-result <value>] [--llm-tool-name <value>] [--actions-parameter-action <doc>]... [--actions-result-action <doc>]... [--actions-widget-argument-exposure-enabled[=true|false]] [--actions-auto-mode-question k=v,...|<doc>]... [--actions-auto-mode-passing-mode <all|none|most>] [--actions-auto-mode-failure-message <value>] [-f <doc>] [--dry-run]
```
Get a tool by ID

```sh
cadenya tool-sets tools retrieve <tool-set-id> <id> [--workspace-id <value>]
```
Delete a tool

```sh
cadenya tool-sets tools delete <tool-set-id> <id> [--workspace-id <value>]
```
Update a tool

```sh
cadenya tool-sets tools update <tool-set-id> <id> [--workspace-id <value>] [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--description <value>] [--requires-approval[=true|false]] [--parameter KEY=VALUE|<doc>]... [--config <http|mcp|openapi|bare>] [--http-request-method <get|post|put|patch|delete>] [--http-path <value>] [--http-query <value>] [--http-header KEY=VALUE]... [--http-request-body-template <value>] [--http-request-body-content-type <value>] [--mcp-annotations-title <value>] [--mcp-annotations-read-only-hint[=true|false]] [--mcp-annotations-destructive-hint[=true|false]] [--mcp-annotations-idempotent-hint[=true|false]] [--mcp-annotations-open-world-hint[=true|false]] [--openapi-path <value>] [--openapi-method <value>] [--bare-always-set-result <value>] [--llm-tool-name <value>] [--actions-parameter-action <doc>]... [--actions-result-action <doc>]... [--actions-widget-argument-exposure-enabled[=true|false]] [--actions-auto-mode-question k=v,...|<doc>]... [--actions-auto-mode-passing-mode <all|none|most>] [--actions-auto-mode-failure-message <value>] [--update-mask <value>] [-f <doc>] [--dry-run]
```
Omit a tool

```sh
cadenya tool-sets tools omit <tool-set-id> <id> [--workspace-id <value>]
```
Restore a tool

```sh
cadenya tool-sets tools restore <tool-set-id> <id> [--workspace-id <value>]
```

## cadenya uploads

Create an upload

```sh
cadenya uploads create [--workspace-id <value>] --name <value> [--external-id <value>] [--label KEY=VALUE]... --filename <value> --content-type <value> --size-bytes <value> [-f <doc>] [--dry-run]
```
Get an upload by ID

```sh
cadenya uploads retrieve <id> [--workspace-id <value>]
```

## cadenya widget-sessions

List widget sessions

```sh
cadenya widget-sessions list [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--widget-id <value>] [--tenant-id <value>] [--subject-id <value>] [--state <value>] [--labels <value>] [--sort-order <value>] [--include-info[=true|false]]
```
Create a widget session

```sh
cadenya widget-sessions create [--workspace-id <value>] [--label KEY=VALUE]... [--external-id <value>] --widget-id <value> --tenant-id <value> [--tenant-name <value>] --subject-id <value> [--subject-name <value>] [--expires-at <value>] [--pinned-parameter KEY=VALUE]... [--sub-agent-inheritance <none|direct|all>] [--secret k=v,...|<doc>]... [-f <doc>] [--dry-run]
```
Delete all of a tenant's widget sessions

```sh
cadenya widget-sessions delete-tenant [--workspace-id <value>] [--tenant-id <value>]
```
Get a widget session by ID

```sh
cadenya widget-sessions retrieve <id> [--workspace-id <value>]
```
Delete a widget session

```sh
cadenya widget-sessions delete <id> [--workspace-id <value>]
```
Revoke a widget session

```sh
cadenya widget-sessions revoke <id> [--workspace-id <value>]
```

## cadenya widgets

List widgets

```sh
cadenya widgets list [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--agent-id <value>] [--labels <value>] [--sort-order <value>] [--include-info[=true|false]]
```
Create a new widget

```sh
cadenya widgets create [--workspace-id <value>] --name <value> [--external-id <value>] [--label KEY=VALUE]... --agent-id <value> [--variation-id <value>] [--origin-allowlist <value>]... [-f <doc>] [--dry-run]
```
Get a widget by ID

```sh
cadenya widgets retrieve <id> [--workspace-id <value>]
```
Delete a widget

```sh
cadenya widgets delete <id> [--workspace-id <value>]
```
Update a widget

```sh
cadenya widgets update <id> [--workspace-id <value>] [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--agent-id <value>] [--variation-id <value>] [--origin-allowlist <value>]... [--update-mask <value>] [-f <doc>] [--dry-run]
```
Archive a widget

```sh
cadenya widgets archive <id> [--workspace-id <value>]
```
Unarchive a widget

```sh
cadenya widgets unarchive <id> [--workspace-id <value>]
```

## cadenya workspace-secrets

List workspace secrets

```sh
cadenya workspace-secrets list [--workspace-id <value>] [--limit <value>] [--cursor <value>] [--prefix <value>] [--query <value>] [--labels <value>] [--sort-order <value>] [--include-info[=true|false]]
```
Create a new workspace secret

```sh
cadenya workspace-secrets create [--workspace-id <value>] --name <value> [--external-id <value>] [--label KEY=VALUE]... [--value <value>] [--remote-url <value>] [-f <doc>] [--dry-run]
```
Get a workspace secret by ID

```sh
cadenya workspace-secrets retrieve <id> [--workspace-id <value>]
```
Delete a workspace secret

```sh
cadenya workspace-secrets delete <id> [--workspace-id <value>]
```
Update a workspace secret

```sh
cadenya workspace-secrets update <id> [--workspace-id <value>] [--name <value>] [--external-id <value>] [--label KEY=VALUE]... [--value <value>] [--remote-url <value>] [--update-mask <value>] [-f <doc>] [--dry-run]
```
