package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaToolSetsUpdate = "{\"$defs\":{\"RemoteSecretSource\":{\"properties\":{\"url\":{\"description\":\"The HTTPS endpoint Cadenya sends the request to. Its host must be one of\\n the account's trusted endpoints. The URL may not contain credentials, a\\n fragment or template syntax. It is returned on reads and kept in\\n revisions: put nothing secret in it.\",\"type\":\"string\"}},\"required\":[\"url\"],\"type\":\"object\"},\"ToolSetAdapter\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"ToolSetAdapter_McpVariant\"},{\"$ref\":\"ToolSetAdapter_HttpVariant\"},{\"$ref\":\"ToolSetAdapter_OpenapiVariant\"},{\"$ref\":\"ToolSetAdapter_BareVariant\"}]},\"ToolSetAdapterAttributeFilterAttribute\":{\"enum\":[\"ATTRIBUTE_NAME\",\"ATTRIBUTE_TITLE\",\"ATTRIBUTE_DESCRIPTION\",\"ATTRIBUTE_LLM_TOOL_NAME\"],\"enumShort\":{\"description\":\"ATTRIBUTE_DESCRIPTION\",\"llm-tool-name\":\"ATTRIBUTE_LLM_TOOL_NAME\",\"name\":\"ATTRIBUTE_NAME\",\"title\":\"ATTRIBUTE_TITLE\"},\"type\":\"string\"},\"ToolSetAdapterToolFilterOperator\":{\"enum\":[\"OPERATOR_AND\",\"OPERATOR_OR\"],\"enumShort\":{\"and\":\"OPERATOR_AND\",\"or\":\"OPERATOR_OR\"},\"type\":\"string\"},\"ToolSetAdapter_ApprovalRequirementFilter\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"ToolSetAdapter_ApprovalRequirementFilter_Always\"},{\"$ref\":\"ToolSetAdapter_ApprovalRequirementFilter_Only\"}]},\"ToolSetAdapter_ApprovalRequirementFilter_Always\":{\"properties\":{\"always\":{\"type\":\"boolean\"},\"type\":{\"const\":\"always\"}},\"required\":[\"type\",\"always\"],\"type\":\"object\"},\"ToolSetAdapter_ApprovalRequirementFilter_Only\":{\"properties\":{\"only\":{\"$ref\":\"ToolSetAdapter_ToolFilter\"},\"type\":{\"const\":\"only\"}},\"required\":[\"type\",\"only\"],\"type\":\"object\"},\"ToolSetAdapter_AttributeFilter\":{\"properties\":{\"attribute\":{\"$ref\":\"ToolSetAdapterAttributeFilterAttribute\"},\"matcher\":{\"$ref\":\"ToolSetAdapter_StringMatcher\"}},\"required\":[\"attribute\"],\"type\":\"object\"},\"ToolSetAdapter_Bare\":{\"properties\":{\"contentTimeout\":{\"description\":\"How long to wait for content to be set before the tool call errors.\\n If unset, the call waits indefinitely.\\n A duration string in seconds, such as \\\"3600s\\\".\",\"type\":\"string\"}},\"type\":\"object\"},\"ToolSetAdapter_BareVariant\":{\"properties\":{\"bare\":{\"$ref\":\"ToolSetAdapter_Bare\"},\"type\":{\"const\":\"bare\"}},\"required\":[\"type\",\"bare\"],\"type\":\"object\"},\"ToolSetAdapter_HTTP\":{\"properties\":{\"baseUrl\":{\"description\":\"Base URL for dispatching tool calls.\\n\\n May be templated. Two reference forms are supported, and they resolve\\n in a single pass each so neither can inject into the other:\\n\\n   ${SECRET_NAME}                 a workspace or tool set secret\\n   {{ pinned_parameters.<key> }}  the objective's pinned parameters\\n     (see CreateObjectiveRequest.pinned_parameters)\\n\\n Pinned parameters are what make a per-tenant host possible: one tool\\n set can serve every customer of a product that assigns each of them\\n their own subdomain, e.g.\\n\\n   https://{{ pinned_parameters.tenant }}.example.com\\n\\n Because the value may be a template rather than a literal URL, this\\n field is not constrained to a URI shape. It is validated as an\\n absolute http(s) URL after references are resolved, both on write\\n (with references stubbed) and again before each tool call.\",\"type\":\"string\"},\"headers\":{\"additionalProperties\":{\"type\":\"string\"},\"type\":\"object\"}},\"type\":\"object\"},\"ToolSetAdapter_HttpVariant\":{\"properties\":{\"http\":{\"$ref\":\"ToolSetAdapter_HTTP\"},\"type\":{\"const\":\"http\"}},\"required\":[\"type\",\"http\"],\"type\":\"object\"},\"ToolSetAdapter_JustInTime\":{\"properties\":{\"enabled\":{\"type\":\"boolean\"},\"failObjectiveOnToolListError\":{\"description\":\"If set, an objective will automatically be failed if tools cannot be loaded\\n in the initial stages of an objective being created. Tools are loaded asynchronously,\\n so this setting is useful for ensuring that an objective continued any further if tools are not available.\",\"type\":\"boolean\"}},\"type\":\"object\"},\"ToolSetAdapter_MCP\":{\"properties\":{\"elicitationTimeout\":{\"description\":\"How long a tool call waits for a response when the server asks for\\n input (an elicitation). When the time passes with no response, the\\n tool call fails. Defaults to 24 hours.\",\"type\":\"string\"},\"excludeTools\":{\"$ref\":\"ToolSetAdapter_ToolFilter\"},\"headers\":{\"additionalProperties\":{\"type\":\"string\"},\"type\":\"object\"},\"includeTools\":{\"$ref\":\"ToolSetAdapter_ToolFilter\",\"description\":\"Include/exclude with flat filters\"},\"justInTime\":{\"$ref\":\"ToolSetAdapter_JustInTime\",\"description\":\"When enabled, tools are loaded from the MCP server just-in-time at\\n objective creation using the objective's resolved secrets, instead of\\n being synced ahead of time. Just-in-time tool sets are excluded from\\n the background sync system.\"},\"skillsEnabled\":{\"description\":\"Offer this server's skills to agents that use the tool set. The\\n server must support the MCP skills extension; one that does not\\n simply has no skills. Off by default.\",\"type\":\"boolean\"},\"taskTimeout\":{\"description\":\"How long a tool call waits when the server answers it with a\\n long-running task. The time keeps running while the task waits for\\n input. When it passes, the task is cancelled and the tool call fails.\\n Defaults to 24 hours.\",\"type\":\"string\"},\"toolApprovals\":{\"$ref\":\"ToolSetAdapter_ApprovalRequirementFilter\",\"description\":\"Setting for how to assign tool approval requirements when they are synced from an MCP server\"},\"url\":{\"type\":\"string\"}},\"type\":\"object\"},\"ToolSetAdapter_McpVariant\":{\"properties\":{\"mcp\":{\"$ref\":\"ToolSetAdapter_MCP\"},\"type\":{\"const\":\"mcp\"}},\"required\":[\"type\",\"mcp\"],\"type\":\"object\"},\"ToolSetAdapter_OpenAPI\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"ToolSetAdapter_OpenAPI_Url\"},{\"$ref\":\"ToolSetAdapter_OpenAPI_UploadId\"}]},\"ToolSetAdapter_OpenAPI_UploadId\":{\"properties\":{\"baseUrl\":{\"description\":\"Base URL for dispatching tool calls. If set, overrides the server\\n resolved from the spec's servers array.\\n\\n May be templated with the same two reference forms the HTTP adapter's\\n base_url accepts:\\n\\n   ${SECRET_NAME}                 a workspace or tool set secret\\n   {{ pinned_parameters.<key> }}  the objective's pinned parameters\\n\\n A spec written against a single host can therefore be dispatched to a\\n per-tenant one, e.g. https://{{ pinned_parameters.tenant }}.example.com,\\n without cloning the tool set per customer. Validated as an absolute\\n http(s) URL after references are resolved rather than as a literal URI.\",\"type\":\"string\"},\"excludeTools\":{\"$ref\":\"ToolSetAdapter_ToolFilter\"},\"headers\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Headers sent when fetching the spec from a URL and when dispatching tool calls.\",\"type\":\"object\"},\"includeTools\":{\"$ref\":\"ToolSetAdapter_ToolFilter\"},\"serverName\":{\"description\":\"Name of the server entry in the spec's servers array (OpenAPI 3.2\\n server.name field). Used to select which server URL to dispatch to\\n when base_url is not set. If unset, the first server is used.\\n Ignored when base_url is set.\",\"type\":\"string\"},\"toolApprovals\":{\"$ref\":\"ToolSetAdapter_ApprovalRequirementFilter\"},\"type\":{\"const\":\"uploadId\"},\"uploadId\":{\"description\":\"ID of a COMPLETE Upload containing the OpenAPI spec document.\",\"type\":\"string\"}},\"required\":[\"type\",\"uploadId\"],\"type\":\"object\"},\"ToolSetAdapter_OpenAPI_Url\":{\"properties\":{\"baseUrl\":{\"description\":\"Base URL for dispatching tool calls. If set, overrides the server\\n resolved from the spec's servers array.\\n\\n May be templated with the same two reference forms the HTTP adapter's\\n base_url accepts:\\n\\n   ${SECRET_NAME}                 a workspace or tool set secret\\n   {{ pinned_parameters.<key> }}  the objective's pinned parameters\\n\\n A spec written against a single host can therefore be dispatched to a\\n per-tenant one, e.g. https://{{ pinned_parameters.tenant }}.example.com,\\n without cloning the tool set per customer. Validated as an absolute\\n http(s) URL after references are resolved rather than as a literal URI.\",\"type\":\"string\"},\"excludeTools\":{\"$ref\":\"ToolSetAdapter_ToolFilter\"},\"headers\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Headers sent when fetching the spec from a URL and when dispatching tool calls.\",\"type\":\"object\"},\"includeTools\":{\"$ref\":\"ToolSetAdapter_ToolFilter\"},\"serverName\":{\"description\":\"Name of the server entry in the spec's servers array (OpenAPI 3.2\\n server.name field). Used to select which server URL to dispatch to\\n when base_url is not set. If unset, the first server is used.\\n Ignored when base_url is set.\",\"type\":\"string\"},\"toolApprovals\":{\"$ref\":\"ToolSetAdapter_ApprovalRequirementFilter\"},\"type\":{\"const\":\"url\"},\"url\":{\"description\":\"URL to fetch the OpenAPI spec from. Synced automatically every hour.\",\"type\":\"string\"}},\"required\":[\"type\",\"url\"],\"type\":\"object\"},\"ToolSetAdapter_OpenapiVariant\":{\"properties\":{\"openapi\":{\"$ref\":\"ToolSetAdapter_OpenAPI\"},\"type\":{\"const\":\"openapi\"}},\"required\":[\"type\",\"openapi\"],\"type\":\"object\"},\"ToolSetAdapter_StringMatcher\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"ToolSetAdapter_StringMatcher_Exact\"},{\"$ref\":\"ToolSetAdapter_StringMatcher_StartsWith\"},{\"$ref\":\"ToolSetAdapter_StringMatcher_EndsWith\"},{\"$ref\":\"ToolSetAdapter_StringMatcher_Contains\"},{\"$ref\":\"ToolSetAdapter_StringMatcher_Regex\"}]},\"ToolSetAdapter_StringMatcher_Contains\":{\"properties\":{\"caseSensitive\":{\"type\":\"boolean\"},\"contains\":{\"type\":\"string\"},\"type\":{\"const\":\"contains\"}},\"required\":[\"type\",\"contains\"],\"type\":\"object\"},\"ToolSetAdapter_StringMatcher_EndsWith\":{\"properties\":{\"caseSensitive\":{\"type\":\"boolean\"},\"endsWith\":{\"type\":\"string\"},\"type\":{\"const\":\"endsWith\"}},\"required\":[\"type\",\"endsWith\"],\"type\":\"object\"},\"ToolSetAdapter_StringMatcher_Exact\":{\"properties\":{\"caseSensitive\":{\"type\":\"boolean\"},\"exact\":{\"type\":\"string\"},\"type\":{\"const\":\"exact\"}},\"required\":[\"type\",\"exact\"],\"type\":\"object\"},\"ToolSetAdapter_StringMatcher_Regex\":{\"properties\":{\"caseSensitive\":{\"type\":\"boolean\"},\"regex\":{\"type\":\"string\"},\"type\":{\"const\":\"regex\"}},\"required\":[\"type\",\"regex\"],\"type\":\"object\"},\"ToolSetAdapter_StringMatcher_StartsWith\":{\"properties\":{\"caseSensitive\":{\"type\":\"boolean\"},\"startsWith\":{\"type\":\"string\"},\"type\":{\"const\":\"startsWith\"}},\"required\":[\"type\",\"startsWith\"],\"type\":\"object\"},\"ToolSetAdapter_ToolFilter\":{\"properties\":{\"filters\":{\"items\":{\"$ref\":\"ToolSetAdapter_AttributeFilter\"},\"type\":\"array\"},\"operator\":{\"$ref\":\"ToolSetAdapterToolFilterOperator\"}},\"required\":[\"operator\"],\"type\":\"object\"},\"ToolSetSpec\":{\"properties\":{\"adapter\":{\"$ref\":\"ToolSetAdapter\"},\"description\":{\"type\":\"string\"},\"secrets\":{\"description\":\"The tool set's secrets, identified by normalized name. Order has no\\n meaning. Values are write-only; reads return names only.\\n\\n On create, the tool set and its secrets are written together, so the first\\n sync and source validation already use them. On update, selecting\\n spec.secrets in update_mask replaces the set: names not listed are\\n deleted, listed names are created or have their value replaced, and a\\n listed name without a value keeps its stored value. An empty masked list\\n deletes every secret. Without a mask, a non-empty list creates or updates\\n the listed secrets and deletes nothing.\",\"items\":{\"$ref\":\"ToolSetSpec_Secret\"},\"type\":\"array\"}},\"required\":[\"adapter\"],\"type\":\"object\"},\"ToolSetSpec_Secret\":{\"properties\":{\"name\":{\"description\":\"Secret name, normalized to upper case with characters outside A-Z, 0-9\\n and _ replaced by _. It is also the secret's external id, so\\n `{{ secrets.<name> }}` resolves to it.\",\"type\":\"string\"},\"remote\":{\"$ref\":\"RemoteSecretSource\",\"description\":\"Fetch the value from an endpoint you host instead of storing it. See\\n WorkspaceSecretSpec.remote. Reads return it.\"},\"value\":{\"description\":\"Secret value. Write-only: never returned by any API, so reads list names\\n with an empty value. Set this or `remote`, not both. One of them is\\n required for a secret the tool set does not have yet; on update, an\\n entry with neither keeps the secret's current source.\",\"type\":\"string\"}},\"required\":[\"name\"],\"type\":\"object\"},\"UpdateResourceMetadata\":{\"properties\":{\"externalId\":{\"description\":\"External ID for the resource (e.g., a workflow ID from an external system)\",\"type\":\"string\"},\"labels\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Key-value pairs for categorization and filtering. Values are 0-63\\n alphanumeric characters with \\\"-\\\", \\\"_\\\", or \\\".\\\" allowed between; keys\\n follow the same shape and additionally accept an optional DNS-subdomain\\n prefix (e.g. \\\"cadenya.com/\\\") of at most 253 characters.\\n Examples: {\\\"environment\\\": \\\"production\\\", \\\"team\\\": \\\"platform\\\", \\\"version\\\": \\\"v2\\\"}\",\"type\":\"object\"},\"name\":{\"description\":\"Human-readable name for the resource (e.g., \\\"Customer Support Agent\\\", \\\"Email Tool\\\")\",\"type\":\"string\"}},\"required\":[\"name\"],\"type\":\"object\"}},\"properties\":{\"metadata\":{\"$ref\":\"UpdateResourceMetadata\"},\"spec\":{\"$ref\":\"ToolSetSpec\"},\"updateMask\":{\"type\":\"string\"}},\"type\":\"object\"}"

