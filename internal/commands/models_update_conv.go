package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaModelsUpdate = "{\"$defs\":{\"CapabilityReasoningMode\":{\"enum\":[\"MODE_ADAPTIVE\",\"MODE_BUDGET\"],\"enumShort\":{\"adaptive\":\"MODE_ADAPTIVE\",\"budget\":\"MODE_BUDGET\"},\"type\":\"string\"},\"Capability_Caching\":{\"properties\":{},\"type\":\"object\"},\"Capability_MaxOutputTokens\":{\"properties\":{},\"type\":\"object\"},\"Capability_MidConversationTools\":{\"properties\":{},\"type\":\"object\"},\"Capability_Reasoning\":{\"properties\":{\"mode\":{\"$ref\":\"CapabilityReasoningMode\",\"description\":\"How reasoning is enabled for this model. Catalog data used to decide\\n whether thinking is requested for objective iterations on this model.\"}},\"required\":[\"mode\"],\"type\":\"object\"},\"Capability_StopSequences\":{\"properties\":{\"limit\":{\"description\":\"Maximum number of stop sequences the model accepts per request.\\n 0 means the provider imposes no meaningful limit.\",\"type\":\"integer\"}},\"required\":[\"limit\"],\"type\":\"object\"},\"Capability_Streaming\":{\"properties\":{},\"type\":\"object\"},\"Capability_StructuredOutput\":{\"properties\":{},\"type\":\"object\"},\"Capability_Temperature\":{\"properties\":{},\"type\":\"object\"},\"Capability_TopK\":{\"properties\":{},\"type\":\"object\"},\"Capability_TopP\":{\"properties\":{},\"type\":\"object\"},\"ModelPricingOverride\":{\"properties\":{\"cachedInputPricePerMillionTokens\":{\"description\":\"Override for cached input token price, in cents per million tokens.\",\"type\":\"string\"},\"inputPricePerMillionTokens\":{\"description\":\"Override for input token price, in cents per million tokens.\",\"type\":\"string\"},\"outputPricePerMillionTokens\":{\"description\":\"Override for output token price, in cents per million tokens.\",\"type\":\"string\"}},\"type\":\"object\"},\"ModelSpec\":{\"properties\":{\"cachedInputPricePerMillionTokens\":{\"description\":\"Cost per million input tokens served from the provider's prompt cache, in\\n cents (e.g., 30 = $0.30). Cached tokens are a subset of the input tokens\\n and are billed at this rate instead of the input rate. Zero means the rate\\n is not known and cached tokens are costed at the input rate. Effective\\n price on reads, see input_price_per_million_tokens.\",\"type\":\"string\"},\"capabilities\":{\"description\":\"The inference knobs this model supports. Catalog data; drives which\\n ModelConfig fields a variation on this model may set. Reasoning support\\n (and its mode) lives here too, as the \\\"reasoning\\\" capability.\",\"items\":{\"$ref\":\"ModelSpec_Capability\"},\"type\":\"array\"},\"family\":{\"description\":\"The model family (e.g., \\\"claude-sonnet-4.6\\\", \\\"gpt-5.4\\\", \\\"gemini-2.5-flash\\\")\",\"type\":\"string\"},\"inputPricePerMillionTokens\":{\"description\":\"Cost per million input tokens in cents (e.g., 300 = $3.00). On reads this\\n is the effective price: the catalog price unless\\n Model.pricing_override replaces it. Writes only apply to manually\\n entered models; use UpdateModel's pricing_override paths to override a\\n synced model's price.\",\"type\":\"string\"},\"maxInputTokens\":{\"description\":\"Maximum input tokens. Required for LLMs, zero if unknown for decision models.\",\"type\":\"integer\"},\"maxOutputTokens\":{\"description\":\"Maximum output tokens. Required for LLMs, zero if unused for decision models.\",\"type\":\"integer\"},\"outputPricePerMillionTokens\":{\"description\":\"Cost per million output tokens in cents (e.g., 1500 = $15.00). Effective\\n price on reads, see input_price_per_million_tokens.\",\"type\":\"string\"},\"provider\":{\"description\":\"The model provider (e.g., \\\"anthropic\\\", \\\"openai\\\", \\\"google\\\")\",\"type\":\"string\"},\"providerModelId\":{\"description\":\"The identifier the provider expects in inference requests, exactly as the\\n provider spells it: an OpenAI model name, a Vertex publisher model\\n resource, a Bedrock inference-profile ID or ARN, or an OpenAI-compatible\\n endpoint's model ID. Distinct from metadata.external_id, which is\\n Cadenya's slug. Language models are verified with a minimal completion\\n on creation and whenever the identifier changes.\",\"type\":\"string\"},\"type\":{\"$ref\":\"ModelSpecType\",\"description\":\"Defaults to TYPE_LLM. Only language models can run agent variations.\"}},\"required\":[\"provider\",\"family\",\"maxInputTokens\",\"maxOutputTokens\",\"inputPricePerMillionTokens\",\"outputPricePerMillionTokens\",\"capabilities\",\"providerModelId\"],\"type\":\"object\"},\"ModelSpecType\":{\"enum\":[\"TYPE_LLM\",\"TYPE_DECISION\"],\"enumShort\":{\"decision\":\"TYPE_DECISION\",\"llm\":\"TYPE_LLM\"},\"type\":\"string\"},\"ModelSpec_Capability\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"ModelSpec_Capability_Temperature\"},{\"$ref\":\"ModelSpec_Capability_TopP\"},{\"$ref\":\"ModelSpec_Capability_TopK\"},{\"$ref\":\"ModelSpec_Capability_StopSequences\"},{\"$ref\":\"ModelSpec_Capability_MaxOutputTokens\"},{\"$ref\":\"ModelSpec_Capability_Reasoning\"},{\"$ref\":\"ModelSpec_Capability_Caching\"},{\"$ref\":\"ModelSpec_Capability_Streaming\"},{\"$ref\":\"ModelSpec_Capability_MidConversationTools\"},{\"$ref\":\"ModelSpec_Capability_StructuredOutput\"}]},\"ModelSpec_Capability_Caching\":{\"properties\":{\"caching\":{\"$ref\":\"Capability_Caching\"},\"type\":{\"const\":\"caching\"}},\"required\":[\"type\",\"caching\"],\"type\":\"object\"},\"ModelSpec_Capability_MaxOutputTokens\":{\"properties\":{\"maxOutputTokens\":{\"$ref\":\"Capability_MaxOutputTokens\"},\"type\":{\"const\":\"maxOutputTokens\"}},\"required\":[\"type\",\"maxOutputTokens\"],\"type\":\"object\"},\"ModelSpec_Capability_MidConversationTools\":{\"properties\":{\"midConversationTools\":{\"$ref\":\"Capability_MidConversationTools\"},\"type\":{\"const\":\"midConversationTools\"}},\"required\":[\"type\",\"midConversationTools\"],\"type\":\"object\"},\"ModelSpec_Capability_Reasoning\":{\"properties\":{\"reasoning\":{\"$ref\":\"Capability_Reasoning\"},\"type\":{\"const\":\"reasoning\"}},\"required\":[\"type\",\"reasoning\"],\"type\":\"object\"},\"ModelSpec_Capability_StopSequences\":{\"properties\":{\"stopSequences\":{\"$ref\":\"Capability_StopSequences\"},\"type\":{\"const\":\"stopSequences\"}},\"required\":[\"type\",\"stopSequences\"],\"type\":\"object\"},\"ModelSpec_Capability_Streaming\":{\"properties\":{\"streaming\":{\"$ref\":\"Capability_Streaming\"},\"type\":{\"const\":\"streaming\"}},\"required\":[\"type\",\"streaming\"],\"type\":\"object\"},\"ModelSpec_Capability_StructuredOutput\":{\"properties\":{\"structuredOutput\":{\"$ref\":\"Capability_StructuredOutput\"},\"type\":{\"const\":\"structuredOutput\"}},\"required\":[\"type\",\"structuredOutput\"],\"type\":\"object\"},\"ModelSpec_Capability_Temperature\":{\"properties\":{\"temperature\":{\"$ref\":\"Capability_Temperature\"},\"type\":{\"const\":\"temperature\"}},\"required\":[\"type\",\"temperature\"],\"type\":\"object\"},\"ModelSpec_Capability_TopK\":{\"properties\":{\"topK\":{\"$ref\":\"Capability_TopK\"},\"type\":{\"const\":\"topK\"}},\"required\":[\"type\",\"topK\"],\"type\":\"object\"},\"ModelSpec_Capability_TopP\":{\"properties\":{\"topP\":{\"$ref\":\"Capability_TopP\"},\"type\":{\"const\":\"topP\"}},\"required\":[\"type\",\"topP\"],\"type\":\"object\"},\"UpdateResourceMetadata\":{\"properties\":{\"externalId\":{\"description\":\"External ID for the resource (e.g., a workflow ID from an external system)\",\"type\":\"string\"},\"labels\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Key-value pairs for categorization and filtering. Values are 0-63\\n alphanumeric characters with \\\"-\\\", \\\"_\\\", or \\\".\\\" allowed between; keys\\n follow the same shape and additionally accept an optional DNS-subdomain\\n prefix (e.g. \\\"cadenya.com/\\\") of at most 253 characters.\\n Examples: {\\\"environment\\\": \\\"production\\\", \\\"team\\\": \\\"platform\\\", \\\"version\\\": \\\"v2\\\"}\",\"type\":\"object\"},\"name\":{\"description\":\"Human-readable name for the resource (e.g., \\\"Customer Support Agent\\\", \\\"Email Tool\\\")\",\"type\":\"string\"}},\"required\":[\"name\"],\"type\":\"object\"}},\"properties\":{\"metadata\":{\"$ref\":\"UpdateResourceMetadata\"},\"pricingOverride\":{\"$ref\":\"ModelPricingOverride\"},\"spec\":{\"$ref\":\"ModelSpec\"},\"updateMask\":{\"type\":\"string\"}},\"type\":\"object\"}"