// ToolSetsUpdateConversion is the typed request produced from one urfave command.
type ToolSetsUpdateConversion struct {
	Params sdk.ToolSetUpdateParams
	Body   any
}

// ConvertToolSetsUpdate reads urfave values according to Redwood's operation IR.
func ConvertToolSetsUpdate(cmd *cli.Command, out *ToolSetsUpdateConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	_schema := parseBodySchema(bodySchemaToolSetsUpdate)
	_body := newBodyBuilder()
	_strict := cmd.Bool("strict")
	var _rawBody any
	if cmd.IsSet("file") {
		if err := _body.applyFile("file", cmd.String("file"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("metadata") {
		if err := _body.applyDoc("metadata", []string{"metadata"}, cmd.String("metadata"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("spec") {
		if err := _body.applyDoc("spec", []string{"spec"}, cmd.String("spec"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("adapter") {
		if err := _body.applyUnionFlag(unionSpec{Flag: "adapter", Path: []string{"spec", "adapter"}, Discriminator: "type", Required: false, Inferable: true, Arms: []unionArm{{Tag: "mcp", Keys: []string{"mcp"}, Init: []string{"mcp"}}, {Tag: "http", Keys: []string{"http"}, Init: []string{"http"}}, {Tag: "openapi", Keys: []string{"openapi"}, Init: []string{}}, {Tag: "bare", Keys: []string{"bare"}, Init: []string{"bare"}}}}, cmd.String("adapter"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp") {
		if err := _body.applyDoc("mcp", []string{"spec", "adapter", "mcp"}, cmd.String("mcp"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-include-tools") {
		if err := _body.applyDoc("mcp-include-tools", []string{"spec", "adapter", "mcp", "includeTools"}, cmd.String("mcp-include-tools"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-exclude-tools") {
		if err := _body.applyDoc("mcp-exclude-tools", []string{"spec", "adapter", "mcp", "excludeTools"}, cmd.String("mcp-exclude-tools"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-tool-approvals") {
		if err := _body.applyUnionFlag(unionSpec{Flag: "mcp-tool-approvals", Path: []string{"spec", "adapter", "mcp", "toolApprovals"}, Discriminator: "type", Required: false, Inferable: true, Parent: &unionParent{Path: []string{"spec", "adapter"}, Discriminator: "type", Tag: "mcp"}, Arms: []unionArm{{Tag: "always", Keys: []string{"always"}, Init: []string{}}, {Tag: "only", Keys: []string{"only"}, Init: []string{"only"}}}}, cmd.String("mcp-tool-approvals"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-tool-approvals-only") {
		if err := _body.applyDoc("mcp-tool-approvals-only", []string{"spec", "adapter", "mcp", "toolApprovals", "only"}, cmd.String("mcp-tool-approvals-only"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-just-in-time") {
		if err := _body.applyDoc("mcp-just-in-time", []string{"spec", "adapter", "mcp", "justInTime"}, cmd.String("mcp-just-in-time"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("http") {
		if err := _body.applyDoc("http", []string{"spec", "adapter", "http"}, cmd.String("http"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi") {
		if err := _body.applyUnionFlag(unionSpec{Flag: "openapi", Path: []string{"spec", "adapter", "openapi"}, Discriminator: "type", Required: false, Inferable: true, Parent: &unionParent{Path: []string{"spec", "adapter"}, Discriminator: "type", Tag: "openapi"}, Arms: []unionArm{{Tag: "url", Keys: []string{"url"}, Init: []string{}}, {Tag: "uploadId", Keys: []string{"uploadId"}, Init: []string{}}}}, cmd.String("openapi"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi-include-tools") {
		if err := _body.applyDoc("openapi-include-tools", []string{"spec", "adapter", "openapi", "includeTools"}, cmd.String("openapi-include-tools"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi-exclude-tools") {
		if err := _body.applyDoc("openapi-exclude-tools", []string{"spec", "adapter", "openapi", "excludeTools"}, cmd.String("openapi-exclude-tools"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi-tool-approvals") {
		if err := _body.applyUnionFlag(unionSpec{Flag: "openapi-tool-approvals", Path: []string{"spec", "adapter", "openapi", "toolApprovals"}, Discriminator: "type", Required: false, Inferable: true, Parent: &unionParent{Path: []string{"spec", "adapter", "openapi"}, Discriminator: "type", Tag: "url"}, Arms: []unionArm{{Tag: "always", Keys: []string{"always"}, Init: []string{}}, {Tag: "only", Keys: []string{"only"}, Init: []string{"only"}}}}, cmd.String("openapi-tool-approvals"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi-tool-approvals-only") {
		if err := _body.applyDoc("openapi-tool-approvals-only", []string{"spec", "adapter", "openapi", "toolApprovals", "only"}, cmd.String("openapi-tool-approvals-only"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("bare") {
		if err := _body.applyDoc("bare", []string{"spec", "adapter", "bare"}, cmd.String("bare"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("name") {
		_v, err := stringArg("name", cmd.String("name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("name", []string{"metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("external-id") {
		_v, err := stringArg("external-id", cmd.String("external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("external-id", []string{"metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("label") {
		if err := _body.applyEntries("label", []string{"metadata", "labels"}, cmd.StringSlice("label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("description") {
		_v, err := stringArg("description", cmd.String("description"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("description", []string{"spec", "description"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-url") {
		_v, err := stringArg("mcp-url", cmd.String("mcp-url"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("mcp-url", []string{"spec", "adapter", "mcp", "url"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-header") {
		if err := _body.applyEntries("mcp-header", []string{"spec", "adapter", "mcp", "headers"}, cmd.StringSlice("mcp-header"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-include-tools-filter") {
		if err := _body.applyDocItems("mcp-include-tools-filter", []string{"spec", "adapter", "mcp", "includeTools", "filters"}, cmd.StringSlice("mcp-include-tools-filter")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-include-tools-operator") {
		_v, err := enumSpec{Values: []string{"OPERATOR_AND", "OPERATOR_OR"}, Short: []string{"and", "or"}}.parse("mcp-include-tools-operator", cmd.String("mcp-include-tools-operator"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("mcp-include-tools-operator", []string{"spec", "adapter", "mcp", "includeTools", "operator"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-exclude-tools-filter") {
		if err := _body.applyDocItems("mcp-exclude-tools-filter", []string{"spec", "adapter", "mcp", "excludeTools", "filters"}, cmd.StringSlice("mcp-exclude-tools-filter")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-exclude-tools-operator") {
		_v, err := enumSpec{Values: []string{"OPERATOR_AND", "OPERATOR_OR"}, Short: []string{"and", "or"}}.parse("mcp-exclude-tools-operator", cmd.String("mcp-exclude-tools-operator"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("mcp-exclude-tools-operator", []string{"spec", "adapter", "mcp", "excludeTools", "operator"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-tool-approvals-always") {
		if err := _body.set("mcp-tool-approvals-always", []string{"spec", "adapter", "mcp", "toolApprovals", "always"}, cmd.Bool("mcp-tool-approvals-always")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-tool-approvals-only-filter") {
		if err := _body.applyDocItems("mcp-tool-approvals-only-filter", []string{"spec", "adapter", "mcp", "toolApprovals", "only", "filters"}, cmd.StringSlice("mcp-tool-approvals-only-filter")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-tool-approvals-only-operator") {
		_v, err := enumSpec{Values: []string{"OPERATOR_AND", "OPERATOR_OR"}, Short: []string{"and", "or"}}.parse("mcp-tool-approvals-only-operator", cmd.String("mcp-tool-approvals-only-operator"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("mcp-tool-approvals-only-operator", []string{"spec", "adapter", "mcp", "toolApprovals", "only", "operator"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-just-in-time-enabled") {
		if err := _body.set("mcp-just-in-time-enabled", []string{"spec", "adapter", "mcp", "justInTime", "enabled"}, cmd.Bool("mcp-just-in-time-enabled")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-just-in-time-fail-objective-on-tool-list-error") {
		if err := _body.set("mcp-just-in-time-fail-objective-on-tool-list-error", []string{"spec", "adapter", "mcp", "justInTime", "failObjectiveOnToolListError"}, cmd.Bool("mcp-just-in-time-fail-objective-on-tool-list-error")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-elicitation-timeout") {
		_v, err := stringArg("mcp-elicitation-timeout", cmd.String("mcp-elicitation-timeout"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("mcp-elicitation-timeout", []string{"spec", "adapter", "mcp", "elicitationTimeout"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-task-timeout") {
		_v, err := stringArg("mcp-task-timeout", cmd.String("mcp-task-timeout"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("mcp-task-timeout", []string{"spec", "adapter", "mcp", "taskTimeout"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("mcp-skills-enabled") {
		if err := _body.set("mcp-skills-enabled", []string{"spec", "adapter", "mcp", "skillsEnabled"}, cmd.Bool("mcp-skills-enabled")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("http-base-url") {
		_v, err := stringArg("http-base-url", cmd.String("http-base-url"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("http-base-url", []string{"spec", "adapter", "http", "baseUrl"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("http-header") {
		if err := _body.applyEntries("http-header", []string{"spec", "adapter", "http", "headers"}, cmd.StringSlice("http-header"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi-url") {
		_v, err := stringArg("openapi-url", cmd.String("openapi-url"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("openapi-url", []string{"spec", "adapter", "openapi", "url"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi-header") {
		if err := _body.applyEntries("openapi-header", []string{"spec", "adapter", "openapi", "headers"}, cmd.StringSlice("openapi-header"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi-include-tools-filter") {
		if err := _body.applyDocItems("openapi-include-tools-filter", []string{"spec", "adapter", "openapi", "includeTools", "filters"}, cmd.StringSlice("openapi-include-tools-filter")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi-include-tools-operator") {
		_v, err := enumSpec{Values: []string{"OPERATOR_AND", "OPERATOR_OR"}, Short: []string{"and", "or"}}.parse("openapi-include-tools-operator", cmd.String("openapi-include-tools-operator"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("openapi-include-tools-operator", []string{"spec", "adapter", "openapi", "includeTools", "operator"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi-exclude-tools-filter") {
		if err := _body.applyDocItems("openapi-exclude-tools-filter", []string{"spec", "adapter", "openapi", "excludeTools", "filters"}, cmd.StringSlice("openapi-exclude-tools-filter")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi-exclude-tools-operator") {
		_v, err := enumSpec{Values: []string{"OPERATOR_AND", "OPERATOR_OR"}, Short: []string{"and", "or"}}.parse("openapi-exclude-tools-operator", cmd.String("openapi-exclude-tools-operator"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("openapi-exclude-tools-operator", []string{"spec", "adapter", "openapi", "excludeTools", "operator"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi-tool-approvals-always") {
		if err := _body.set("openapi-tool-approvals-always", []string{"spec", "adapter", "openapi", "toolApprovals", "always"}, cmd.Bool("openapi-tool-approvals-always")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi-tool-approvals-only-filter") {
		if err := _body.applyDocItems("openapi-tool-approvals-only-filter", []string{"spec", "adapter", "openapi", "toolApprovals", "only", "filters"}, cmd.StringSlice("openapi-tool-approvals-only-filter")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi-tool-approvals-only-operator") {
		_v, err := enumSpec{Values: []string{"OPERATOR_AND", "OPERATOR_OR"}, Short: []string{"and", "or"}}.parse("openapi-tool-approvals-only-operator", cmd.String("openapi-tool-approvals-only-operator"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("openapi-tool-approvals-only-operator", []string{"spec", "adapter", "openapi", "toolApprovals", "only", "operator"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi-base-url") {
		_v, err := stringArg("openapi-base-url", cmd.String("openapi-base-url"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("openapi-base-url", []string{"spec", "adapter", "openapi", "baseUrl"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi-server-name") {
		_v, err := stringArg("openapi-server-name", cmd.String("openapi-server-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("openapi-server-name", []string{"spec", "adapter", "openapi", "serverName"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("openapi-upload-id") {
		_v, err := stringArg("openapi-upload-id", cmd.String("openapi-upload-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("openapi-upload-id", []string{"spec", "adapter", "openapi", "uploadId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("bare-content-timeout") {
		_v, err := stringArg("bare-content-timeout", cmd.String("bare-content-timeout"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("bare-content-timeout", []string{"spec", "adapter", "bare", "contentTimeout"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("secret") {
		if err := _body.applyShorthandItems("secret", []string{"spec", "secrets"}, cmd.StringSlice("secret"), shorthandSpec{Fields: []shorthandField{{Wire: "name", Key: "name", Kind: scalarString, Enum: nil, Required: true}, {Wire: "value", Key: "value", Kind: scalarString, Enum: nil, Required: false}}, PairKey: "name", PairValue: "value"}); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("update-mask") {
		_v, err := stringArg("update-mask", cmd.String("update-mask"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("update-mask", []string{"updateMask"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if err := _body.resolveUnion(unionSpec{Flag: "adapter", Path: []string{"spec", "adapter"}, Discriminator: "type", Required: false, Inferable: true, Arms: []unionArm{{Tag: "mcp", Keys: []string{"mcp"}, Init: []string{"mcp"}}, {Tag: "http", Keys: []string{"http"}, Init: []string{"http"}}, {Tag: "openapi", Keys: []string{"openapi"}, Init: []string{}}, {Tag: "bare", Keys: []string{"bare"}, Init: []string{"bare"}}}}); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	if err := _body.resolveUnion(unionSpec{Flag: "mcp-tool-approvals", Path: []string{"spec", "adapter", "mcp", "toolApprovals"}, Discriminator: "type", Required: false, Inferable: true, Parent: &unionParent{Path: []string{"spec", "adapter"}, Discriminator: "type", Tag: "mcp"}, Arms: []unionArm{{Tag: "always", Keys: []string{"always"}, Init: []string{}}, {Tag: "only", Keys: []string{"only"}, Init: []string{"only"}}}}); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	if err := _body.resolveUnion(unionSpec{Flag: "openapi", Path: []string{"spec", "adapter", "openapi"}, Discriminator: "type", Required: false, Inferable: true, Parent: &unionParent{Path: []string{"spec", "adapter"}, Discriminator: "type", Tag: "openapi"}, Arms: []unionArm{{Tag: "url", Keys: []string{"url"}, Init: []string{}}, {Tag: "uploadId", Keys: []string{"uploadId"}, Init: []string{}}}}); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	if err := _body.resolveUnion(unionSpec{Flag: "openapi-tool-approvals", Path: []string{"spec", "adapter", "openapi", "toolApprovals"}, Discriminator: "type", Required: false, Inferable: true, Parent: &unionParent{Path: []string{"spec", "adapter", "openapi"}, Discriminator: "type", Tag: "url"}, Arms: []unionArm{{Tag: "always", Keys: []string{"always"}, Init: []string{}}, {Tag: "only", Keys: []string{"only"}, Init: []string{"only"}}}}); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	if err := _body.resolveUnion(unionSpec{Flag: "openapi-tool-approvals", Path: []string{"spec", "adapter", "openapi", "toolApprovals"}, Discriminator: "type", Required: false, Inferable: true, Parent: &unionParent{Path: []string{"spec", "adapter", "openapi"}, Discriminator: "type", Tag: "uploadId"}, Arms: []unionArm{{Tag: "always", Keys: []string{"always"}, Init: []string{}}, {Tag: "only", Keys: []string{"only"}, Init: []string{"only"}}}}); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	// A partial update names the paths it changes; a mask supplied
	// by flag or document wins.
	if _, _given := _body.lookup([]string{"updateMask"}); !_given {
		if _mask := _body.updateMask("updateMask"); _mask != "" {
			_ = _body.set("update-mask", []string{"updateMask"}, _mask)
		}
	}
	if err := _body.finish(_schema, map[string]string{"metadata": "--metadata", "metadata.name": "--name", "metadata.externalId": "--external-id", "metadata.labels": "--label", "spec": "--spec", "spec.description": "--description", "spec.adapter": "--adapter", "spec.adapter.mcp": "--mcp", "spec.adapter.mcp.url": "--mcp-url", "spec.adapter.mcp.headers": "--mcp-header", "spec.adapter.mcp.includeTools": "--mcp-include-tools", "spec.adapter.mcp.includeTools.filters": "--mcp-include-tools-filter", "spec.adapter.mcp.includeTools.operator": "--mcp-include-tools-operator", "spec.adapter.mcp.excludeTools": "--mcp-exclude-tools", "spec.adapter.mcp.excludeTools.filters": "--mcp-exclude-tools-filter", "spec.adapter.mcp.excludeTools.operator": "--mcp-exclude-tools-operator", "spec.adapter.mcp.toolApprovals": "--mcp-tool-approvals", "spec.adapter.mcp.toolApprovals.always": "--mcp-tool-approvals-always", "spec.adapter.mcp.toolApprovals.only": "--mcp-tool-approvals-only", "spec.adapter.mcp.toolApprovals.only.filters": "--mcp-tool-approvals-only-filter", "spec.adapter.mcp.toolApprovals.only.operator": "--mcp-tool-approvals-only-operator", "spec.adapter.mcp.justInTime": "--mcp-just-in-time", "spec.adapter.mcp.justInTime.enabled": "--mcp-just-in-time-enabled", "spec.adapter.mcp.justInTime.failObjectiveOnToolListError": "--mcp-just-in-time-fail-objective-on-tool-list-error", "spec.adapter.mcp.elicitationTimeout": "--mcp-elicitation-timeout", "spec.adapter.mcp.taskTimeout": "--mcp-task-timeout", "spec.adapter.mcp.skillsEnabled": "--mcp-skills-enabled", "spec.adapter.http": "--http", "spec.adapter.http.baseUrl": "--http-base-url", "spec.adapter.http.headers": "--http-header", "spec.adapter.openapi": "--openapi", "spec.adapter.openapi.url": "--openapi-url", "spec.adapter.openapi.headers": "--openapi-header", "spec.adapter.openapi.includeTools": "--openapi-include-tools", "spec.adapter.openapi.includeTools.filters": "--openapi-include-tools-filter", "spec.adapter.openapi.includeTools.operator": "--openapi-include-tools-operator", "spec.adapter.openapi.excludeTools": "--openapi-exclude-tools", "spec.adapter.openapi.excludeTools.filters": "--openapi-exclude-tools-filter", "spec.adapter.openapi.excludeTools.operator": "--openapi-exclude-tools-operator", "spec.adapter.openapi.toolApprovals": "--openapi-tool-approvals", "spec.adapter.openapi.toolApprovals.always": "--openapi-tool-approvals-always", "spec.adapter.openapi.toolApprovals.only": "--openapi-tool-approvals-only", "spec.adapter.openapi.toolApprovals.only.filters": "--openapi-tool-approvals-only-filter", "spec.adapter.openapi.toolApprovals.only.operator": "--openapi-tool-approvals-only-operator", "spec.adapter.openapi.baseUrl": "--openapi-base-url", "spec.adapter.openapi.serverName": "--openapi-server-name", "spec.adapter.openapi.uploadId": "--openapi-upload-id", "spec.adapter.bare": "--bare", "spec.adapter.bare.contentTimeout": "--bare-content-timeout", "spec.secrets": "--secret", "updateMask": "--update-mask"}, _strict); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	_ = _rawBody
	for _k, _v := range _body.body {
		values[_k] = _v
	}
	if err := decodeParams(values, &out.Params); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	out.Body = _body.body
	return nil
}