// ModelsUpdateConversion is the typed request produced from one urfave command.
type ModelsUpdateConversion struct {
	Params sdk.ModelUpdateParams
	Body   any
}

// ConvertModelsUpdate reads urfave values according to Redwood's operation IR.
func ConvertModelsUpdate(cmd *cli.Command, out *ModelsUpdateConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	_schema := parseBodySchema(bodySchemaModelsUpdate)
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
	if cmd.IsSet("pricing-override") {
		if err := _body.applyDoc("pricing-override", []string{"pricingOverride"}, cmd.String("pricing-override"), _schema, _strict); err != nil {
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
	if cmd.IsSet("type") {
		_v, err := enumSpec{Values: []string{"TYPE_LLM", "TYPE_DECISION"}, Short: []string{"llm", "decision"}}.parse("type", cmd.String("type"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("type", []string{"spec", "type"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("provider") {
		_v, err := stringArg("provider", cmd.String("provider"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("provider", []string{"spec", "provider"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("family") {
		_v, err := stringArg("family", cmd.String("family"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("family", []string{"spec", "family"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("max-input-tokens") {
		if err := _body.set("max-input-tokens", []string{"spec", "maxInputTokens"}, cmd.Int32("max-input-tokens")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("max-output-tokens") {
		if err := _body.set("max-output-tokens", []string{"spec", "maxOutputTokens"}, cmd.Int32("max-output-tokens")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("input-price-per-million-tokens") {
		_v, err := stringArg("input-price-per-million-tokens", cmd.String("input-price-per-million-tokens"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("input-price-per-million-tokens", []string{"spec", "inputPricePerMillionTokens"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("output-price-per-million-tokens") {
		_v, err := stringArg("output-price-per-million-tokens", cmd.String("output-price-per-million-tokens"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("output-price-per-million-tokens", []string{"spec", "outputPricePerMillionTokens"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("cached-input-price-per-million-tokens") {
		_v, err := stringArg("cached-input-price-per-million-tokens", cmd.String("cached-input-price-per-million-tokens"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("cached-input-price-per-million-tokens", []string{"spec", "cachedInputPricePerMillionTokens"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("capability") {
		if err := _body.applyDocItems("capability", []string{"spec", "capabilities"}, cmd.StringSlice("capability")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("provider-model-id") {
		_v, err := stringArg("provider-model-id", cmd.String("provider-model-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("provider-model-id", []string{"spec", "providerModelId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("pricing-override-input-price-per-million-tokens") {
		_v, err := stringArg("pricing-override-input-price-per-million-tokens", cmd.String("pricing-override-input-price-per-million-tokens"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("pricing-override-input-price-per-million-tokens", []string{"pricingOverride", "inputPricePerMillionTokens"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("pricing-override-output-price-per-million-tokens") {
		_v, err := stringArg("pricing-override-output-price-per-million-tokens", cmd.String("pricing-override-output-price-per-million-tokens"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("pricing-override-output-price-per-million-tokens", []string{"pricingOverride", "outputPricePerMillionTokens"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("pricing-override-cached-input-price-per-million-tokens") {
		_v, err := stringArg("pricing-override-cached-input-price-per-million-tokens", cmd.String("pricing-override-cached-input-price-per-million-tokens"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("pricing-override-cached-input-price-per-million-tokens", []string{"pricingOverride", "cachedInputPricePerMillionTokens"}, _v); err != nil {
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
	// A partial update names the paths it changes; a mask supplied
	// by flag or document wins.
	if _, _given := _body.lookup([]string{"updateMask"}); !_given {
		if _mask := _body.updateMask("updateMask"); _mask != "" {
			_ = _body.set("update-mask", []string{"updateMask"}, _mask)
		}
	}
	if err := _body.finish(_schema, map[string]string{"metadata": "--metadata", "metadata.name": "--name", "metadata.externalId": "--external-id", "metadata.labels": "--label", "spec": "--spec", "spec.type": "--type", "spec.provider": "--provider", "spec.family": "--family", "spec.maxInputTokens": "--max-input-tokens", "spec.maxOutputTokens": "--max-output-tokens", "spec.inputPricePerMillionTokens": "--input-price-per-million-tokens", "spec.outputPricePerMillionTokens": "--output-price-per-million-tokens", "spec.cachedInputPricePerMillionTokens": "--cached-input-price-per-million-tokens", "spec.capabilities": "--capability", "spec.providerModelId": "--provider-model-id", "pricingOverride": "--pricing-override", "pricingOverride.inputPricePerMillionTokens": "--pricing-override-input-price-per-million-tokens", "pricingOverride.outputPricePerMillionTokens": "--pricing-override-output-price-per-million-tokens", "pricingOverride.cachedInputPricePerMillionTokens": "--pricing-override-cached-input-price-per-million-tokens", "updateMask": "--update-mask"}, _strict); err != nil {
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
