package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaRevisionsCreate = "{\"$defs\":{\"AIProviderConfig\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"AIProviderConfig_Openrouter\"},{\"$ref\":\"AIProviderConfig_Openai\"},{\"$ref\":\"AIProviderConfig_OpenaiCompatible\"},{\"$ref\":\"AIProviderConfig_Vertex\"},{\"$ref\":\"AIProviderConfig_Bedrock\"}]},\"AIProviderConfig_Bedrock\":{\"properties\":{\"bedrock\":{\"$ref\":\"BedrockConfig\"},\"type\":{\"const\":\"bedrock\"}},\"required\":[\"type\",\"bedrock\"],\"type\":\"object\"},\"AIProviderConfig_Openai\":{\"properties\":{\"openai\":{\"$ref\":\"OpenAIConfig\"},\"type\":{\"const\":\"openai\"}},\"required\":[\"type\",\"openai\"],\"type\":\"object\"},\"AIProviderConfig_OpenaiCompatible\":{\"properties\":{\"openaiCompatible\":{\"$ref\":\"OpenAICompatibleConfig\"},\"type\":{\"const\":\"openaiCompatible\"}},\"required\":[\"type\",\"openaiCompatible\"],\"type\":\"object\"},\"AIProviderConfig_Openrouter\":{\"properties\":{\"openrouter\":{\"$ref\":\"OpenRouterConfig\"},\"type\":{\"const\":\"openrouter\"}},\"required\":[\"type\",\"openrouter\"],\"type\":\"object\"},\"AIProviderConfig_Vertex\":{\"properties\":{\"type\":{\"const\":\"vertex\"},\"vertex\":{\"$ref\":\"VertexConfig\"}},\"required\":[\"type\",\"vertex\"],\"type\":\"object\"},\"AIProviderCredential\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"AIProviderCredential_ApiKey\"},{\"$ref\":\"AIProviderCredential_Headers\"},{\"$ref\":\"AIProviderCredential_GoogleServiceAccount\"},{\"$ref\":\"AIProviderCredential_AwsAccessKey\"}]},\"AIProviderCredential_ApiKey\":{\"properties\":{\"apiKey\":{\"$ref\":\"CredentialAPIKey\",\"description\":\"Single API key (OpenRouter, OpenAI, Anthropic, Gemini, and most others).\"},\"type\":{\"const\":\"apiKey\"}},\"required\":[\"type\",\"apiKey\"],\"type\":\"object\"},\"AIProviderCredential_AwsAccessKey\":{\"properties\":{\"awsAccessKey\":{\"$ref\":\"CredentialAWSAccessKey\",\"description\":\"AWS access credentials for Bedrock SigV4 authentication.\"},\"type\":{\"const\":\"awsAccessKey\"}},\"required\":[\"type\",\"awsAccessKey\"],\"type\":\"object\"},\"AIProviderCredential_GoogleServiceAccount\":{\"properties\":{\"googleServiceAccount\":{\"$ref\":\"CredentialGoogleServiceAccount\",\"description\":\"Google service-account JSON for Vertex AI. The server accepts only the\\n service_account credential type and never writes the JSON to plaintext\\n storage.\"},\"type\":{\"const\":\"googleServiceAccount\"}},\"required\":[\"type\",\"googleServiceAccount\"],\"type\":\"object\"},\"AIProviderCredential_Headers\":{\"properties\":{\"headers\":{\"$ref\":\"CredentialHeaders\",\"description\":\"Arbitrary auth headers, for generic endpoints that authenticate with a\\n custom header rather than a bearer key (pairs with the OpenAI-compatible\\n provider).\"},\"type\":{\"const\":\"headers\"}},\"required\":[\"type\",\"headers\"],\"type\":\"object\"},\"AIProviderKey\":{\"properties\":{\"metadata\":{\"$ref\":\"ResourceMetadata\"},\"spec\":{\"$ref\":\"AIProviderKeySpec\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"},\"AIProviderKeySpec\":{\"properties\":{\"config\":{\"$ref\":\"AIProviderConfig\",\"description\":\"Non-secret, provider-specific settings (OpenAI org/project, OpenRouter\\n region, OpenAI-compatible base URL, Vertex project/location, or Bedrock\\n Region). The set case must correspond to `provider`. Returned on reads.\\n Optional for providers that have usable defaults.\"},\"credentials\":{\"$ref\":\"AIProviderCredential\",\"description\":\"The provider credential. Accepted on create/update; never populated in\\n responses (the server returns an empty value to avoid leaking the secret).\"},\"provider\":{\"$ref\":\"AiProviderKeySpecProvider\",\"description\":\"The AI provider this key authenticates against.\"}},\"type\":\"object\"},\"Agent\":{\"properties\":{\"metadata\":{\"$ref\":\"ResourceMetadata\",\"description\":\"Resource metadata\"},\"spec\":{\"$ref\":\"AgentSpec\",\"description\":\"Agent specification\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"},\"AgentJudge\":{\"properties\":{\"info\":{\"$ref\":\"AgentJudgeInfo\"},\"metadata\":{\"$ref\":\"ResourceMetadata\"},\"spec\":{\"$ref\":\"AgentJudgeSpec\"}},\"required\":[\"metadata\",\"spec\",\"info\"],\"type\":\"object\"},\"AgentJudgeInfo\":{\"properties\":{\"agentId\":{\"type\":\"string\"},\"models\":{\"items\":{\"$ref\":\"ResourceMetadata\"},\"type\":\"array\"}},\"required\":[\"agentId\",\"models\"],\"type\":\"object\"},\"AgentJudgeRubric\":{\"properties\":{\"criterion\":{\"type\":\"string\"},\"flagBelow\":{\"type\":\"integer\"},\"levels\":{\"items\":{\"$ref\":\"AgentJudgeRubric_Level\"},\"type\":\"array\"},\"notApplicable\":{\"type\":\"string\"}},\"required\":[\"criterion\",\"levels\",\"flagBelow\"],\"type\":\"object\"},\"AgentJudgeRubric_Level\":{\"properties\":{\"description\":{\"type\":\"string\"},\"name\":{\"type\":\"string\"}},\"required\":[\"name\",\"description\"],\"type\":\"object\"},\"AgentJudgeSpec\":{\"properties\":{\"modelConfigs\":{\"items\":{\"$ref\":\"AgentVariationSpec_ModelConfig\"},\"type\":\"array\"},\"rubric\":{\"$ref\":\"AgentJudgeRubric\"},\"trigger\":{\"$ref\":\"AgentJudgeTrigger\"}},\"required\":[\"trigger\",\"rubric\",\"modelConfigs\"],\"type\":\"object\"},\"AgentJudgeTrigger\":{\"properties\":{\"maxJudgementsPerObjective\":{\"description\":\"Automatic runs only. Defaults to one per judge and source objective.\",\"type\":\"integer\"},\"samplingPercentage\":{\"type\":\"number\"},\"type\":{\"$ref\":\"AgentJudgeTriggerType\"}},\"required\":[\"type\"],\"type\":\"object\"},\"AgentJudgeTriggerType\":{\"enum\":[\"TYPE_MANUAL\",\"TYPE_IDLE\"],\"enumShort\":{\"idle\":\"TYPE_IDLE\",\"manual\":\"TYPE_MANUAL\"},\"type\":\"string\"},\"AgentPool\":{\"properties\":{\"metadata\":{\"$ref\":\"ResourceMetadata\"},\"spec\":{\"$ref\":\"AgentPoolSpec\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"},\"AgentPoolAssignment\":{\"properties\":{\"agentId\":{\"description\":\"Canonical ID of an agent in the pool's workspace.\",\"type\":\"string\"}},\"required\":[\"agentId\"],\"type\":\"object\"},\"AgentPoolSpec\":{\"properties\":{\"assignments\":{\"description\":\"Complete set of member agents, all in the pool's workspace. At least one\\n member is required. Order has no meaning; duplicate agent IDs are invalid.\",\"items\":{\"$ref\":\"AgentPoolAssignment\"},\"type\":\"array\"},\"description\":{\"description\":\"Describes when a calling agent should use this pool.\",\"type\":\"string\"},\"instructions\":{\"description\":\"Instructions for routing requests to an agent in the pool.\\n If empty, defaults to \\\"Which agent is best suited to handle this request?\\\".\",\"type\":\"string\"},\"state\":{\"additionalProperties\":{},\"description\":\"JSON Schema defining the input arguments for this pool's callable tool.\\n When the pool is assigned to an agent variation, this schema tells the LLM\\n what arguments to supply. The supplied arguments provide the context used\\n to route the request to an agent in the pool.\",\"type\":\"object\"}},\"required\":[\"description\",\"assignments\"],\"type\":\"object\"},\"AgentSchedule\":{\"properties\":{\"metadata\":{\"$ref\":\"ResourceMetadata\"},\"spec\":{\"$ref\":\"AgentScheduleSpec\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"},\"AgentScheduleSpec\":{\"properties\":{\"completionNotification\":{\"$ref\":\"AgentScheduleSpec_CompletionNotification\",\"description\":\"Who to notify when an objective this schedule created completes. Unset\\n sends nothing.\"},\"episodicMemoryKey\":{\"description\":\"The episodic memory key of every objective this schedule creates, the same\\n as ObjectiveEpisodicConfig.key. Schedules of one agent that set the same\\n key share memory with each other, and with the agent's other objectives\\n that use it and have no tenant or subject. When unset, the key is\\n `schedule:` followed by the schedule's ID, so each schedule has its own\\n memory. Changing it does not move memories already stored. Ignored while\\n the agent has enable_episodic_memory off.\",\"type\":\"string\"},\"firstUserMessage\":{\"description\":\"Optional explicit first user message passed to CreateObjective on each fire.\\n Becomes the first user message in the objective's chat history. When unset, the\\n fired objective defers to the selected variation's first_user_message_template.\",\"type\":\"string\"},\"firstUserMessageData\":{\"additionalProperties\":{},\"description\":\"Optional data rendered into the variation's first_user_message_template when\\n each fired objective is created. Separate from `system_prompt_data`, which\\n renders the system prompt template.\",\"type\":\"object\"},\"overlapPolicy\":{\"$ref\":\"AgentScheduleSpecOverlapPolicy\",\"description\":\"What to do when the previous run is still in flight. Defaults to SKIP.\"},\"schedule\":{\"$ref\":\"AgentScheduleSpec_Schedule\",\"description\":\"When to fire. Required.\"},\"systemPromptData\":{\"additionalProperties\":{},\"description\":\"Optional data rendered into the variation's system_prompt_template when each\\n fired objective is created. If the agent has a system_prompt_data_schema,\\n this must satisfy it.\",\"type\":\"object\"},\"variationId\":{\"description\":\"Optional explicit variation. When unset, the agent's variation_selection_mode\\n chooses per fire.\",\"type\":\"string\"}},\"required\":[\"schedule\"],\"type\":\"object\"},\"AgentScheduleSpecOverlapPolicy\":{\"enum\":[\"OVERLAP_POLICY_ALLOW\",\"OVERLAP_POLICY_SKIP\"],\"enumShort\":{\"allow\":\"OVERLAP_POLICY_ALLOW\",\"skip\":\"OVERLAP_POLICY_SKIP\"},\"type\":\"string\"},\"AgentScheduleSpec_CompletionNotification\":{\"properties\":{\"destinations\":{\"description\":\"Where to send the notification. The same destination may not be listed\\n twice.\",\"items\":{\"$ref\":\"NotificationDestination\"},\"type\":\"array\"},\"includeLastAssistantMessage\":{\"description\":\"Include the agent's last message in the notification, or its structured\\n output when the agent has an output definition. Off by default, because\\n it sends the objective's content outside Cadenya. Long messages are\\n shortened.\",\"type\":\"boolean\"}},\"required\":[\"destinations\"],\"type\":\"object\"},\"AgentScheduleSpec_Schedule\":{\"properties\":{\"calendars\":{\"description\":\"Wall-clock rules. May be empty if `intervals` is non-empty.\",\"items\":{\"$ref\":\"Schedule_Calendar\"},\"type\":\"array\"},\"intervals\":{\"description\":\"Duration-based rules. May be empty if `calendars` is non-empty.\",\"items\":{\"$ref\":\"Schedule_Interval\"},\"type\":\"array\"},\"timezone\":{\"description\":\"IANA tz name (e.g. \\\"America/New_York\\\"). Required. Applies to calendars;\\n intervals fire on wall-clock cadence anchored in this zone.\",\"type\":\"string\"}},\"type\":\"object\"},\"AgentSkillDetail\":{\"properties\":{\"metadata\":{\"$ref\":\"ResourceMetadata\"},\"spec\":{\"$ref\":\"AgentSkillSpec\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"},\"AgentSkillSpec\":{\"properties\":{\"description\":{\"description\":\"When to use the skill. Shown to the model next to the key.\",\"type\":\"string\"},\"frontmatter\":{\"$ref\":\"SkillFrontmatter\",\"description\":\"Optional fields of the Agent Skills format. They are stored and returned\\n unchanged and do not affect how the skill runs.\"},\"key\":{\"description\":\"What the model sees and passes to use the skill. 1 to 64 characters of\\n lowercase letters, digits and single hyphens, with no hyphen at either\\n end. Two skills of one agent may share a key, so that a variation can try\\n a replacement for a skill under the same key.\",\"type\":\"string\"}},\"required\":[\"key\",\"description\"],\"type\":\"object\"},\"AgentSpec\":{\"properties\":{\"alwaysIncludeSubjectMemories\":{\"description\":\"Always load the asserted subject's memories. Requires\\n enable_episodic_memory. When an objective asserts a subject:\\n\\n * Every memory layer this agent has for that subject loads into the\\n   cascade whatever its episodic key, followed by the agent's layers for\\n   the tenant that have no subject. Without this setting an objective\\n   reads only the layers with its own key or with no key. They rank below\\n   the objective's own memory_cascade references.\\n * The episodic_memory key becomes optional. Without one, the agent stores\\n   memories in its layer for (agent, tenant, subject),\\n   so it remembers the person across objectives with no key from the\\n   caller. With one, the keyed layer receives writes and the subject's\\n   other layers, including that keyless one, still load beneath it.\",\"type\":\"boolean\"},\"description\":{\"description\":\"Description of the agent's purpose\",\"type\":\"string\"},\"enableEpisodicMemory\":{\"description\":\"Enable episodic memory for objectives created for this agent.\\n When true, objective creation requires an episodic_memory key (unless\\n always_include_subject_memories covers it) and the system finds or creates\\n a memory layer for that (agent, tenant, subject, key), letting the agent\\n store and retrieve memories across objectives that share them.\\n Memory is agent-level so all variations of the agent share the same layers.\",\"type\":\"boolean\"},\"episodicMemoryTtl\":{\"description\":\"How long episodic memories should be retained.\\n Each new objective slides the layer's expiry forward by this duration, and\\n stored entries expire this long after they are written.\\n If not set, episodic memories are retained indefinitely.\\n A duration string in seconds, such as \\\"604800s\\\".\",\"type\":\"string\"},\"objectiveIdleTimeout\":{\"description\":\"Continuous time in WAITING before an objective becomes IDLE.\\n Defaults to three hours. Each objective keeps its creation-time setting.\",\"type\":\"string\"},\"outputDefinition\":{\"additionalProperties\":{},\"description\":\"Optional output definition for objectives created for this agent.\\n When provided, Cadenya will append a tool to that will be called by the LLM in use by the variant to extract information in the format provided here.\\n Use this option when you want structured data to be created by your objectives.\",\"type\":\"object\"},\"systemPromptDataSchema\":{\"additionalProperties\":{},\"description\":\"SystemPromptDataSchema enforces the shape of system_prompt_data when objectives are created. This is valuable when using liquid formatting in agent\\n variation system prompt templates. The schema is also used when the agent is attached as a sub-agent, as it becomes the tool's input parameter schema.\\n If omitted, the sub-agent schema will be loaded with a simple \\\"prompt\\\" free text string as its schema.\",\"type\":\"object\"},\"telemetry\":{\"$ref\":\"AgentTelemetryConfig\",\"description\":\"What this agent's objectives send to the workspace's telemetry\\n destinations. An objective keeps the setting its agent had when the\\n objective was created.\"},\"variationSelectionMode\":{\"$ref\":\"AgentSpecVariationSelectionMode\",\"description\":\"Controls how variations are automatically selected when creating objectives\\n Defaults to WEIGHTED when unspecified\"},\"webhookEventsUrl\":{\"description\":\"The URL that Cadenya will send events for any objective assigned to the agent.\",\"type\":\"string\"}},\"type\":\"object\"},\"AgentSpecVariationSelectionMode\":{\"enum\":[\"VARIATION_SELECTION_MODE_RANDOM\",\"VARIATION_SELECTION_MODE_WEIGHTED\"],\"enumShort\":{\"random\":\"VARIATION_SELECTION_MODE_RANDOM\",\"weighted\":\"VARIATION_SELECTION_MODE_WEIGHTED\"},\"type\":\"string\"},\"AgentTelemetryConfig\":{\"properties\":{\"contentCapture\":{\"$ref\":\"AgentTelemetryConfigContentCapture\",\"description\":\"How much content spans carry. Defaults to CONTENT_CAPTURE_METADATA.\"}},\"type\":\"object\"},\"AgentTelemetryConfigContentCapture\":{\"enum\":[\"CONTENT_CAPTURE_NONE\",\"CONTENT_CAPTURE_METADATA\",\"CONTENT_CAPTURE_FULL\"],\"enumShort\":{\"full\":\"CONTENT_CAPTURE_FULL\",\"metadata\":\"CONTENT_CAPTURE_METADATA\",\"none\":\"CONTENT_CAPTURE_NONE\"},\"type\":\"string\"},\"AgentVariation\":{\"properties\":{\"metadata\":{\"$ref\":\"ResourceMetadata\",\"description\":\"Resource metadata\"},\"spec\":{\"$ref\":\"AgentVariationSpec\",\"description\":\"Variation specification\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"},\"AgentVariationSpec\":{\"properties\":{\"assignments\":{\"description\":\"Complete set of assigned tools, tool sets, sub-agents, and agent pools. Order has no\\n meaning. Duplicate (target kind, canonical target ID) pairs are collapsed.\\n On create, omitted or empty means no assignments. On update, selecting\\n spec.assignments in update_mask replaces the entire set; empty clears it.\",\"items\":{\"$ref\":\"VariationAssignment\"},\"type\":\"array\"},\"compactionConfig\":{\"$ref\":\"AgentVariationSpec_CompactionConfig\",\"description\":\"Compaction configuration for managing context window limits during long-running objectives.\\n When not set, the system uses a default summarization strategy at 75% context window usage.\"},\"constraints\":{\"$ref\":\"AgentVariationSpec_Constraints\",\"description\":\"Execution constraints\"},\"description\":{\"description\":\"Human-readable description of what this variation does or when it should be used\",\"type\":\"string\"},\"firstUserMessageTemplate\":{\"description\":\"Liquid template for the first user message of objectives using this variation.\\n Rendered with CreateObjectiveRequest.first_user_message_data into\\n Objective.first_user_message, the first user message in the LLM chat history.\\n CreateObjectiveRequest.first_user_message, when set, overrides the rendered\\n result. If neither this template nor first_user_message is present, objective\\n creation is rejected with InvalidArgument.\",\"type\":\"string\"},\"modelConfig\":{\"$ref\":\"AgentVariationSpec_ModelConfig\",\"description\":\"Model configuration for this variation\"},\"progressiveDiscovery\":{\"$ref\":\"AgentVariationSpec_ProgressiveDiscovery\",\"description\":\"ProgressiveDiscovery is an optional config that, when set, will load a Cadenya provided tool that\\n can search for tools in the assigned tool sets or tools.\\n\\n Note: Sub-agents and agent pools are always loaded as tools regardless of this value.\"},\"skillAssignments\":{\"description\":\"Skills of the agent that this variation activates. Order has no meaning.\\n At most 32, each skill once, and no two with the same key: the key is\\n what the model uses to pick a skill. A skill of another agent is\\n InvalidArgument.\\n On create, omitted or empty means no skills. On update, selecting\\n spec.skill_assignments in update_mask replaces the entire list; empty\\n clears it.\",\"items\":{\"$ref\":\"VariationSkillAssignment\"},\"type\":\"array\"},\"subAgentEvents\":{\"$ref\":\"AgentVariationSpecSubAgentEvents\",\"description\":\"Which events of this agent's sub-agents appear on the event stream and\\n history of its own widget conversations. Unset means none.\\n\\n The setting covers the sub-agents an objective starts directly. A\\n sub-agent's own sub-agents surface only while every agent on the path\\n also sets it, and at the lowest level on that path. It is read when an\\n objective starts: changing it does not affect objectives already\\n running. A session that can see a sub-agent's event can also act on it\\n (approve or deny the tool call, answer the request for input).\"},\"systemPromptTemplate\":{\"description\":\"Liquid template for the system prompt of objectives using this variation.\\n Rendered with CreateObjectiveRequest.system_prompt_data into Objective.system_prompt.\",\"type\":\"string\"}},\"type\":\"object\"},\"AgentVariationSpecModelConfigReasoningEffort\":{\"enum\":[\"REASONING_EFFORT_NONE\",\"REASONING_EFFORT_LOW\",\"REASONING_EFFORT_MEDIUM\",\"REASONING_EFFORT_HIGH\"],\"enumShort\":{\"high\":\"REASONING_EFFORT_HIGH\",\"low\":\"REASONING_EFFORT_LOW\",\"medium\":\"REASONING_EFFORT_MEDIUM\",\"none\":\"REASONING_EFFORT_NONE\"},\"type\":\"string\"},\"AgentVariationSpecSubAgentEvents\":{\"enum\":[\"SUB_AGENT_EVENTS_NONE\",\"SUB_AGENT_EVENTS_INTERACTIVE\",\"SUB_AGENT_EVENTS_ALL\"],\"enumShort\":{\"all\":\"SUB_AGENT_EVENTS_ALL\",\"interactive\":\"SUB_AGENT_EVENTS_INTERACTIVE\",\"none\":\"SUB_AGENT_EVENTS_NONE\"},\"type\":\"string\"},\"AgentVariationSpec_CompactionConfig\":{\"properties\":{\"summarization\":{\"$ref\":\"CompactionConfig_SummarizationStrategy\",\"description\":\"Strategies — set one or more. When multiple are set, they execute in order:\\n tool_result_clearing → summarization.\\n When none are set, defaults to summarization with the system default prompt.\"},\"toolResultClearing\":{\"$ref\":\"CompactionConfig_ToolResultClearingStrategy\"},\"triggerThreshold\":{\"description\":\"Trigger threshold as a percentage of the model's context window (0.0 to 1.0).\\n When input tokens reach this percentage of the model's limit, compaction triggers.\\n Default: 0.75 (75%)\",\"type\":\"number\"}},\"type\":\"object\"},\"AgentVariationSpec_Constraints\":{\"properties\":{\"inactivityTimeout\":{\"description\":\"No longer enforced. Objectives are not timed out for inactivity: an\\n idle objective stays in its state until it is continued or cancelled.\\n The field is still accepted and stored so existing clients keep\\n working, but it has no effect. Between 1 minute and 24 hours when set,\\n expressed as a duration string in seconds (e.g. \\\"7200s\\\").\\n\\n SDKs represent this as a duration string, like AgentScheduleSpec.every,\\n rather than an integer.\",\"type\":\"string\"},\"maxSubObjectives\":{\"description\":\"The maximum number of sub-objectives that can be created. 0 means no limit.\",\"type\":\"integer\"},\"maxToolCalls\":{\"description\":\"The maximum number of tool calls that can be made. 0 means no limit.\",\"type\":\"integer\"}},\"type\":\"object\"},\"AgentVariationSpec_ModelConfig\":{\"properties\":{\"cachingEnabled\":{\"description\":\"Prompt/token caching. Requires the model's \\\"caching\\\" capability.\\n Presence-tracked tri-state: unset means the default — caching is ON\\n whenever the model has the capability; false opts this variation\\n out; true is an explicit opt-in (equivalent to unset).\",\"type\":\"boolean\"},\"maxOutputTokens\":{\"description\":\"Cap on output tokens per LLM call. Must not exceed the model's\\n spec.max_output_tokens. Requires the model's \\\"maxOutputTokens\\\"\\n capability.\",\"type\":\"integer\"},\"modelId\":{\"description\":\"The model identifier for the agent variation to use. Should be either the reference key (ai-provider.model-name) or the canonical model ID (e.g.: \\\"model_ABC123\\\")\",\"type\":\"string\"},\"reasoningEffort\":{\"$ref\":\"AgentVariationSpecModelConfigReasoningEffort\",\"description\":\"Reasoning effort. Requires the model's \\\"reasoning\\\" capability.\"},\"stopSequences\":{\"description\":\"Sequences that stop generation when produced. Empty means none.\\n No count cap here — providers impose their own limits (surfaced as\\n the \\\"stopSequences\\\" capability's `limit` on the model spec), and it\\n is the caller's responsibility to stay within the selected model's\\n limit. Requires the model's \\\"stopSequences\\\" capability.\",\"items\":{\"type\":\"string\"},\"type\":\"array\"},\"streamingEnabled\":{\"description\":\"Token streaming. Requires the model's \\\"streaming\\\" capability.\\n Presence-tracked tri-state: unset means the default — completions\\n stream whenever the model has the capability, so live streams that\\n set includeDeltas receive text as it is generated; false opts this\\n variation out (for example, for a provider credential that is not\\n allowed to stream); true is an explicit opt-in (equivalent to unset).\",\"type\":\"boolean\"},\"temperature\":{\"description\":\"Sampling temperature for model inference (0.0 to 1.0)\\n Lower values produce more deterministic outputs, higher values increase randomness.\\n Presence-tracked so a deliberate 0.0 (fully deterministic) is\\n distinguishable from unset.\",\"type\":\"number\"},\"topK\":{\"description\":\"Only sample from the top_k most likely tokens.\\n Requires the model's \\\"topK\\\" capability.\",\"type\":\"integer\"},\"topP\":{\"description\":\"Nucleus sampling: only tokens comprising the top_p probability mass\\n are considered. Requires the model's \\\"topP\\\" capability.\",\"type\":\"number\"}},\"required\":[\"modelId\"],\"type\":\"object\"},\"AgentVariationSpec_ProgressiveDiscovery\":{\"properties\":{\"hints\":{\"description\":\"Free-text guidance appended to the discoverable-tools appendix in the\\n system prompt. Hints steer the model's choice of tool names; they do not\\n filter or rank anything, because tool_search matches names exactly rather\\n than searching.\",\"items\":{\"type\":\"string\"},\"type\":\"array\"},\"maxTools\":{\"description\":\"The most tool names tool_search will load in a single call. Requesting more\\n than this returns an error telling the model to retry in smaller batches --\\n it is a per-call batch limit, not a ceiling on how many tools an objective\\n may end up with.\",\"type\":\"integer\"}},\"type\":\"object\"},\"AiProviderKeySpecProvider\":{\"enum\":[\"AI_PROVIDER_OPENROUTER\",\"AI_PROVIDER_OPENAI\",\"AI_PROVIDER_ANTHROPIC\",\"AI_PROVIDER_GEMINI\",\"AI_PROVIDER_OPENAI_COMPATIBLE\",\"AI_PROVIDER_VERTEX\",\"AI_PROVIDER_BEDROCK\",\"AI_PROVIDER_DEMO\"],\"enumShort\":{\"anthropic\":\"AI_PROVIDER_ANTHROPIC\",\"bedrock\":\"AI_PROVIDER_BEDROCK\",\"demo\":\"AI_PROVIDER_DEMO\",\"gemini\":\"AI_PROVIDER_GEMINI\",\"openai\":\"AI_PROVIDER_OPENAI\",\"openai-compatible\":\"AI_PROVIDER_OPENAI_COMPATIBLE\",\"openrouter\":\"AI_PROVIDER_OPENROUTER\",\"vertex\":\"AI_PROVIDER_VERTEX\"},\"type\":\"string\"},\"AutoModeConfig\":{\"properties\":{\"failureMessage\":{\"description\":\"Optional guidance returned to the agent when the decision thresholds fail.\\n When empty, a default denial message is used. Client errors never use this message.\",\"type\":\"string\"},\"passingMode\":{\"$ref\":\"AutoModeConfigPassingMode\"},\"questions\":{\"items\":{\"$ref\":\"AutoModeQuestion\"},\"type\":\"array\"}},\"required\":[\"questions\",\"passingMode\"],\"type\":\"object\"},\"AutoModeConfigPassingMode\":{\"enum\":[\"PASSING_MODE_ALL\",\"PASSING_MODE_NONE\",\"PASSING_MODE_MOST\"],\"enumShort\":{\"all\":\"PASSING_MODE_ALL\",\"most\":\"PASSING_MODE_MOST\",\"none\":\"PASSING_MODE_NONE\"},\"type\":\"string\"},\"AutoModeQuestion\":{\"properties\":{\"question\":{\"description\":\"Question is the prompt evaluated by the decision model.\",\"type\":\"string\"},\"threshold\":{\"description\":\"Threshold is the confidence score that the decision model must exceed to pass.\",\"type\":\"number\"}},\"required\":[\"question\",\"threshold\"],\"type\":\"object\"},\"BedrockConfig\":{\"properties\":{\"region\":{\"type\":\"string\"}},\"type\":\"object\"},\"CapabilityReasoningMode\":{\"enum\":[\"MODE_ADAPTIVE\",\"MODE_BUDGET\"],\"enumShort\":{\"adaptive\":\"MODE_ADAPTIVE\",\"budget\":\"MODE_BUDGET\"},\"type\":\"string\"},\"Capability_Caching\":{\"properties\":{},\"type\":\"object\"},\"Capability_MaxOutputTokens\":{\"properties\":{},\"type\":\"object\"},\"Capability_MidConversationTools\":{\"properties\":{},\"type\":\"object\"},\"Capability_Reasoning\":{\"properties\":{\"mode\":{\"$ref\":\"CapabilityReasoningMode\",\"description\":\"How reasoning is enabled for this model. Catalog data used to decide\\n whether thinking is requested for objective iterations on this model.\"}},\"required\":[\"mode\"],\"type\":\"object\"},\"Capability_StopSequences\":{\"properties\":{\"limit\":{\"description\":\"Maximum number of stop sequences the model accepts per request.\\n 0 means the provider imposes no meaningful limit.\",\"type\":\"integer\"}},\"required\":[\"limit\"],\"type\":\"object\"},\"Capability_Streaming\":{\"properties\":{},\"type\":\"object\"},\"Capability_StructuredOutput\":{\"properties\":{},\"type\":\"object\"},\"Capability_Temperature\":{\"properties\":{},\"type\":\"object\"},\"Capability_TopK\":{\"properties\":{},\"type\":\"object\"},\"Capability_TopP\":{\"properties\":{},\"type\":\"object\"},\"CompactionConfig_SummarizationStrategy\":{\"properties\":{\"instructions\":{\"description\":\"Custom instructions that guide what the summarizer preserves.\\n Replaces the default summarization prompt entirely.\\n Example: \\\"Preserve all code snippets, variable names, and technical decisions.\\\"\",\"type\":\"string\"}},\"type\":\"object\"},\"CompactionConfig_ToolResultClearingStrategy\":{\"properties\":{\"preserveRecentResults\":{\"description\":\"Number of most recent tool call results to keep intact.\\n Older tool results have their content replaced with \\\"[result cleared]\\\"\\n while preserving the assistant tool call message (function name, arguments).\\n Default: 2\",\"type\":\"integer\"}},\"type\":\"object\"},\"ConfigHttpRequestMethod\":{\"enum\":[\"GET\",\"POST\",\"PUT\",\"PATCH\",\"DELETE\"],\"enumShort\":{\"delete\":\"DELETE\",\"get\":\"GET\",\"patch\":\"PATCH\",\"post\":\"POST\",\"put\":\"PUT\"},\"type\":\"string\"},\"Config_Bare\":{\"properties\":{\"alwaysSetResult\":{\"description\":\"When set, the tool call's result is recorded immediately as this\\n fixed text instead of parking the call to wait for externally\\n supplied content. The tool_called event is still emitted. Useful for\\n tools whose dispatch is the intent (e.g. a frontend renders a\\n component from the call parameters) but whose LLM turn still needs\\n tool-result content.\",\"type\":\"string\"}},\"type\":\"object\"},\"Config_HTTP\":{\"properties\":{\"headers\":{\"additionalProperties\":{\"type\":\"string\"},\"type\":\"object\"},\"path\":{\"type\":\"string\"},\"query\":{\"type\":\"string\"},\"requestBodyContentType\":{\"type\":\"string\"},\"requestBodyTemplate\":{\"description\":\"These are only used when the request method is a POST, PUT, or PATCH\",\"type\":\"string\"},\"requestMethod\":{\"$ref\":\"ConfigHttpRequestMethod\"}},\"required\":[\"requestMethod\"],\"type\":\"object\"},\"Config_MCP\":{\"properties\":{\"annotations\":{\"$ref\":\"MCP_Annotations\",\"description\":\"Tool behavior annotations from the MCP server, captured during sync.\"}},\"type\":\"object\"},\"Config_OpenAPI\":{\"properties\":{\"method\":{\"type\":\"string\"},\"path\":{\"type\":\"string\"}},\"type\":\"object\"},\"CredentialAPIKey\":{\"properties\":{\"apiKey\":{\"type\":\"string\"}},\"type\":\"object\"},\"CredentialAWSAccessKey\":{\"properties\":{\"accessKeyId\":{\"type\":\"string\"},\"secretAccessKey\":{\"type\":\"string\"},\"sessionToken\":{\"type\":\"string\"}},\"type\":\"object\"},\"CredentialGoogleServiceAccount\":{\"properties\":{\"json\":{\"type\":\"string\"}},\"type\":\"object\"},\"CredentialHeaders\":{\"properties\":{\"headers\":{\"additionalProperties\":{\"type\":\"string\"},\"type\":\"object\"}},\"type\":\"object\"},\"EmailNotificationDestination\":{\"properties\":{\"address\":{\"description\":\"The address to send to. It must belong to a member of the workspace, and\\n is checked again at delivery: a member who has since been removed is not\\n sent anything.\",\"type\":\"string\"}},\"required\":[\"address\"],\"type\":\"object\"},\"MCP_Annotations\":{\"properties\":{\"destructiveHint\":{\"description\":\"If true, the tool may perform destructive updates to its environment.\\n Only meaningful when read_only_hint is false.\",\"type\":\"boolean\"},\"idempotentHint\":{\"description\":\"If true, calling the tool repeatedly with the same arguments has no\\n additional effect. Only meaningful when read_only_hint is false.\",\"type\":\"boolean\"},\"openWorldHint\":{\"description\":\"If true, the tool may interact with an \\\"open world\\\" of external\\n entities (e.g. web search); if false, its domain is closed.\",\"type\":\"boolean\"},\"readOnlyHint\":{\"description\":\"If true, the tool does not modify its environment.\",\"type\":\"boolean\"},\"title\":{\"description\":\"A human-readable title for the tool.\",\"type\":\"string\"}},\"type\":\"object\"},\"MemoryEntryDetail\":{\"properties\":{\"content\":{\"description\":\"The resolved body of the entry. For entries created or updated via an\\n upload_id, this is the ingested content, not the original upload handle.\\n May be empty; an entry with only a key and description is valid.\",\"type\":\"string\"},\"metadata\":{\"$ref\":\"ResourceMetadata\"},\"spec\":{\"$ref\":\"MemoryEntrySpec\"}},\"required\":[\"metadata\",\"spec\",\"content\"],\"type\":\"object\"},\"MemoryEntrySpec\":{\"properties\":{\"description\":{\"description\":\"One-line summary of the entry, listed next to its key in the memory the\\n model is shown. The model uses it to decide whether to load the body, so\\n it should be written for the model as the audience.\",\"type\":\"string\"},\"key\":{\"description\":\"The lookup key for this entry within its layer. Must conform to the S3\\n object key safe-characters spec: ASCII alphanumerics and the special\\n characters !, -, _, ., *, ', (, ), and /. Forward slashes may be used to\\n suggest hierarchy (e.g., \\\"customers/acme/preferences\\\"), but lookups are flat\\n — the key is a single opaque string, not a path.\\n\\n Additional rules enforced by the service:\\n   - May not begin or end with /\\n   - May not contain consecutive slashes (//)\\n   - May not begin with reserved prefixes (cadenya/, system/)\\n   - Case-sensitive\\n   - Unique within the parent layer\\n\\n The key is what the model passes to get_memory to load the entry's\\n content.\",\"type\":\"string\"}},\"required\":[\"key\",\"description\"],\"type\":\"object\"},\"MemoryLayer\":{\"properties\":{\"metadata\":{\"$ref\":\"ResourceMetadata\"},\"spec\":{\"$ref\":\"MemoryLayerSpec\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"},\"MemoryLayerSpec\":{\"properties\":{\"agentId\":{\"description\":\"The agent this memory belongs to. Required on create, where it accepts\\n the canonical agent_… ID or external_id:<value>; reads return the\\n canonical ID. Cannot be changed. Empty only on layers created before\\n layers belonged to agents; no objective reads those by scope.\",\"type\":\"string\"},\"description\":{\"description\":\"Human-readable description of the layer's purpose. Layers the runtime\\n creates have a generated description.\",\"type\":\"string\"},\"episodicKey\":{\"description\":\"Separates several layers of the same agent, tenant and subject. An\\n objective created with this episodic_memory key reads and writes the\\n layer; a layer with no key is read by every objective in its scope.\\n Optional on create; cannot be changed.\",\"type\":\"string\"}},\"required\":[\"agentId\",\"episodicKey\"],\"type\":\"object\"},\"Model\":{\"properties\":{\"metadata\":{\"$ref\":\"ResourceMetadata\",\"description\":\"Resource metadata\"},\"spec\":{\"$ref\":\"ModelSpec\",\"description\":\"Model specification\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"},\"ModelSpec\":{\"properties\":{\"cachedInputPricePerMillionTokens\":{\"description\":\"Cost per million input tokens served from the provider's prompt cache, in\\n cents (e.g., 30 = $0.30). Cached tokens are a subset of the input tokens\\n and are billed at this rate instead of the input rate. Zero means the rate\\n is not known and cached tokens are costed at the input rate. Effective\\n price on reads, see input_price_per_million_tokens.\",\"type\":\"string\"},\"capabilities\":{\"description\":\"The inference knobs this model supports. Catalog data; drives which\\n ModelConfig fields a variation on this model may set. Reasoning support\\n (and its mode) lives here too, as the \\\"reasoning\\\" capability.\",\"items\":{\"$ref\":\"ModelSpec_Capability\"},\"type\":\"array\"},\"family\":{\"description\":\"The model family (e.g., \\\"claude-sonnet-4.6\\\", \\\"gpt-5.4\\\", \\\"gemini-2.5-flash\\\")\",\"type\":\"string\"},\"inputPricePerMillionTokens\":{\"description\":\"Cost per million input tokens in cents (e.g., 300 = $3.00). On reads this\\n is the effective price: the catalog price unless\\n Model.pricing_override replaces it. Writes only apply to manually\\n entered models; use UpdateModel's pricing_override paths to override a\\n synced model's price.\",\"type\":\"string\"},\"maxInputTokens\":{\"description\":\"Maximum input tokens. Required for LLMs, zero if unknown for decision models.\",\"type\":\"integer\"},\"maxOutputTokens\":{\"description\":\"Maximum output tokens. Required for LLMs, zero if unused for decision models.\",\"type\":\"integer\"},\"outputPricePerMillionTokens\":{\"description\":\"Cost per million output tokens in cents (e.g., 1500 = $15.00). Effective\\n price on reads, see input_price_per_million_tokens.\",\"type\":\"string\"},\"provider\":{\"description\":\"The model provider (e.g., \\\"anthropic\\\", \\\"openai\\\", \\\"google\\\")\",\"type\":\"string\"},\"providerModelId\":{\"description\":\"The identifier the provider expects in inference requests, exactly as the\\n provider spells it: an OpenAI model name, a Vertex publisher model\\n resource, a Bedrock inference-profile ID or ARN, or an OpenAI-compatible\\n endpoint's model ID. Distinct from metadata.external_id, which is\\n Cadenya's slug. Language models are verified with a minimal completion\\n on creation and whenever the identifier changes.\",\"type\":\"string\"},\"type\":{\"$ref\":\"ModelSpecType\",\"description\":\"Defaults to TYPE_LLM. Only language models can run agent variations.\"}},\"required\":[\"provider\",\"family\",\"maxInputTokens\",\"maxOutputTokens\",\"inputPricePerMillionTokens\",\"outputPricePerMillionTokens\",\"capabilities\",\"providerModelId\"],\"type\":\"object\"},\"ModelSpecType\":{\"enum\":[\"TYPE_LLM\",\"TYPE_DECISION\"],\"enumShort\":{\"decision\":\"TYPE_DECISION\",\"llm\":\"TYPE_LLM\"},\"type\":\"string\"},\"ModelSpec_Capability\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"ModelSpec_Capability_Temperature\"},{\"$ref\":\"ModelSpec_Capability_TopP\"},{\"$ref\":\"ModelSpec_Capability_TopK\"},{\"$ref\":\"ModelSpec_Capability_StopSequences\"},{\"$ref\":\"ModelSpec_Capability_MaxOutputTokens\"},{\"$ref\":\"ModelSpec_Capability_Reasoning\"},{\"$ref\":\"ModelSpec_Capability_Caching\"},{\"$ref\":\"ModelSpec_Capability_Streaming\"},{\"$ref\":\"ModelSpec_Capability_MidConversationTools\"},{\"$ref\":\"ModelSpec_Capability_StructuredOutput\"}]},\"ModelSpec_Capability_Caching\":{\"properties\":{\"caching\":{\"$ref\":\"Capability_Caching\"},\"type\":{\"const\":\"caching\"}},\"required\":[\"type\",\"caching\"],\"type\":\"object\"},\"ModelSpec_Capability_MaxOutputTokens\":{\"properties\":{\"maxOutputTokens\":{\"$ref\":\"Capability_MaxOutputTokens\"},\"type\":{\"const\":\"maxOutputTokens\"}},\"required\":[\"type\",\"maxOutputTokens\"],\"type\":\"object\"},\"ModelSpec_Capability_MidConversationTools\":{\"properties\":{\"midConversationTools\":{\"$ref\":\"Capability_MidConversationTools\"},\"type\":{\"const\":\"midConversationTools\"}},\"required\":[\"type\",\"midConversationTools\"],\"type\":\"object\"},\"ModelSpec_Capability_Reasoning\":{\"properties\":{\"reasoning\":{\"$ref\":\"Capability_Reasoning\"},\"type\":{\"const\":\"reasoning\"}},\"required\":[\"type\",\"reasoning\"],\"type\":\"object\"},\"ModelSpec_Capability_StopSequences\":{\"properties\":{\"stopSequences\":{\"$ref\":\"Capability_StopSequences\"},\"type\":{\"const\":\"stopSequences\"}},\"required\":[\"type\",\"stopSequences\"],\"type\":\"object\"},\"ModelSpec_Capability_Streaming\":{\"properties\":{\"streaming\":{\"$ref\":\"Capability_Streaming\"},\"type\":{\"const\":\"streaming\"}},\"required\":[\"type\",\"streaming\"],\"type\":\"object\"},\"ModelSpec_Capability_StructuredOutput\":{\"properties\":{\"structuredOutput\":{\"$ref\":\"Capability_StructuredOutput\"},\"type\":{\"const\":\"structuredOutput\"}},\"required\":[\"type\",\"structuredOutput\"],\"type\":\"object\"},\"ModelSpec_Capability_Temperature\":{\"properties\":{\"temperature\":{\"$ref\":\"Capability_Temperature\"},\"type\":{\"const\":\"temperature\"}},\"required\":[\"type\",\"temperature\"],\"type\":\"object\"},\"ModelSpec_Capability_TopK\":{\"properties\":{\"topK\":{\"$ref\":\"Capability_TopK\"},\"type\":{\"const\":\"topK\"}},\"required\":[\"type\",\"topK\"],\"type\":\"object\"},\"ModelSpec_Capability_TopP\":{\"properties\":{\"topP\":{\"$ref\":\"Capability_TopP\"},\"type\":{\"const\":\"topP\"}},\"required\":[\"type\",\"topP\"],\"type\":\"object\"},\"NotificationDestination\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"NotificationDestination_Email\"}]},\"NotificationDestination_Email\":{\"properties\":{\"email\":{\"$ref\":\"EmailNotificationDestination\",\"description\":\"Sends an email.\"},\"type\":{\"const\":\"email\"}},\"required\":[\"type\",\"email\"],\"type\":\"object\"},\"OpenAICompatibleConfig\":{\"properties\":{\"baseUrl\":{\"type\":\"string\"}},\"required\":[\"baseUrl\"],\"type\":\"object\"},\"OpenAIConfig\":{\"properties\":{\"organizationId\":{\"description\":\"Sent as the OpenAI-Organization header when set.\",\"type\":\"string\"},\"projectId\":{\"description\":\"Sent as the OpenAI-Project header when set.\",\"type\":\"string\"}},\"type\":\"object\"},\"OpenRouterConfig\":{\"properties\":{\"region\":{\"description\":\"Data-residency region (e.g. \\\"us\\\", \\\"eu\\\"). Empty uses the provider default.\",\"type\":\"string\"}},\"type\":\"object\"},\"RemoteSecretSource\":{\"properties\":{\"url\":{\"description\":\"The HTTPS endpoint Cadenya sends the request to. Its host must be one of\\n the account's trusted endpoints. The URL may not contain credentials, a\\n fragment or template syntax. It is returned on reads and kept in\\n revisions: put nothing secret in it.\",\"type\":\"string\"}},\"required\":[\"url\"],\"type\":\"object\"},\"ResourceMetadata\":{\"properties\":{\"externalId\":{\"description\":\"External ID for the resource (e.g., a workflow ID from an external system)\",\"type\":\"string\"},\"labels\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Key-value pairs for categorization and filtering. Values are 0-63\\n alphanumeric characters with \\\"-\\\", \\\"_\\\", or \\\".\\\" allowed between; keys\\n follow the same shape and additionally accept an optional DNS-subdomain\\n prefix (e.g. \\\"cadenya.com/\\\") of at most 253 characters.\\n Examples: {\\\"environment\\\": \\\"production\\\", \\\"team\\\": \\\"platform\\\", \\\"version\\\": \\\"v2\\\"}\",\"type\":\"object\"},\"name\":{\"description\":\"Human-readable name for the resource (e.g., \\\"Customer Support Agent\\\", \\\"Email Tool\\\")\\n Required for resources that users interact with directly\",\"type\":\"string\"}},\"required\":[\"name\"],\"type\":\"object\"},\"RevisionSnapshot\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"RevisionSnapshot_Agent\"},{\"$ref\":\"RevisionSnapshot_AgentVariation\"},{\"$ref\":\"RevisionSnapshot_AgentSkill\"},{\"$ref\":\"RevisionSnapshot_MemoryLayer\"},{\"$ref\":\"RevisionSnapshot_MemoryEntry\"},{\"$ref\":\"RevisionSnapshot_ToolSet\"},{\"$ref\":\"RevisionSnapshot_Tool\"},{\"$ref\":\"RevisionSnapshot_ToolSetSkill\"},{\"$ref\":\"RevisionSnapshot_ToolSetSecret\"},{\"$ref\":\"RevisionSnapshot_WorkspaceSecret\"},{\"$ref\":\"RevisionSnapshot_AiProviderKey\"},{\"$ref\":\"RevisionSnapshot_Widget\"},{\"$ref\":\"RevisionSnapshot_AgentPool\"},{\"$ref\":\"RevisionSnapshot_AgentSchedule\"},{\"$ref\":\"RevisionSnapshot_Model\"},{\"$ref\":\"RevisionSnapshot_TelemetryDestination\"},{\"$ref\":\"RevisionSnapshot_AgentJudge\"}]},\"RevisionSnapshot_Agent\":{\"properties\":{\"agent\":{\"$ref\":\"Agent\"},\"type\":{\"const\":\"agent\"}},\"required\":[\"type\",\"agent\"],\"type\":\"object\"},\"RevisionSnapshot_AgentJudge\":{\"properties\":{\"agentJudge\":{\"$ref\":\"AgentJudge\"},\"type\":{\"const\":\"agentJudge\"}},\"required\":[\"type\",\"agentJudge\"],\"type\":\"object\"},\"RevisionSnapshot_AgentPool\":{\"properties\":{\"agentPool\":{\"$ref\":\"AgentPool\"},\"type\":{\"const\":\"agentPool\"}},\"required\":[\"type\",\"agentPool\"],\"type\":\"object\"},\"RevisionSnapshot_AgentSchedule\":{\"properties\":{\"agentSchedule\":{\"$ref\":\"AgentSchedule\"},\"type\":{\"const\":\"agentSchedule\"}},\"required\":[\"type\",\"agentSchedule\"],\"type\":\"object\"},\"RevisionSnapshot_AgentSkill\":{\"properties\":{\"agentSkill\":{\"$ref\":\"AgentSkillDetail\"},\"type\":{\"const\":\"agentSkill\"}},\"required\":[\"type\",\"agentSkill\"],\"type\":\"object\"},\"RevisionSnapshot_AgentVariation\":{\"properties\":{\"agentVariation\":{\"$ref\":\"AgentVariation\"},\"type\":{\"const\":\"agentVariation\"}},\"required\":[\"type\",\"agentVariation\"],\"type\":\"object\"},\"RevisionSnapshot_AiProviderKey\":{\"properties\":{\"aiProviderKey\":{\"$ref\":\"AIProviderKey\"},\"type\":{\"const\":\"aiProviderKey\"}},\"required\":[\"type\",\"aiProviderKey\"],\"type\":\"object\"},\"RevisionSnapshot_MemoryEntry\":{\"properties\":{\"memoryEntry\":{\"$ref\":\"MemoryEntryDetail\"},\"type\":{\"const\":\"memoryEntry\"}},\"required\":[\"type\",\"memoryEntry\"],\"type\":\"object\"},\"RevisionSnapshot_MemoryLayer\":{\"properties\":{\"memoryLayer\":{\"$ref\":\"MemoryLayer\"},\"type\":{\"const\":\"memoryLayer\"}},\"required\":[\"type\",\"memoryLayer\"],\"type\":\"object\"},\"RevisionSnapshot_Model\":{\"properties\":{\"model\":{\"$ref\":\"Model\"},\"type\":{\"const\":\"model\"}},\"required\":[\"type\",\"model\"],\"type\":\"object\"},\"RevisionSnapshot_TelemetryDestination\":{\"properties\":{\"telemetryDestination\":{\"$ref\":\"TelemetryDestination\"},\"type\":{\"const\":\"telemetryDestination\"}},\"required\":[\"type\",\"telemetryDestination\"],\"type\":\"object\"},\"RevisionSnapshot_Tool\":{\"properties\":{\"tool\":{\"$ref\":\"Tool\"},\"type\":{\"const\":\"tool\"}},\"required\":[\"type\",\"tool\"],\"type\":\"object\"},\"RevisionSnapshot_ToolSet\":{\"properties\":{\"toolSet\":{\"$ref\":\"ToolSet\"},\"type\":{\"const\":\"toolSet\"}},\"required\":[\"type\",\"toolSet\"],\"type\":\"object\"},\"RevisionSnapshot_ToolSetSecret\":{\"properties\":{\"toolSetSecret\":{\"$ref\":\"ToolSetSecret\"},\"type\":{\"const\":\"toolSetSecret\"}},\"required\":[\"type\",\"toolSetSecret\"],\"type\":\"object\"},\"RevisionSnapshot_ToolSetSkill\":{\"properties\":{\"toolSetSkill\":{\"$ref\":\"ToolSetSkill\"},\"type\":{\"const\":\"toolSetSkill\"}},\"required\":[\"type\",\"toolSetSkill\"],\"type\":\"object\"},\"RevisionSnapshot_Widget\":{\"properties\":{\"type\":{\"const\":\"widget\"},\"widget\":{\"$ref\":\"Widget\"}},\"required\":[\"type\",\"widget\"],\"type\":\"object\"},\"RevisionSnapshot_WorkspaceSecret\":{\"properties\":{\"type\":{\"const\":\"workspaceSecret\"},\"workspaceSecret\":{\"$ref\":\"WorkspaceSecret\"}},\"required\":[\"type\",\"workspaceSecret\"],\"type\":\"object\"},\"Schedule_Calendar\":{\"properties\":{\"comment\":{\"type\":\"string\"},\"dayOfMonth\":{\"items\":{\"$ref\":\"Schedule_Range\"},\"type\":\"array\"},\"dayOfWeek\":{\"items\":{\"$ref\":\"Schedule_Range\"},\"type\":\"array\"},\"hour\":{\"items\":{\"$ref\":\"Schedule_Range\"},\"type\":\"array\"},\"minute\":{\"items\":{\"$ref\":\"Schedule_Range\"},\"type\":\"array\"},\"month\":{\"items\":{\"$ref\":\"Schedule_Range\"},\"type\":\"array\"},\"second\":{\"items\":{\"$ref\":\"Schedule_Range\"},\"type\":\"array\"}},\"type\":\"object\"},\"Schedule_Interval\":{\"properties\":{\"every\":{\"type\":\"string\"},\"offset\":{\"description\":\"Phase shift within `every`. Must be < `every` (enforced at runtime).\",\"type\":\"string\"}},\"type\":\"object\"},\"Schedule_Range\":{\"properties\":{\"end\":{\"type\":\"integer\"},\"start\":{\"type\":\"integer\"},\"step\":{\"type\":\"integer\"}},\"type\":\"object\"},\"SkillFrontmatter\":{\"properties\":{\"compatibility\":{\"description\":\"What the skill needs from its environment.\",\"type\":\"string\"},\"license\":{\"description\":\"The license the skill is offered under.\",\"type\":\"string\"},\"metadata\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Free-form key-value pairs.\",\"type\":\"object\"}},\"type\":\"object\"},\"TelemetryDestination\":{\"properties\":{\"metadata\":{\"$ref\":\"ResourceMetadata\"},\"spec\":{\"$ref\":\"TelemetryDestinationSpec\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"},\"TelemetryDestinationSpec\":{\"properties\":{\"convention\":{\"$ref\":\"TelemetryDestinationSpecConvention\",\"description\":\"The attribute conventions spans are written in. Defaults to\\n ATTRIBUTE_CONVENTION_GEN_AI.\"},\"disableCompression\":{\"description\":\"Send request bodies uncompressed. By default they are gzipped, which\\n every provider tested accepts except Arize.\",\"type\":\"boolean\"},\"headers\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Headers sent with every export request, such as an API key. Values are\\n templates: reference a workspace secret with `{{ secrets.NAME }}`, and\\n build Basic credentials with the `base64_encode` filter, such as\\n `Basic {{ secrets.PUBLIC_KEY | append: \\\":\\\" | append: secrets.SECRET_KEY | base64_encode }}`.\\n Reads return the templates, never the resolved values.\",\"type\":\"object\"},\"resourceAttributes\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"OpenTelemetry resource attributes added to every export, such as\\n `service.name` or a provider's project attribute. Values are sent as\\n written; they are not templates.\",\"type\":\"object\"},\"sampleRatio\":{\"description\":\"The fraction of conversations sent, greater than 0 and at most 1.\\n Unset sends every conversation. A conversation is an objective and its\\n sub-agents: it is sent whole or not at all.\",\"type\":\"number\"},\"spanAttributes\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Attributes added to every span this destination receives, for receivers\\n that group or route by a span attribute of their own. Values are\\n templates rendered for the span's objective: `{{ objective.id }}`,\\n `{{ objective.external_id }}`, `{{ objective.root_id }}`,\\n `{{ objective.parent_id }}` and `{{ objective.labels.NAME }}`. Braintrust,\\n for example, groups an objective's traces into one conversation by\\n `braintrust.metadata.conversation_id` set to `{{ objective.id }}`. They\\n cannot read secrets: an attribute is data the receiver stores. An\\n attribute that renders empty is left off.\",\"type\":\"object\"},\"tracesEndpoint\":{\"description\":\"The full OTLP/HTTP traces URL, including its path, such as\\n `https://api.honeycomb.io/v1/traces`. Nothing is appended to it. It must\\n use https, carry no credentials or fragment, and its host must be one of\\n the account's trusted endpoints.\",\"type\":\"string\"}},\"required\":[\"tracesEndpoint\"],\"type\":\"object\"},\"TelemetryDestinationSpecConvention\":{\"enum\":[\"ATTRIBUTE_CONVENTION_GEN_AI\",\"ATTRIBUTE_CONVENTION_OPENINFERENCE\"],\"enumShort\":{\"gen-ai\":\"ATTRIBUTE_CONVENTION_GEN_AI\",\"openinference\":\"ATTRIBUTE_CONVENTION_OPENINFERENCE\"},\"type\":\"string\"},\"Tool\":{\"properties\":{\"metadata\":{\"$ref\":\"ResourceMetadata\"},\"spec\":{\"$ref\":\"ToolSpec\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"},\"ToolActions\":{\"properties\":{\"autoMode\":{\"$ref\":\"AutoModeConfig\",\"description\":\"Optional automatic approval policy. Unset means no opinion.\"},\"parameterActions\":{\"description\":\"Pre-call actions, applied in order. A later action on the same parameter\\n path wins.\",\"items\":{\"$ref\":\"ToolParameterAction\"},\"type\":\"array\"},\"resultActions\":{\"description\":\"Post-call actions, applied in order. Result transforms chain: each one\\n reads the previous one's output. Not supported on bare tool sets.\",\"items\":{\"$ref\":\"ToolResultAction\"},\"type\":\"array\"},\"widgetArgumentExposure\":{\"$ref\":\"ToolWidgetArgumentExposure\",\"description\":\"Whether matching tools expose their final call arguments in widget\\n events. Unset means no opinion.\"}},\"type\":\"object\"},\"ToolParameterAction\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"ToolParameterAction_RemoveVariant\"},{\"$ref\":\"ToolParameterAction_SetVariant\"},{\"$ref\":\"ToolParameterAction_PinVariant\"}]},\"ToolParameterActionPinOnMissing\":{\"enum\":[\"ON_MISSING_FAIL\",\"ON_MISSING_SKIP\"],\"enumShort\":{\"fail\":\"ON_MISSING_FAIL\",\"skip\":\"ON_MISSING_SKIP\"},\"type\":\"string\"},\"ToolParameterAction_Pin\":{\"properties\":{\"onMissing\":{\"$ref\":\"ToolParameterActionPinOnMissing\",\"description\":\"Default: ON_MISSING_FAIL.\"},\"path\":{\"type\":\"string\"},\"pinnedParameter\":{\"description\":\"Key into the objective's pinned_parameters map. Need not equal the\\n last segment of `path` — this is how a pinned `orgId` reaches a\\n tool whose parameter is named `organizationId`.\",\"type\":\"string\"}},\"required\":[\"path\",\"pinnedParameter\",\"onMissing\"],\"type\":\"object\"},\"ToolParameterAction_PinVariant\":{\"properties\":{\"pin\":{\"$ref\":\"ToolParameterAction_Pin\"},\"type\":{\"const\":\"pin\"}},\"required\":[\"type\",\"pin\"],\"type\":\"object\"},\"ToolParameterAction_Remove\":{\"properties\":{\"path\":{\"type\":\"string\"}},\"required\":[\"path\"],\"type\":\"object\"},\"ToolParameterAction_RemoveVariant\":{\"properties\":{\"remove\":{\"$ref\":\"ToolParameterAction_Remove\"},\"type\":{\"const\":\"remove\"}},\"required\":[\"type\",\"remove\"],\"type\":\"object\"},\"ToolParameterAction_Set\":{\"properties\":{\"path\":{\"type\":\"string\"},\"valueTemplate\":{\"type\":\"string\"}},\"required\":[\"path\",\"valueTemplate\"],\"type\":\"object\"},\"ToolParameterAction_SetVariant\":{\"properties\":{\"set\":{\"$ref\":\"ToolParameterAction_Set\"},\"type\":{\"const\":\"set\"}},\"required\":[\"type\",\"set\"],\"type\":\"object\"},\"ToolResultAction\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"ToolResultAction_TransformVariant\"}]},\"ToolResultActionTransformOnError\":{\"enum\":[\"ON_ERROR_RAW_CONTENT\",\"ON_ERROR_FAIL\"],\"enumShort\":{\"fail\":\"ON_ERROR_FAIL\",\"raw-content\":\"ON_ERROR_RAW_CONTENT\"},\"type\":\"string\"},\"ToolResultAction_Transform\":{\"properties\":{\"contentTemplate\":{\"type\":\"string\"},\"expectJson\":{\"description\":\"Require the tool result to have text content that parses as JSON\\n before rendering. A non-JSON (or text-less) result is then an error\\n subject to `on_error` even if the template never reads\\n `result.json`. Off by default: `result.json` is simply absent for\\n non-JSON results, and text-less results skip the transform.\",\"type\":\"boolean\"},\"onError\":{\"$ref\":\"ToolResultActionTransformOnError\",\"description\":\"Default: ON_ERROR_RAW_CONTENT.\"}},\"required\":[\"contentTemplate\",\"onError\",\"expectJson\"],\"type\":\"object\"},\"ToolResultAction_TransformVariant\":{\"properties\":{\"transform\":{\"$ref\":\"ToolResultAction_Transform\"},\"type\":{\"const\":\"transform\"}},\"required\":[\"type\",\"transform\"],\"type\":\"object\"},\"ToolSet\":{\"properties\":{\"metadata\":{\"$ref\":\"ResourceMetadata\"},\"spec\":{\"$ref\":\"ToolSetSpec\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"},\"ToolSetAdapter\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"ToolSetAdapter_McpVariant\"},{\"$ref\":\"ToolSetAdapter_HttpVariant\"},{\"$ref\":\"ToolSetAdapter_OpenapiVariant\"},{\"$ref\":\"ToolSetAdapter_BareVariant\"}]},\"ToolSetAdapterAttributeFilterAttribute\":{\"enum\":[\"ATTRIBUTE_NAME\",\"ATTRIBUTE_TITLE\",\"ATTRIBUTE_DESCRIPTION\",\"ATTRIBUTE_LLM_TOOL_NAME\"],\"enumShort\":{\"description\":\"ATTRIBUTE_DESCRIPTION\",\"llm-tool-name\":\"ATTRIBUTE_LLM_TOOL_NAME\",\"name\":\"ATTRIBUTE_NAME\",\"title\":\"ATTRIBUTE_TITLE\"},\"type\":\"string\"},\"ToolSetAdapterToolFilterOperator\":{\"enum\":[\"OPERATOR_AND\",\"OPERATOR_OR\"],\"enumShort\":{\"and\":\"OPERATOR_AND\",\"or\":\"OPERATOR_OR\"},\"type\":\"string\"},\"ToolSetAdapter_ApprovalRequirementFilter\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"ToolSetAdapter_ApprovalRequirementFilter_Always\"},{\"$ref\":\"ToolSetAdapter_ApprovalRequirementFilter_Only\"}]},\"ToolSetAdapter_ApprovalRequirementFilter_Always\":{\"properties\":{\"always\":{\"type\":\"boolean\"},\"type\":{\"const\":\"always\"}},\"required\":[\"type\",\"always\"],\"type\":\"object\"},\"ToolSetAdapter_ApprovalRequirementFilter_Only\":{\"properties\":{\"only\":{\"$ref\":\"ToolSetAdapter_ToolFilter\"},\"type\":{\"const\":\"only\"}},\"required\":[\"type\",\"only\"],\"type\":\"object\"},\"ToolSetAdapter_AttributeFilter\":{\"properties\":{\"attribute\":{\"$ref\":\"ToolSetAdapterAttributeFilterAttribute\"},\"matcher\":{\"$ref\":\"ToolSetAdapter_StringMatcher\"}},\"required\":[\"attribute\"],\"type\":\"object\"},\"ToolSetAdapter_Bare\":{\"properties\":{\"contentTimeout\":{\"description\":\"How long to wait for content to be set before the tool call errors.\\n If unset, the call waits indefinitely.\\n A duration string in seconds, such as \\\"3600s\\\".\",\"type\":\"string\"}},\"type\":\"object\"},\"ToolSetAdapter_BareVariant\":{\"properties\":{\"bare\":{\"$ref\":\"ToolSetAdapter_Bare\"},\"type\":{\"const\":\"bare\"}},\"required\":[\"type\",\"bare\"],\"type\":\"object\"},\"ToolSetAdapter_HTTP\":{\"properties\":{\"baseUrl\":{\"description\":\"Base URL for dispatching tool calls.\\n\\n May be templated. Two reference forms are supported, and they resolve\\n in a single pass each so neither can inject into the other:\\n\\n   ${SECRET_NAME}                 a workspace or tool set secret\\n   {{ pinned_parameters.<key> }}  the objective's pinned parameters\\n     (see CreateObjectiveRequest.pinned_parameters)\\n\\n Pinned parameters are what make a per-tenant host possible: one tool\\n set can serve every customer of a product that assigns each of them\\n their own subdomain, e.g.\\n\\n   https://{{ pinned_parameters.tenant }}.example.com\\n\\n Because the value may be a template rather than a literal URL, this\\n field is not constrained to a URI shape. It is validated as an\\n absolute http(s) URL after references are resolved, both on write\\n (with references stubbed) and again before each tool call.\",\"type\":\"string\"},\"headers\":{\"additionalProperties\":{\"type\":\"string\"},\"type\":\"object\"}},\"type\":\"object\"},\"ToolSetAdapter_HttpVariant\":{\"properties\":{\"http\":{\"$ref\":\"ToolSetAdapter_HTTP\"},\"type\":{\"const\":\"http\"}},\"required\":[\"type\",\"http\"],\"type\":\"object\"},\"ToolSetAdapter_JustInTime\":{\"properties\":{\"enabled\":{\"type\":\"boolean\"},\"failObjectiveOnToolListError\":{\"description\":\"If set, an objective will automatically be failed if tools cannot be loaded\\n in the initial stages of an objective being created. Tools are loaded asynchronously,\\n so this setting is useful for ensuring that an objective continued any further if tools are not available.\",\"type\":\"boolean\"}},\"type\":\"object\"},\"ToolSetAdapter_MCP\":{\"properties\":{\"elicitationTimeout\":{\"description\":\"How long a tool call waits for a response when the server asks for\\n input (an elicitation). When the time passes with no response, the\\n tool call fails. Defaults to 24 hours.\",\"type\":\"string\"},\"excludeTools\":{\"$ref\":\"ToolSetAdapter_ToolFilter\"},\"headers\":{\"additionalProperties\":{\"type\":\"string\"},\"type\":\"object\"},\"includeTools\":{\"$ref\":\"ToolSetAdapter_ToolFilter\",\"description\":\"Include/exclude with flat filters\"},\"justInTime\":{\"$ref\":\"ToolSetAdapter_JustInTime\",\"description\":\"When enabled, tools are loaded from the MCP server just-in-time at\\n objective creation using the objective's resolved secrets, instead of\\n being synced ahead of time. Just-in-time tool sets are excluded from\\n the background sync system.\"},\"skillsEnabled\":{\"description\":\"Offer this server's skills to agents that use the tool set. The\\n server must support the MCP skills extension; one that does not\\n simply has no skills. Off by default.\",\"type\":\"boolean\"},\"taskTimeout\":{\"description\":\"How long a tool call waits when the server answers it with a\\n long-running task. The time keeps running while the task waits for\\n input. When it passes, the task is cancelled and the tool call fails.\\n Defaults to 24 hours.\",\"type\":\"string\"},\"toolApprovals\":{\"$ref\":\"ToolSetAdapter_ApprovalRequirementFilter\",\"description\":\"Setting for how to assign tool approval requirements when they are synced from an MCP server\"},\"url\":{\"type\":\"string\"}},\"type\":\"object\"},\"ToolSetAdapter_McpVariant\":{\"properties\":{\"mcp\":{\"$ref\":\"ToolSetAdapter_MCP\"},\"type\":{\"const\":\"mcp\"}},\"required\":[\"type\",\"mcp\"],\"type\":\"object\"},\"ToolSetAdapter_OpenAPI\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"ToolSetAdapter_OpenAPI_Url\"},{\"$ref\":\"ToolSetAdapter_OpenAPI_UploadId\"}]},\"ToolSetAdapter_OpenAPI_UploadId\":{\"properties\":{\"baseUrl\":{\"description\":\"Base URL for dispatching tool calls. If set, overrides the server\\n resolved from the spec's servers array.\\n\\n May be templated with the same two reference forms the HTTP adapter's\\n base_url accepts:\\n\\n   ${SECRET_NAME}                 a workspace or tool set secret\\n   {{ pinned_parameters.<key> }}  the objective's pinned parameters\\n\\n A spec written against a single host can therefore be dispatched to a\\n per-tenant one, e.g. https://{{ pinned_parameters.tenant }}.example.com,\\n without cloning the tool set per customer. Validated as an absolute\\n http(s) URL after references are resolved rather than as a literal URI.\",\"type\":\"string\"},\"excludeTools\":{\"$ref\":\"ToolSetAdapter_ToolFilter\"},\"headers\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Headers sent when fetching the spec from a URL and when dispatching tool calls.\",\"type\":\"object\"},\"includeTools\":{\"$ref\":\"ToolSetAdapter_ToolFilter\"},\"serverName\":{\"description\":\"Name of the server entry in the spec's servers array (OpenAPI 3.2\\n server.name field). Used to select which server URL to dispatch to\\n when base_url is not set. If unset, the first server is used.\\n Ignored when base_url is set.\",\"type\":\"string\"},\"toolApprovals\":{\"$ref\":\"ToolSetAdapter_ApprovalRequirementFilter\"},\"type\":{\"const\":\"uploadId\"},\"uploadId\":{\"description\":\"ID of a COMPLETE Upload containing the OpenAPI spec document.\",\"type\":\"string\"}},\"required\":[\"type\",\"uploadId\"],\"type\":\"object\"},\"ToolSetAdapter_OpenAPI_Url\":{\"properties\":{\"baseUrl\":{\"description\":\"Base URL for dispatching tool calls. If set, overrides the server\\n resolved from the spec's servers array.\\n\\n May be templated with the same two reference forms the HTTP adapter's\\n base_url accepts:\\n\\n   ${SECRET_NAME}                 a workspace or tool set secret\\n   {{ pinned_parameters.<key> }}  the objective's pinned parameters\\n\\n A spec written against a single host can therefore be dispatched to a\\n per-tenant one, e.g. https://{{ pinned_parameters.tenant }}.example.com,\\n without cloning the tool set per customer. Validated as an absolute\\n http(s) URL after references are resolved rather than as a literal URI.\",\"type\":\"string\"},\"excludeTools\":{\"$ref\":\"ToolSetAdapter_ToolFilter\"},\"headers\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Headers sent when fetching the spec from a URL and when dispatching tool calls.\",\"type\":\"object\"},\"includeTools\":{\"$ref\":\"ToolSetAdapter_ToolFilter\"},\"serverName\":{\"description\":\"Name of the server entry in the spec's servers array (OpenAPI 3.2\\n server.name field). Used to select which server URL to dispatch to\\n when base_url is not set. If unset, the first server is used.\\n Ignored when base_url is set.\",\"type\":\"string\"},\"toolApprovals\":{\"$ref\":\"ToolSetAdapter_ApprovalRequirementFilter\"},\"type\":{\"const\":\"url\"},\"url\":{\"description\":\"URL to fetch the OpenAPI spec from. Synced automatically every hour.\",\"type\":\"string\"}},\"required\":[\"type\",\"url\"],\"type\":\"object\"},\"ToolSetAdapter_OpenapiVariant\":{\"properties\":{\"openapi\":{\"$ref\":\"ToolSetAdapter_OpenAPI\"},\"type\":{\"const\":\"openapi\"}},\"required\":[\"type\",\"openapi\"],\"type\":\"object\"},\"ToolSetAdapter_StringMatcher\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"ToolSetAdapter_StringMatcher_Exact\"},{\"$ref\":\"ToolSetAdapter_StringMatcher_StartsWith\"},{\"$ref\":\"ToolSetAdapter_StringMatcher_EndsWith\"},{\"$ref\":\"ToolSetAdapter_StringMatcher_Contains\"},{\"$ref\":\"ToolSetAdapter_StringMatcher_Regex\"}]},\"ToolSetAdapter_StringMatcher_Contains\":{\"properties\":{\"caseSensitive\":{\"type\":\"boolean\"},\"contains\":{\"type\":\"string\"},\"type\":{\"const\":\"contains\"}},\"required\":[\"type\",\"contains\"],\"type\":\"object\"},\"ToolSetAdapter_StringMatcher_EndsWith\":{\"properties\":{\"caseSensitive\":{\"type\":\"boolean\"},\"endsWith\":{\"type\":\"string\"},\"type\":{\"const\":\"endsWith\"}},\"required\":[\"type\",\"endsWith\"],\"type\":\"object\"},\"ToolSetAdapter_StringMatcher_Exact\":{\"properties\":{\"caseSensitive\":{\"type\":\"boolean\"},\"exact\":{\"type\":\"string\"},\"type\":{\"const\":\"exact\"}},\"required\":[\"type\",\"exact\"],\"type\":\"object\"},\"ToolSetAdapter_StringMatcher_Regex\":{\"properties\":{\"caseSensitive\":{\"type\":\"boolean\"},\"regex\":{\"type\":\"string\"},\"type\":{\"const\":\"regex\"}},\"required\":[\"type\",\"regex\"],\"type\":\"object\"},\"ToolSetAdapter_StringMatcher_StartsWith\":{\"properties\":{\"caseSensitive\":{\"type\":\"boolean\"},\"startsWith\":{\"type\":\"string\"},\"type\":{\"const\":\"startsWith\"}},\"required\":[\"type\",\"startsWith\"],\"type\":\"object\"},\"ToolSetAdapter_ToolFilter\":{\"properties\":{\"filters\":{\"items\":{\"$ref\":\"ToolSetAdapter_AttributeFilter\"},\"type\":\"array\"},\"operator\":{\"$ref\":\"ToolSetAdapterToolFilterOperator\"}},\"required\":[\"operator\"],\"type\":\"object\"},\"ToolSetSecret\":{\"properties\":{\"metadata\":{\"$ref\":\"ResourceMetadata\"},\"spec\":{\"$ref\":\"ToolSetSecretSpec\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"},\"ToolSetSecretSpec\":{\"properties\":{\"remote\":{\"$ref\":\"RemoteSecretSource\",\"description\":\"Fetch the value from an endpoint you host each time a template needs it,\\n instead of storing it. Cadenya POSTs a signed RemoteSecretRequest to the\\n URL and uses the value in the RemoteSecretResponse. Set this or `value`,\\n not both. Setting it on an update erases the stored value. Reads return\\n it.\"},\"value\":{\"description\":\"The secret value. It is write-only: no read returns it, and a revision\\n snapshot never holds it. Set this or `remote`, not both; on create one of\\n them is required. On update, a non-empty value replaces the stored value\\n or the remote source, and an empty value keeps the current source.\",\"type\":\"string\"}},\"type\":\"object\"},\"ToolSetSkill\":{\"properties\":{\"metadata\":{\"$ref\":\"ResourceMetadata\",\"description\":\"metadata.name is the skill's name on its server.\"},\"spec\":{\"$ref\":\"ToolSetSkillSpec\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"},\"ToolSetSkillSpec\":{\"properties\":{},\"type\":\"object\"},\"ToolSetSpec\":{\"properties\":{\"adapter\":{\"$ref\":\"ToolSetAdapter\"},\"description\":{\"type\":\"string\"},\"secrets\":{\"description\":\"The tool set's secrets, identified by normalized name. Order has no\\n meaning. Values are write-only; reads return names only.\\n\\n On create, the tool set and its secrets are written together, so the first\\n sync and source validation already use them. On update, selecting\\n spec.secrets in update_mask replaces the set: names not listed are\\n deleted, listed names are created or have their value replaced, and a\\n listed name without a value keeps its stored value. An empty masked list\\n deletes every secret. Without a mask, a non-empty list creates or updates\\n the listed secrets and deletes nothing.\",\"items\":{\"$ref\":\"ToolSetSpec_Secret\"},\"type\":\"array\"}},\"required\":[\"adapter\"],\"type\":\"object\"},\"ToolSetSpec_Secret\":{\"properties\":{\"name\":{\"description\":\"Secret name, normalized to upper case with characters outside A-Z, 0-9\\n and _ replaced by _. It is also the secret's external id, so\\n `{{ secrets.<name> }}` resolves to it.\",\"type\":\"string\"},\"remote\":{\"$ref\":\"RemoteSecretSource\",\"description\":\"Fetch the value from an endpoint you host instead of storing it. See\\n WorkspaceSecretSpec.remote. Reads return it.\"},\"value\":{\"description\":\"Secret value. Write-only: never returned by any API, so reads list names\\n with an empty value. Set this or `remote`, not both. One of them is\\n required for a secret the tool set does not have yet; on update, an\\n entry with neither keeps the secret's current source.\",\"type\":\"string\"}},\"required\":[\"name\"],\"type\":\"object\"},\"ToolSpec\":{\"properties\":{\"actions\":{\"$ref\":\"ToolActions\",\"description\":\"The tool's own actions. They apply after every rule on the tool set, so\\n they win every conflict; the tool's result transforms run last. Only\\n allowed on tools managed through the API: a tool that comes from a sync\\n or from just-in-time loading is replaced when its upstream definition\\n changes, so use a rule with `tool.name == \\\"...\\\"` for those.\"},\"config\":{\"$ref\":\"ToolSpec_Config\",\"description\":\"Configuration for this specific tool. Its transport is derived from the\\n tool set adapter, while details such as endpoint and method are stored on\\n the tool itself.\\n\\n Required, and exactly one adapter must be set.\"},\"description\":{\"type\":\"string\"},\"llmToolName\":{\"description\":\"The name provided to the LLM, which may differ from the metadata.name on the tool.\\n LLMs have specific length and format requirements, and tool set sources may not comply\\n with them, so Cadenya does its best to format names into a usable format.\",\"type\":\"string\"},\"parameters\":{\"additionalProperties\":{},\"description\":\"The tool's JSON Schema, as handed to the LLM. Required, but may be the\\n empty object `{}` for a tool that takes no arguments. Requiring it rather\\n than defaulting it means a misspelled field name (`inputSchema`, say) is a\\n 400 instead of a silently parameterless tool.\",\"type\":\"object\"},\"requiresApproval\":{\"type\":\"boolean\"}},\"required\":[\"description\",\"requiresApproval\",\"parameters\",\"config\"],\"type\":\"object\"},\"ToolSpec_Config\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"ToolSpec_Config_Http\"},{\"$ref\":\"ToolSpec_Config_Mcp\"},{\"$ref\":\"ToolSpec_Config_Openapi\"},{\"$ref\":\"ToolSpec_Config_Bare\"}]},\"ToolSpec_Config_Bare\":{\"properties\":{\"bare\":{\"$ref\":\"Config_Bare\"},\"type\":{\"const\":\"bare\"}},\"required\":[\"type\",\"bare\"],\"type\":\"object\"},\"ToolSpec_Config_Http\":{\"properties\":{\"http\":{\"$ref\":\"Config_HTTP\"},\"type\":{\"const\":\"http\"}},\"required\":[\"type\",\"http\"],\"type\":\"object\"},\"ToolSpec_Config_Mcp\":{\"properties\":{\"mcp\":{\"$ref\":\"Config_MCP\"},\"type\":{\"const\":\"mcp\"}},\"required\":[\"type\",\"mcp\"],\"type\":\"object\"},\"ToolSpec_Config_Openapi\":{\"properties\":{\"openapi\":{\"$ref\":\"Config_OpenAPI\"},\"type\":{\"const\":\"openapi\"}},\"required\":[\"type\",\"openapi\"],\"type\":\"object\"},\"ToolWidgetArgumentExposure\":{\"properties\":{\"enabled\":{\"type\":\"boolean\"}},\"required\":[\"enabled\"],\"type\":\"object\"},\"VariationAssignment\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"VariationAssignment_ToolId\"},{\"$ref\":\"VariationAssignment_ToolSetId\"},{\"$ref\":\"VariationAssignment_SubAgentId\"},{\"$ref\":\"VariationAssignment_AgentPoolId\"}]},\"VariationAssignment_AgentPoolId\":{\"properties\":{\"agentPoolId\":{\"description\":\"Canonical agent pool ID. Attaches the pool as a single callable target.\",\"type\":\"string\"},\"type\":{\"const\":\"agentPoolId\"}},\"required\":[\"type\",\"agentPoolId\"],\"type\":\"object\"},\"VariationAssignment_SubAgentId\":{\"properties\":{\"subAgentId\":{\"description\":\"Canonical sub-agent ID.\",\"type\":\"string\"},\"type\":{\"const\":\"subAgentId\"}},\"required\":[\"type\",\"subAgentId\"],\"type\":\"object\"},\"VariationAssignment_ToolId\":{\"properties\":{\"toolId\":{\"description\":\"Canonical tool ID.\",\"type\":\"string\"},\"type\":{\"const\":\"toolId\"}},\"required\":[\"type\",\"toolId\"],\"type\":\"object\"},\"VariationAssignment_ToolSetId\":{\"properties\":{\"toolSetId\":{\"description\":\"Canonical tool set ID.\",\"type\":\"string\"},\"type\":{\"const\":\"toolSetId\"}},\"required\":[\"type\",\"toolSetId\"],\"type\":\"object\"},\"VariationSkillAssignment\":{\"properties\":{\"execution\":{\"$ref\":\"VariationSkillAssignmentExecution\",\"description\":\"How the skill runs on this variation. Unset on input means inline. Reads\\n always return the mode in effect.\"},\"skillId\":{\"description\":\"Accepts the canonical agentskill_… ID or external_id:<value> on input.\\n Reads always return the canonical ID.\",\"type\":\"string\"}},\"required\":[\"skillId\",\"execution\"],\"type\":\"object\"},\"VariationSkillAssignmentExecution\":{\"enum\":[\"SKILL_EXECUTION_INLINE\",\"SKILL_EXECUTION_SUB_AGENT\"],\"enumShort\":{\"inline\":\"SKILL_EXECUTION_INLINE\",\"sub-agent\":\"SKILL_EXECUTION_SUB_AGENT\"},\"type\":\"string\"},\"VertexConfig\":{\"properties\":{\"location\":{\"type\":\"string\"},\"projectId\":{\"type\":\"string\"}},\"type\":\"object\"},\"Widget\":{\"properties\":{\"metadata\":{\"$ref\":\"ResourceMetadata\"},\"spec\":{\"$ref\":\"WidgetSpec\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"},\"WidgetSpec\":{\"properties\":{\"agentId\":{\"description\":\"Agent this widget is bound to. Accepts the canonical `agent_…` form or the\\n `external_id:<value>` form. Sessions copy the agent at mint: re-pointing a\\n widget's agent affects new sessions only.\",\"type\":\"string\"},\"originAllowlist\":{\"description\":\"Web origins allowed to embed and use this widget, enforced at the edge on\\n every browser request. Exact origins only (scheme + host + optional\\n port), no paths, no wildcard subdomains.\",\"items\":{\"type\":\"string\"},\"type\":\"array\"},\"variationId\":{\"description\":\"Optional explicit variation pin. Must belong to the widget's agent. When\\n set, every objective created through the widget runs this variation —\\n bypassing the agent's variation_selection_mode (staged rollout: pin in\\n production, follow in staging, promote by clearing). When unset, the\\n agent's selection mode chooses per conversation.\",\"type\":\"string\"}},\"required\":[\"agentId\"],\"type\":\"object\"},\"WorkspaceSecret\":{\"properties\":{\"metadata\":{\"$ref\":\"ResourceMetadata\"},\"spec\":{\"$ref\":\"WorkspaceSecretSpec\"}},\"required\":[\"metadata\",\"spec\"],\"type\":\"object\"},\"WorkspaceSecretSpec\":{\"properties\":{\"remote\":{\"$ref\":\"RemoteSecretSource\",\"description\":\"Fetch the value from an endpoint you host each time a template needs it,\\n instead of storing it. Cadenya POSTs a signed RemoteSecretRequest to the\\n URL and uses the value in the RemoteSecretResponse. Set this or `value`,\\n not both. Setting it on an update erases the stored value. Reads return\\n it.\"},\"value\":{\"description\":\"The secret value. It is write-only: no read returns it, and a revision\\n snapshot never holds it. Set this or `remote`, not both; on create one of\\n them is required. On update, a non-empty value replaces the stored value\\n or the remote source, and an empty value keeps the current source.\",\"type\":\"string\"}},\"type\":\"object\"}},\"properties\":{\"description\":{\"type\":\"string\"},\"parentId\":{\"type\":\"string\"},\"resourceId\":{\"type\":\"string\"},\"snapshot\":{\"$ref\":\"RevisionSnapshot\"}},\"required\":[\"resourceId\",\"snapshot\"],\"type\":\"object\"}"

// RevisionsCreateConversion is the typed request produced from one urfave command.
type RevisionsCreateConversion struct {
	Params sdk.RevisionCreateParams
	Body   any
}

// ConvertRevisionsCreate reads urfave values according to Redwood's operation IR.
func ConvertRevisionsCreate(cmd *cli.Command, out *RevisionsCreateConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	_schema := parseBodySchema(bodySchemaRevisionsCreate)
	_body := newBodyBuilder()
	_strict := cmd.Bool("strict")
	var _rawBody any
	if cmd.IsSet("file") {
		if err := _body.applyFile("file", cmd.String("file"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("snapshot") {
		if err := _body.applyUnionFlag(unionSpec{Flag: "snapshot", Path: []string{"snapshot"}, Discriminator: "type", Required: true, Inferable: true, Arms: []unionArm{{Tag: "agent", Keys: []string{"agent"}, Init: []string{"agent"}}, {Tag: "agentVariation", Keys: []string{"agentVariation"}, Init: []string{"agentVariation"}}, {Tag: "agentSkill", Keys: []string{"agentSkill"}, Init: []string{"agentSkill"}}, {Tag: "memoryLayer", Keys: []string{"memoryLayer"}, Init: []string{"memoryLayer"}}, {Tag: "memoryEntry", Keys: []string{"memoryEntry"}, Init: []string{"memoryEntry"}}, {Tag: "toolSet", Keys: []string{"toolSet"}, Init: []string{"toolSet"}}, {Tag: "tool", Keys: []string{"tool"}, Init: []string{"tool"}}, {Tag: "toolSetSkill", Keys: []string{"toolSetSkill"}, Init: []string{"toolSetSkill"}}, {Tag: "toolSetSecret", Keys: []string{"toolSetSecret"}, Init: []string{"toolSetSecret"}}, {Tag: "workspaceSecret", Keys: []string{"workspaceSecret"}, Init: []string{"workspaceSecret"}}, {Tag: "aiProviderKey", Keys: []string{"aiProviderKey"}, Init: []string{"aiProviderKey"}}, {Tag: "widget", Keys: []string{"widget"}, Init: []string{"widget"}}, {Tag: "agentPool", Keys: []string{"agentPool"}, Init: []string{"agentPool"}}, {Tag: "agentSchedule", Keys: []string{"agentSchedule"}, Init: []string{"agentSchedule"}}, {Tag: "model", Keys: []string{"model"}, Init: []string{"model"}}, {Tag: "telemetryDestination", Keys: []string{"telemetryDestination"}, Init: []string{"telemetryDestination"}}, {Tag: "agentJudge", Keys: []string{"agentJudge"}, Init: []string{"agentJudge"}}}}, cmd.String("snapshot"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent") {
		if err := _body.applyDoc("agent", []string{"snapshot", "agent"}, cmd.String("agent"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-telemetry") {
		if err := _body.applyDoc("agent-telemetry", []string{"snapshot", "agent", "spec", "telemetry"}, cmd.String("agent-telemetry"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation") {
		if err := _body.applyDoc("agent-variation", []string{"snapshot", "agentVariation"}, cmd.String("agent-variation"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-progressive-discovery") {
		if err := _body.applyDoc("agent-variation-progressive-discovery", []string{"snapshot", "agentVariation", "spec", "progressiveDiscovery"}, cmd.String("agent-variation-progressive-discovery"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-constraints") {
		if err := _body.applyDoc("agent-variation-constraints", []string{"snapshot", "agentVariation", "spec", "constraints"}, cmd.String("agent-variation-constraints"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-model-config") {
		if err := _body.applyDoc("agent-variation-model-config", []string{"snapshot", "agentVariation", "spec", "modelConfig"}, cmd.String("agent-variation-model-config"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-compaction-config") {
		if err := _body.applyDoc("agent-variation-compaction-config", []string{"snapshot", "agentVariation", "spec", "compactionConfig"}, cmd.String("agent-variation-compaction-config"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-compaction-config-summarization") {
		if err := _body.applyDoc("agent-variation-compaction-config-summarization", []string{"snapshot", "agentVariation", "spec", "compactionConfig", "summarization"}, cmd.String("agent-variation-compaction-config-summarization"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-compaction-config-tool-result-clearing") {
		if err := _body.applyDoc("agent-variation-compaction-config-tool-result-clearing", []string{"snapshot", "agentVariation", "spec", "compactionConfig", "toolResultClearing"}, cmd.String("agent-variation-compaction-config-tool-result-clearing"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-skill") {
		if err := _body.applyDoc("agent-skill", []string{"snapshot", "agentSkill"}, cmd.String("agent-skill"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-skill-frontmatter") {
		if err := _body.applyDoc("agent-skill-frontmatter", []string{"snapshot", "agentSkill", "spec", "frontmatter"}, cmd.String("agent-skill-frontmatter"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("memory-layer") {
		if err := _body.applyDoc("memory-layer", []string{"snapshot", "memoryLayer"}, cmd.String("memory-layer"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("memory-entry") {
		if err := _body.applyDoc("memory-entry", []string{"snapshot", "memoryEntry"}, cmd.String("memory-entry"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set") {
		if err := _body.applyDoc("tool-set", []string{"snapshot", "toolSet"}, cmd.String("tool-set"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter") {
		if err := _body.applyUnionFlag(unionSpec{Flag: "tool-set-adapter", Path: []string{"snapshot", "toolSet", "spec", "adapter"}, Discriminator: "type", Required: true, Inferable: true, Parent: &unionParent{Path: []string{"snapshot"}, Discriminator: "type", Tag: "toolSet"}, Arms: []unionArm{{Tag: "mcp", Keys: []string{"mcp"}, Init: []string{"mcp"}}, {Tag: "http", Keys: []string{"http"}, Init: []string{"http"}}, {Tag: "openapi", Keys: []string{"openapi"}, Init: []string{}}, {Tag: "bare", Keys: []string{"bare"}, Init: []string{"bare"}}}}, cmd.String("tool-set-adapter"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp") {
		if err := _body.applyDoc("tool-set-adapter-mcp", []string{"snapshot", "toolSet", "spec", "adapter", "mcp"}, cmd.String("tool-set-adapter-mcp"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-include-tools") {
		if err := _body.applyDoc("tool-set-adapter-mcp-include-tools", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "includeTools"}, cmd.String("tool-set-adapter-mcp-include-tools"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-exclude-tools") {
		if err := _body.applyDoc("tool-set-adapter-mcp-exclude-tools", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "excludeTools"}, cmd.String("tool-set-adapter-mcp-exclude-tools"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-tool-approvals") {
		if err := _body.applyUnionFlag(unionSpec{Flag: "tool-set-adapter-mcp-tool-approvals", Path: []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "toolApprovals"}, Discriminator: "type", Required: false, Inferable: true, Parent: &unionParent{Path: []string{"snapshot", "toolSet", "spec", "adapter"}, Discriminator: "type", Tag: "mcp"}, Arms: []unionArm{{Tag: "always", Keys: []string{"always"}, Init: []string{}}, {Tag: "only", Keys: []string{"only"}, Init: []string{"only"}}}}, cmd.String("tool-set-adapter-mcp-tool-approvals"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-tool-approvals-only") {
		if err := _body.applyDoc("tool-set-adapter-mcp-tool-approvals-only", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "toolApprovals", "only"}, cmd.String("tool-set-adapter-mcp-tool-approvals-only"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-just-in-time") {
		if err := _body.applyDoc("tool-set-adapter-mcp-just-in-time", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "justInTime"}, cmd.String("tool-set-adapter-mcp-just-in-time"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-http") {
		if err := _body.applyDoc("tool-set-adapter-http", []string{"snapshot", "toolSet", "spec", "adapter", "http"}, cmd.String("tool-set-adapter-http"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi") {
		if err := _body.applyUnionFlag(unionSpec{Flag: "tool-set-adapter-openapi", Path: []string{"snapshot", "toolSet", "spec", "adapter", "openapi"}, Discriminator: "type", Required: true, Inferable: true, Parent: &unionParent{Path: []string{"snapshot", "toolSet", "spec", "adapter"}, Discriminator: "type", Tag: "openapi"}, Arms: []unionArm{{Tag: "url", Keys: []string{"url"}, Init: []string{}}, {Tag: "uploadId", Keys: []string{"uploadId"}, Init: []string{}}}}, cmd.String("tool-set-adapter-openapi"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi-include-tools") {
		if err := _body.applyDoc("tool-set-adapter-openapi-include-tools", []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "includeTools"}, cmd.String("tool-set-adapter-openapi-include-tools"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi-exclude-tools") {
		if err := _body.applyDoc("tool-set-adapter-openapi-exclude-tools", []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "excludeTools"}, cmd.String("tool-set-adapter-openapi-exclude-tools"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi-tool-approvals") {
		if err := _body.applyUnionFlag(unionSpec{Flag: "tool-set-adapter-openapi-tool-approvals", Path: []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "toolApprovals"}, Discriminator: "type", Required: false, Inferable: true, Parent: &unionParent{Path: []string{"snapshot", "toolSet", "spec", "adapter", "openapi"}, Discriminator: "type", Tag: "url"}, Arms: []unionArm{{Tag: "always", Keys: []string{"always"}, Init: []string{}}, {Tag: "only", Keys: []string{"only"}, Init: []string{"only"}}}}, cmd.String("tool-set-adapter-openapi-tool-approvals"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi-tool-approvals-only") {
		if err := _body.applyDoc("tool-set-adapter-openapi-tool-approvals-only", []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "toolApprovals", "only"}, cmd.String("tool-set-adapter-openapi-tool-approvals-only"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-bare") {
		if err := _body.applyDoc("tool-set-adapter-bare", []string{"snapshot", "toolSet", "spec", "adapter", "bare"}, cmd.String("tool-set-adapter-bare"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool") {
		if err := _body.applyDoc("tool", []string{"snapshot", "tool"}, cmd.String("tool"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config") {
		if err := _body.applyUnionFlag(unionSpec{Flag: "tool-config", Path: []string{"snapshot", "tool", "spec", "config"}, Discriminator: "type", Required: true, Inferable: true, Parent: &unionParent{Path: []string{"snapshot"}, Discriminator: "type", Tag: "tool"}, Arms: []unionArm{{Tag: "http", Keys: []string{"http"}, Init: []string{"http"}}, {Tag: "mcp", Keys: []string{"mcp"}, Init: []string{"mcp"}}, {Tag: "openapi", Keys: []string{"openapi"}, Init: []string{"openapi"}}, {Tag: "bare", Keys: []string{"bare"}, Init: []string{"bare"}}}}, cmd.String("tool-config"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-http") {
		if err := _body.applyDoc("tool-config-http", []string{"snapshot", "tool", "spec", "config", "http"}, cmd.String("tool-config-http"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-mcp") {
		if err := _body.applyDoc("tool-config-mcp", []string{"snapshot", "tool", "spec", "config", "mcp"}, cmd.String("tool-config-mcp"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-mcp-annotations") {
		if err := _body.applyDoc("tool-config-mcp-annotations", []string{"snapshot", "tool", "spec", "config", "mcp", "annotations"}, cmd.String("tool-config-mcp-annotations"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-openapi") {
		if err := _body.applyDoc("tool-config-openapi", []string{"snapshot", "tool", "spec", "config", "openapi"}, cmd.String("tool-config-openapi"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-bare") {
		if err := _body.applyDoc("tool-config-bare", []string{"snapshot", "tool", "spec", "config", "bare"}, cmd.String("tool-config-bare"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-actions") {
		if err := _body.applyDoc("tool-actions", []string{"snapshot", "tool", "spec", "actions"}, cmd.String("tool-actions"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-actions-widget-argument-exposure") {
		if err := _body.applyDoc("tool-actions-widget-argument-exposure", []string{"snapshot", "tool", "spec", "actions", "widgetArgumentExposure"}, cmd.String("tool-actions-widget-argument-exposure"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-actions-auto-mode") {
		if err := _body.applyDoc("tool-actions-auto-mode", []string{"snapshot", "tool", "spec", "actions", "autoMode"}, cmd.String("tool-actions-auto-mode"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-skill") {
		if err := _body.applyDoc("tool-set-skill", []string{"snapshot", "toolSetSkill"}, cmd.String("tool-set-skill"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-secret") {
		if err := _body.applyDoc("tool-set-secret", []string{"snapshot", "toolSetSecret"}, cmd.String("tool-set-secret"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-secret-remote") {
		if err := _body.applyDoc("tool-set-secret-remote", []string{"snapshot", "toolSetSecret", "spec", "remote"}, cmd.String("tool-set-secret-remote"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("workspace-secret") {
		if err := _body.applyDoc("workspace-secret", []string{"snapshot", "workspaceSecret"}, cmd.String("workspace-secret"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("workspace-secret-remote") {
		if err := _body.applyDoc("workspace-secret-remote", []string{"snapshot", "workspaceSecret", "spec", "remote"}, cmd.String("workspace-secret-remote"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key") {
		if err := _body.applyDoc("ai-provider-key", []string{"snapshot", "aiProviderKey"}, cmd.String("ai-provider-key"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-credentials") {
		if err := _body.applyUnionFlag(unionSpec{Flag: "ai-provider-key-credentials", Path: []string{"snapshot", "aiProviderKey", "spec", "credentials"}, Discriminator: "type", Required: false, Inferable: true, Parent: &unionParent{Path: []string{"snapshot"}, Discriminator: "type", Tag: "aiProviderKey"}, Arms: []unionArm{{Tag: "apiKey", Keys: []string{"apiKey"}, Init: []string{"apiKey"}}, {Tag: "headers", Keys: []string{"headers"}, Init: []string{"headers"}}, {Tag: "googleServiceAccount", Keys: []string{"googleServiceAccount"}, Init: []string{"googleServiceAccount"}}, {Tag: "awsAccessKey", Keys: []string{"awsAccessKey"}, Init: []string{"awsAccessKey"}}}}, cmd.String("ai-provider-key-credentials"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-credentials-google-service-account") {
		if err := _body.applyDoc("ai-provider-key-credentials-google-service-account", []string{"snapshot", "aiProviderKey", "spec", "credentials", "googleServiceAccount"}, cmd.String("ai-provider-key-credentials-google-service-account"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-credentials-aws-access-key") {
		if err := _body.applyDoc("ai-provider-key-credentials-aws-access-key", []string{"snapshot", "aiProviderKey", "spec", "credentials", "awsAccessKey"}, cmd.String("ai-provider-key-credentials-aws-access-key"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-config") {
		if err := _body.applyUnionFlag(unionSpec{Flag: "ai-provider-key-config", Path: []string{"snapshot", "aiProviderKey", "spec", "config"}, Discriminator: "type", Required: false, Inferable: true, Parent: &unionParent{Path: []string{"snapshot"}, Discriminator: "type", Tag: "aiProviderKey"}, Arms: []unionArm{{Tag: "openrouter", Keys: []string{"openrouter"}, Init: []string{"openrouter"}}, {Tag: "openai", Keys: []string{"openai"}, Init: []string{"openai"}}, {Tag: "openaiCompatible", Keys: []string{"openaiCompatible"}, Init: []string{"openaiCompatible"}}, {Tag: "vertex", Keys: []string{"vertex"}, Init: []string{"vertex"}}, {Tag: "bedrock", Keys: []string{"bedrock"}, Init: []string{"bedrock"}}}}, cmd.String("ai-provider-key-config"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-config-openrouter") {
		if err := _body.applyDoc("ai-provider-key-config-openrouter", []string{"snapshot", "aiProviderKey", "spec", "config", "openrouter"}, cmd.String("ai-provider-key-config-openrouter"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-config-openai") {
		if err := _body.applyDoc("ai-provider-key-config-openai", []string{"snapshot", "aiProviderKey", "spec", "config", "openai"}, cmd.String("ai-provider-key-config-openai"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-config-openai-compatible") {
		if err := _body.applyDoc("ai-provider-key-config-openai-compatible", []string{"snapshot", "aiProviderKey", "spec", "config", "openaiCompatible"}, cmd.String("ai-provider-key-config-openai-compatible"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-config-vertex") {
		if err := _body.applyDoc("ai-provider-key-config-vertex", []string{"snapshot", "aiProviderKey", "spec", "config", "vertex"}, cmd.String("ai-provider-key-config-vertex"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-config-bedrock") {
		if err := _body.applyDoc("ai-provider-key-config-bedrock", []string{"snapshot", "aiProviderKey", "spec", "config", "bedrock"}, cmd.String("ai-provider-key-config-bedrock"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("widget") {
		if err := _body.applyDoc("widget", []string{"snapshot", "widget"}, cmd.String("widget"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-pool") {
		if err := _body.applyDoc("agent-pool", []string{"snapshot", "agentPool"}, cmd.String("agent-pool"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule") {
		if err := _body.applyDoc("agent-schedule", []string{"snapshot", "agentSchedule"}, cmd.String("agent-schedule"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule-schedule") {
		if err := _body.applyDoc("agent-schedule-schedule", []string{"snapshot", "agentSchedule", "spec", "schedule"}, cmd.String("agent-schedule-schedule"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule-completion-notification") {
		if err := _body.applyDoc("agent-schedule-completion-notification", []string{"snapshot", "agentSchedule", "spec", "completionNotification"}, cmd.String("agent-schedule-completion-notification"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model") {
		if err := _body.applyDoc("model", []string{"snapshot", "model"}, cmd.String("model"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("telemetry-destination") {
		if err := _body.applyDoc("telemetry-destination", []string{"snapshot", "telemetryDestination"}, cmd.String("telemetry-destination"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge") {
		if err := _body.applyDoc("agent-judge", []string{"snapshot", "agentJudge"}, cmd.String("agent-judge"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge-trigger") {
		if err := _body.applyDoc("agent-judge-trigger", []string{"snapshot", "agentJudge", "spec", "trigger"}, cmd.String("agent-judge-trigger"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge-rubric") {
		if err := _body.applyDoc("agent-judge-rubric", []string{"snapshot", "agentJudge", "spec", "rubric"}, cmd.String("agent-judge-rubric"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge-info") {
		if err := _body.applyDoc("agent-judge-info", []string{"snapshot", "agentJudge", "info"}, cmd.String("agent-judge-info"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("resource-id") {
		_v, err := stringArg("resource-id", cmd.String("resource-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("resource-id", []string{"resourceId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("parent-id") {
		_v, err := stringArg("parent-id", cmd.String("parent-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("parent-id", []string{"parentId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("description") {
		_v, err := stringArg("description", cmd.String("description"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("description", []string{"description"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-name") {
		_v, err := stringArg("agent-name", cmd.String("agent-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-name", []string{"snapshot", "agent", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-external-id") {
		_v, err := stringArg("agent-external-id", cmd.String("agent-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-external-id", []string{"snapshot", "agent", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-label") {
		if err := _body.applyEntries("agent-label", []string{"snapshot", "agent", "metadata", "labels"}, cmd.StringSlice("agent-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-description") {
		_v, err := stringArg("agent-description", cmd.String("agent-description"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-description", []string{"snapshot", "agent", "spec", "description"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-webhook-events-url") {
		_v, err := stringArg("agent-webhook-events-url", cmd.String("agent-webhook-events-url"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-webhook-events-url", []string{"snapshot", "agent", "spec", "webhookEventsUrl"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-selection-mode") {
		_v, err := enumSpec{Values: []string{"VARIATION_SELECTION_MODE_RANDOM", "VARIATION_SELECTION_MODE_WEIGHTED"}, Short: []string{"random", "weighted"}}.parse("agent-variation-selection-mode", cmd.String("agent-variation-selection-mode"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-variation-selection-mode", []string{"snapshot", "agent", "spec", "variationSelectionMode"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-system-prompt-data-schema") {
		if err := _body.applyEntryDocs("agent-system-prompt-data-schema", []string{"snapshot", "agent", "spec", "systemPromptDataSchema"}, cmd.StringSlice("agent-system-prompt-data-schema")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-output-definition") {
		if err := _body.applyEntryDocs("agent-output-definition", []string{"snapshot", "agent", "spec", "outputDefinition"}, cmd.StringSlice("agent-output-definition")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-enable-episodic-memory") {
		if err := _body.set("agent-enable-episodic-memory", []string{"snapshot", "agent", "spec", "enableEpisodicMemory"}, cmd.Bool("agent-enable-episodic-memory")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-episodic-memory-ttl") {
		_v, err := stringArg("agent-episodic-memory-ttl", cmd.String("agent-episodic-memory-ttl"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-episodic-memory-ttl", []string{"snapshot", "agent", "spec", "episodicMemoryTtl"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-always-include-subject-memories") {
		if err := _body.set("agent-always-include-subject-memories", []string{"snapshot", "agent", "spec", "alwaysIncludeSubjectMemories"}, cmd.Bool("agent-always-include-subject-memories")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-telemetry-content-capture") {
		_v, err := enumSpec{Values: []string{"CONTENT_CAPTURE_NONE", "CONTENT_CAPTURE_METADATA", "CONTENT_CAPTURE_FULL"}, Short: []string{"none", "metadata", "full"}}.parse("agent-telemetry-content-capture", cmd.String("agent-telemetry-content-capture"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-telemetry-content-capture", []string{"snapshot", "agent", "spec", "telemetry", "contentCapture"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-objective-idle-timeout") {
		_v, err := stringArg("agent-objective-idle-timeout", cmd.String("agent-objective-idle-timeout"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-objective-idle-timeout", []string{"snapshot", "agent", "spec", "objectiveIdleTimeout"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-name") {
		_v, err := stringArg("agent-variation-name", cmd.String("agent-variation-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-variation-name", []string{"snapshot", "agentVariation", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-external-id") {
		_v, err := stringArg("agent-variation-external-id", cmd.String("agent-variation-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-variation-external-id", []string{"snapshot", "agentVariation", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-label") {
		if err := _body.applyEntries("agent-variation-label", []string{"snapshot", "agentVariation", "metadata", "labels"}, cmd.StringSlice("agent-variation-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-system-prompt-template") {
		_v, err := stringArg("agent-variation-system-prompt-template", cmd.String("agent-variation-system-prompt-template"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-variation-system-prompt-template", []string{"snapshot", "agentVariation", "spec", "systemPromptTemplate"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-progressive-discovery-max-tools") {
		if err := _body.set("agent-variation-progressive-discovery-max-tools", []string{"snapshot", "agentVariation", "spec", "progressiveDiscovery", "maxTools"}, cmd.Int32("agent-variation-progressive-discovery-max-tools")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-progressive-discovery-hint") {
		if err := _body.applyScalarItems("agent-variation-progressive-discovery-hint", []string{"snapshot", "agentVariation", "spec", "progressiveDiscovery", "hints"}, cmd.StringSlice("agent-variation-progressive-discovery-hint"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-constraints-max-tool-calls") {
		if err := _body.set("agent-variation-constraints-max-tool-calls", []string{"snapshot", "agentVariation", "spec", "constraints", "maxToolCalls"}, cmd.Int32("agent-variation-constraints-max-tool-calls")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-constraints-max-sub-objectives") {
		if err := _body.set("agent-variation-constraints-max-sub-objectives", []string{"snapshot", "agentVariation", "spec", "constraints", "maxSubObjectives"}, cmd.Int32("agent-variation-constraints-max-sub-objectives")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-constraints-inactivity-timeout") {
		_v, err := stringArg("agent-variation-constraints-inactivity-timeout", cmd.String("agent-variation-constraints-inactivity-timeout"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-variation-constraints-inactivity-timeout", []string{"snapshot", "agentVariation", "spec", "constraints", "inactivityTimeout"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-description") {
		_v, err := stringArg("agent-variation-description", cmd.String("agent-variation-description"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-variation-description", []string{"snapshot", "agentVariation", "spec", "description"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-model-config-model-id") {
		_v, err := stringArg("agent-variation-model-config-model-id", cmd.String("agent-variation-model-config-model-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-variation-model-config-model-id", []string{"snapshot", "agentVariation", "spec", "modelConfig", "modelId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-model-config-temperature") {
		if err := _body.set("agent-variation-model-config-temperature", []string{"snapshot", "agentVariation", "spec", "modelConfig", "temperature"}, cmd.Float32("agent-variation-model-config-temperature")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-model-config-top-p") {
		if err := _body.set("agent-variation-model-config-top-p", []string{"snapshot", "agentVariation", "spec", "modelConfig", "topP"}, cmd.Float32("agent-variation-model-config-top-p")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-model-config-top-k") {
		if err := _body.set("agent-variation-model-config-top-k", []string{"snapshot", "agentVariation", "spec", "modelConfig", "topK"}, cmd.Int32("agent-variation-model-config-top-k")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-model-config-stop-sequence") {
		if err := _body.applyScalarItems("agent-variation-model-config-stop-sequence", []string{"snapshot", "agentVariation", "spec", "modelConfig", "stopSequences"}, cmd.StringSlice("agent-variation-model-config-stop-sequence"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-model-config-max-output-tokens") {
		if err := _body.set("agent-variation-model-config-max-output-tokens", []string{"snapshot", "agentVariation", "spec", "modelConfig", "maxOutputTokens"}, cmd.Int32("agent-variation-model-config-max-output-tokens")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-model-config-reasoning-effort") {
		_v, err := enumSpec{Values: []string{"REASONING_EFFORT_NONE", "REASONING_EFFORT_LOW", "REASONING_EFFORT_MEDIUM", "REASONING_EFFORT_HIGH"}, Short: []string{"none", "low", "medium", "high"}}.parse("agent-variation-model-config-reasoning-effort", cmd.String("agent-variation-model-config-reasoning-effort"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-variation-model-config-reasoning-effort", []string{"snapshot", "agentVariation", "spec", "modelConfig", "reasoningEffort"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-model-config-caching-enabled") {
		if err := _body.set("agent-variation-model-config-caching-enabled", []string{"snapshot", "agentVariation", "spec", "modelConfig", "cachingEnabled"}, cmd.Bool("agent-variation-model-config-caching-enabled")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-model-config-streaming-enabled") {
		if err := _body.set("agent-variation-model-config-streaming-enabled", []string{"snapshot", "agentVariation", "spec", "modelConfig", "streamingEnabled"}, cmd.Bool("agent-variation-model-config-streaming-enabled")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-compaction-config-trigger-threshold") {
		if err := _body.set("agent-variation-compaction-config-trigger-threshold", []string{"snapshot", "agentVariation", "spec", "compactionConfig", "triggerThreshold"}, cmd.Float32("agent-variation-compaction-config-trigger-threshold")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-compaction-config-summarization-instructions") {
		_v, err := stringArg("agent-variation-compaction-config-summarization-instructions", cmd.String("agent-variation-compaction-config-summarization-instructions"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-variation-compaction-config-summarization-instructions", []string{"snapshot", "agentVariation", "spec", "compactionConfig", "summarization", "instructions"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-compaction-config-tool-result-clearing-preserve-recent-results") {
		if err := _body.set("agent-variation-compaction-config-tool-result-clearing-preserve-recent-results", []string{"snapshot", "agentVariation", "spec", "compactionConfig", "toolResultClearing", "preserveRecentResults"}, cmd.Int32("agent-variation-compaction-config-tool-result-clearing-preserve-recent-results")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-first-user-message-template") {
		_v, err := stringArg("agent-variation-first-user-message-template", cmd.String("agent-variation-first-user-message-template"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-variation-first-user-message-template", []string{"snapshot", "agentVariation", "spec", "firstUserMessageTemplate"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-assignment") {
		if err := _body.applyDocItems("agent-variation-assignment", []string{"snapshot", "agentVariation", "spec", "assignments"}, cmd.StringSlice("agent-variation-assignment")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-sub-agent-events") {
		_v, err := enumSpec{Values: []string{"SUB_AGENT_EVENTS_NONE", "SUB_AGENT_EVENTS_INTERACTIVE", "SUB_AGENT_EVENTS_ALL"}, Short: []string{"none", "interactive", "all"}}.parse("agent-variation-sub-agent-events", cmd.String("agent-variation-sub-agent-events"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-variation-sub-agent-events", []string{"snapshot", "agentVariation", "spec", "subAgentEvents"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-variation-skill-assignment") {
		if err := _body.applyShorthandItems("agent-variation-skill-assignment", []string{"snapshot", "agentVariation", "spec", "skillAssignments"}, cmd.StringSlice("agent-variation-skill-assignment"), shorthandSpec{Fields: []shorthandField{{Wire: "skillId", Key: "skill-id", Kind: scalarString, Enum: nil, Required: true}, {Wire: "execution", Key: "execution", Kind: scalarString, Enum: &enumSpec{Values: []string{"SKILL_EXECUTION_INLINE", "SKILL_EXECUTION_SUB_AGENT"}, Short: []string{"inline", "sub-agent"}}, Required: true}}}); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-skill-name") {
		_v, err := stringArg("agent-skill-name", cmd.String("agent-skill-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-skill-name", []string{"snapshot", "agentSkill", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-skill-external-id") {
		_v, err := stringArg("agent-skill-external-id", cmd.String("agent-skill-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-skill-external-id", []string{"snapshot", "agentSkill", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-skill-label") {
		if err := _body.applyEntries("agent-skill-label", []string{"snapshot", "agentSkill", "metadata", "labels"}, cmd.StringSlice("agent-skill-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-skill-key") {
		_v, err := stringArg("agent-skill-key", cmd.String("agent-skill-key"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-skill-key", []string{"snapshot", "agentSkill", "spec", "key"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-skill-description") {
		_v, err := stringArg("agent-skill-description", cmd.String("agent-skill-description"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-skill-description", []string{"snapshot", "agentSkill", "spec", "description"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-skill-frontmatter-license") {
		_v, err := stringArg("agent-skill-frontmatter-license", cmd.String("agent-skill-frontmatter-license"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-skill-frontmatter-license", []string{"snapshot", "agentSkill", "spec", "frontmatter", "license"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-skill-frontmatter-compatibility") {
		_v, err := stringArg("agent-skill-frontmatter-compatibility", cmd.String("agent-skill-frontmatter-compatibility"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-skill-frontmatter-compatibility", []string{"snapshot", "agentSkill", "spec", "frontmatter", "compatibility"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-skill-frontmatter-metadata") {
		if err := _body.applyEntries("agent-skill-frontmatter-metadata", []string{"snapshot", "agentSkill", "spec", "frontmatter", "metadata"}, cmd.StringSlice("agent-skill-frontmatter-metadata"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("memory-layer-name") {
		_v, err := stringArg("memory-layer-name", cmd.String("memory-layer-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("memory-layer-name", []string{"snapshot", "memoryLayer", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("memory-layer-external-id") {
		_v, err := stringArg("memory-layer-external-id", cmd.String("memory-layer-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("memory-layer-external-id", []string{"snapshot", "memoryLayer", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("memory-layer-label") {
		if err := _body.applyEntries("memory-layer-label", []string{"snapshot", "memoryLayer", "metadata", "labels"}, cmd.StringSlice("memory-layer-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("memory-layer-description") {
		_v, err := stringArg("memory-layer-description", cmd.String("memory-layer-description"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("memory-layer-description", []string{"snapshot", "memoryLayer", "spec", "description"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("memory-layer-agent-id") {
		_v, err := stringArg("memory-layer-agent-id", cmd.String("memory-layer-agent-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("memory-layer-agent-id", []string{"snapshot", "memoryLayer", "spec", "agentId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("memory-layer-episodic-key") {
		_v, err := stringArg("memory-layer-episodic-key", cmd.String("memory-layer-episodic-key"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("memory-layer-episodic-key", []string{"snapshot", "memoryLayer", "spec", "episodicKey"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("memory-entry-name") {
		_v, err := stringArg("memory-entry-name", cmd.String("memory-entry-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("memory-entry-name", []string{"snapshot", "memoryEntry", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("memory-entry-external-id") {
		_v, err := stringArg("memory-entry-external-id", cmd.String("memory-entry-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("memory-entry-external-id", []string{"snapshot", "memoryEntry", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("memory-entry-label") {
		if err := _body.applyEntries("memory-entry-label", []string{"snapshot", "memoryEntry", "metadata", "labels"}, cmd.StringSlice("memory-entry-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("memory-entry-key") {
		_v, err := stringArg("memory-entry-key", cmd.String("memory-entry-key"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("memory-entry-key", []string{"snapshot", "memoryEntry", "spec", "key"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("memory-entry-description") {
		_v, err := stringArg("memory-entry-description", cmd.String("memory-entry-description"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("memory-entry-description", []string{"snapshot", "memoryEntry", "spec", "description"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("memory-entry-content") {
		_v, err := stringArg("memory-entry-content", cmd.String("memory-entry-content"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("memory-entry-content", []string{"snapshot", "memoryEntry", "content"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-name") {
		_v, err := stringArg("tool-set-name", cmd.String("tool-set-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-name", []string{"snapshot", "toolSet", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-external-id") {
		_v, err := stringArg("tool-set-external-id", cmd.String("tool-set-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-external-id", []string{"snapshot", "toolSet", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-label") {
		if err := _body.applyEntries("tool-set-label", []string{"snapshot", "toolSet", "metadata", "labels"}, cmd.StringSlice("tool-set-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-description") {
		_v, err := stringArg("tool-set-description", cmd.String("tool-set-description"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-description", []string{"snapshot", "toolSet", "spec", "description"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-url") {
		_v, err := stringArg("tool-set-adapter-mcp-url", cmd.String("tool-set-adapter-mcp-url"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-adapter-mcp-url", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "url"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-header") {
		if err := _body.applyEntries("tool-set-adapter-mcp-header", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "headers"}, cmd.StringSlice("tool-set-adapter-mcp-header"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-include-tools-filter") {
		if err := _body.applyDocItems("tool-set-adapter-mcp-include-tools-filter", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "includeTools", "filters"}, cmd.StringSlice("tool-set-adapter-mcp-include-tools-filter")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-include-tools-operator") {
		_v, err := enumSpec{Values: []string{"OPERATOR_AND", "OPERATOR_OR"}, Short: []string{"and", "or"}}.parse("tool-set-adapter-mcp-include-tools-operator", cmd.String("tool-set-adapter-mcp-include-tools-operator"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-adapter-mcp-include-tools-operator", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "includeTools", "operator"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-exclude-tools-filter") {
		if err := _body.applyDocItems("tool-set-adapter-mcp-exclude-tools-filter", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "excludeTools", "filters"}, cmd.StringSlice("tool-set-adapter-mcp-exclude-tools-filter")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-exclude-tools-operator") {
		_v, err := enumSpec{Values: []string{"OPERATOR_AND", "OPERATOR_OR"}, Short: []string{"and", "or"}}.parse("tool-set-adapter-mcp-exclude-tools-operator", cmd.String("tool-set-adapter-mcp-exclude-tools-operator"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-adapter-mcp-exclude-tools-operator", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "excludeTools", "operator"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-tool-approvals-always") {
		if err := _body.set("tool-set-adapter-mcp-tool-approvals-always", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "toolApprovals", "always"}, cmd.Bool("tool-set-adapter-mcp-tool-approvals-always")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-tool-approvals-only-filter") {
		if err := _body.applyDocItems("tool-set-adapter-mcp-tool-approvals-only-filter", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "toolApprovals", "only", "filters"}, cmd.StringSlice("tool-set-adapter-mcp-tool-approvals-only-filter")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-tool-approvals-only-operator") {
		_v, err := enumSpec{Values: []string{"OPERATOR_AND", "OPERATOR_OR"}, Short: []string{"and", "or"}}.parse("tool-set-adapter-mcp-tool-approvals-only-operator", cmd.String("tool-set-adapter-mcp-tool-approvals-only-operator"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-adapter-mcp-tool-approvals-only-operator", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "toolApprovals", "only", "operator"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-just-in-time-enabled") {
		if err := _body.set("tool-set-adapter-mcp-just-in-time-enabled", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "justInTime", "enabled"}, cmd.Bool("tool-set-adapter-mcp-just-in-time-enabled")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-just-in-time-fail-objective-on-tool-list-error") {
		if err := _body.set("tool-set-adapter-mcp-just-in-time-fail-objective-on-tool-list-error", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "justInTime", "failObjectiveOnToolListError"}, cmd.Bool("tool-set-adapter-mcp-just-in-time-fail-objective-on-tool-list-error")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-elicitation-timeout") {
		_v, err := stringArg("tool-set-adapter-mcp-elicitation-timeout", cmd.String("tool-set-adapter-mcp-elicitation-timeout"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-adapter-mcp-elicitation-timeout", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "elicitationTimeout"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-task-timeout") {
		_v, err := stringArg("tool-set-adapter-mcp-task-timeout", cmd.String("tool-set-adapter-mcp-task-timeout"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-adapter-mcp-task-timeout", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "taskTimeout"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-mcp-skills-enabled") {
		if err := _body.set("tool-set-adapter-mcp-skills-enabled", []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "skillsEnabled"}, cmd.Bool("tool-set-adapter-mcp-skills-enabled")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-http-base-url") {
		_v, err := stringArg("tool-set-adapter-http-base-url", cmd.String("tool-set-adapter-http-base-url"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-adapter-http-base-url", []string{"snapshot", "toolSet", "spec", "adapter", "http", "baseUrl"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-http-header") {
		if err := _body.applyEntries("tool-set-adapter-http-header", []string{"snapshot", "toolSet", "spec", "adapter", "http", "headers"}, cmd.StringSlice("tool-set-adapter-http-header"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi-url") {
		_v, err := stringArg("tool-set-adapter-openapi-url", cmd.String("tool-set-adapter-openapi-url"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-adapter-openapi-url", []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "url"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi-header") {
		if err := _body.applyEntries("tool-set-adapter-openapi-header", []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "headers"}, cmd.StringSlice("tool-set-adapter-openapi-header"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi-include-tools-filter") {
		if err := _body.applyDocItems("tool-set-adapter-openapi-include-tools-filter", []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "includeTools", "filters"}, cmd.StringSlice("tool-set-adapter-openapi-include-tools-filter")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi-include-tools-operator") {
		_v, err := enumSpec{Values: []string{"OPERATOR_AND", "OPERATOR_OR"}, Short: []string{"and", "or"}}.parse("tool-set-adapter-openapi-include-tools-operator", cmd.String("tool-set-adapter-openapi-include-tools-operator"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-adapter-openapi-include-tools-operator", []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "includeTools", "operator"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi-exclude-tools-filter") {
		if err := _body.applyDocItems("tool-set-adapter-openapi-exclude-tools-filter", []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "excludeTools", "filters"}, cmd.StringSlice("tool-set-adapter-openapi-exclude-tools-filter")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi-exclude-tools-operator") {
		_v, err := enumSpec{Values: []string{"OPERATOR_AND", "OPERATOR_OR"}, Short: []string{"and", "or"}}.parse("tool-set-adapter-openapi-exclude-tools-operator", cmd.String("tool-set-adapter-openapi-exclude-tools-operator"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-adapter-openapi-exclude-tools-operator", []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "excludeTools", "operator"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi-tool-approvals-always") {
		if err := _body.set("tool-set-adapter-openapi-tool-approvals-always", []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "toolApprovals", "always"}, cmd.Bool("tool-set-adapter-openapi-tool-approvals-always")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi-tool-approvals-only-filter") {
		if err := _body.applyDocItems("tool-set-adapter-openapi-tool-approvals-only-filter", []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "toolApprovals", "only", "filters"}, cmd.StringSlice("tool-set-adapter-openapi-tool-approvals-only-filter")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi-tool-approvals-only-operator") {
		_v, err := enumSpec{Values: []string{"OPERATOR_AND", "OPERATOR_OR"}, Short: []string{"and", "or"}}.parse("tool-set-adapter-openapi-tool-approvals-only-operator", cmd.String("tool-set-adapter-openapi-tool-approvals-only-operator"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-adapter-openapi-tool-approvals-only-operator", []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "toolApprovals", "only", "operator"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi-base-url") {
		_v, err := stringArg("tool-set-adapter-openapi-base-url", cmd.String("tool-set-adapter-openapi-base-url"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-adapter-openapi-base-url", []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "baseUrl"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi-server-name") {
		_v, err := stringArg("tool-set-adapter-openapi-server-name", cmd.String("tool-set-adapter-openapi-server-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-adapter-openapi-server-name", []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "serverName"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-openapi-upload-id") {
		_v, err := stringArg("tool-set-adapter-openapi-upload-id", cmd.String("tool-set-adapter-openapi-upload-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-adapter-openapi-upload-id", []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "uploadId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-adapter-bare-content-timeout") {
		_v, err := stringArg("tool-set-adapter-bare-content-timeout", cmd.String("tool-set-adapter-bare-content-timeout"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-adapter-bare-content-timeout", []string{"snapshot", "toolSet", "spec", "adapter", "bare", "contentTimeout"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-inline-secret") {
		if err := _body.applyShorthandItems("tool-set-inline-secret", []string{"snapshot", "toolSet", "spec", "secrets"}, cmd.StringSlice("tool-set-inline-secret"), shorthandSpec{Fields: []shorthandField{{Wire: "name", Key: "name", Kind: scalarString, Enum: nil, Required: true}, {Wire: "value", Key: "value", Kind: scalarString, Enum: nil, Required: false}}, PairKey: "name", PairValue: "value"}); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-name") {
		_v, err := stringArg("tool-name", cmd.String("tool-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-name", []string{"snapshot", "tool", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-external-id") {
		_v, err := stringArg("tool-external-id", cmd.String("tool-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-external-id", []string{"snapshot", "tool", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-label") {
		if err := _body.applyEntries("tool-label", []string{"snapshot", "tool", "metadata", "labels"}, cmd.StringSlice("tool-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-description") {
		_v, err := stringArg("tool-description", cmd.String("tool-description"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-description", []string{"snapshot", "tool", "spec", "description"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-requires-approval") {
		if err := _body.set("tool-requires-approval", []string{"snapshot", "tool", "spec", "requiresApproval"}, cmd.Bool("tool-requires-approval")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-parameter") {
		if err := _body.applyEntryDocs("tool-parameter", []string{"snapshot", "tool", "spec", "parameters"}, cmd.StringSlice("tool-parameter")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-http-request-method") {
		_v, err := enumSpec{Values: []string{"GET", "POST", "PUT", "PATCH", "DELETE"}, Short: []string{"get", "post", "put", "patch", "delete"}}.parse("tool-config-http-request-method", cmd.String("tool-config-http-request-method"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-config-http-request-method", []string{"snapshot", "tool", "spec", "config", "http", "requestMethod"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-http-path") {
		_v, err := stringArg("tool-config-http-path", cmd.String("tool-config-http-path"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-config-http-path", []string{"snapshot", "tool", "spec", "config", "http", "path"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-http-query") {
		_v, err := stringArg("tool-config-http-query", cmd.String("tool-config-http-query"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-config-http-query", []string{"snapshot", "tool", "spec", "config", "http", "query"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-http-header") {
		if err := _body.applyEntries("tool-config-http-header", []string{"snapshot", "tool", "spec", "config", "http", "headers"}, cmd.StringSlice("tool-config-http-header"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-http-request-body-template") {
		_v, err := stringArg("tool-config-http-request-body-template", cmd.String("tool-config-http-request-body-template"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-config-http-request-body-template", []string{"snapshot", "tool", "spec", "config", "http", "requestBodyTemplate"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-http-request-body-content-type") {
		_v, err := stringArg("tool-config-http-request-body-content-type", cmd.String("tool-config-http-request-body-content-type"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-config-http-request-body-content-type", []string{"snapshot", "tool", "spec", "config", "http", "requestBodyContentType"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-mcp-annotations-title") {
		_v, err := stringArg("tool-config-mcp-annotations-title", cmd.String("tool-config-mcp-annotations-title"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-config-mcp-annotations-title", []string{"snapshot", "tool", "spec", "config", "mcp", "annotations", "title"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-mcp-annotations-read-only-hint") {
		if err := _body.set("tool-config-mcp-annotations-read-only-hint", []string{"snapshot", "tool", "spec", "config", "mcp", "annotations", "readOnlyHint"}, cmd.Bool("tool-config-mcp-annotations-read-only-hint")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-mcp-annotations-destructive-hint") {
		if err := _body.set("tool-config-mcp-annotations-destructive-hint", []string{"snapshot", "tool", "spec", "config", "mcp", "annotations", "destructiveHint"}, cmd.Bool("tool-config-mcp-annotations-destructive-hint")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-mcp-annotations-idempotent-hint") {
		if err := _body.set("tool-config-mcp-annotations-idempotent-hint", []string{"snapshot", "tool", "spec", "config", "mcp", "annotations", "idempotentHint"}, cmd.Bool("tool-config-mcp-annotations-idempotent-hint")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-mcp-annotations-open-world-hint") {
		if err := _body.set("tool-config-mcp-annotations-open-world-hint", []string{"snapshot", "tool", "spec", "config", "mcp", "annotations", "openWorldHint"}, cmd.Bool("tool-config-mcp-annotations-open-world-hint")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-openapi-path") {
		_v, err := stringArg("tool-config-openapi-path", cmd.String("tool-config-openapi-path"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-config-openapi-path", []string{"snapshot", "tool", "spec", "config", "openapi", "path"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-openapi-method") {
		_v, err := stringArg("tool-config-openapi-method", cmd.String("tool-config-openapi-method"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-config-openapi-method", []string{"snapshot", "tool", "spec", "config", "openapi", "method"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-config-bare-always-set-result") {
		_v, err := stringArg("tool-config-bare-always-set-result", cmd.String("tool-config-bare-always-set-result"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-config-bare-always-set-result", []string{"snapshot", "tool", "spec", "config", "bare", "alwaysSetResult"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-llm-tool-name") {
		_v, err := stringArg("tool-llm-tool-name", cmd.String("tool-llm-tool-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-llm-tool-name", []string{"snapshot", "tool", "spec", "llmToolName"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-actions-parameter-action") {
		if err := _body.applyDocItems("tool-actions-parameter-action", []string{"snapshot", "tool", "spec", "actions", "parameterActions"}, cmd.StringSlice("tool-actions-parameter-action")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-actions-result-action") {
		if err := _body.applyDocItems("tool-actions-result-action", []string{"snapshot", "tool", "spec", "actions", "resultActions"}, cmd.StringSlice("tool-actions-result-action")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-actions-widget-argument-exposure-enabled") {
		if err := _body.set("tool-actions-widget-argument-exposure-enabled", []string{"snapshot", "tool", "spec", "actions", "widgetArgumentExposure", "enabled"}, cmd.Bool("tool-actions-widget-argument-exposure-enabled")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-actions-auto-mode-question") {
		if err := _body.applyShorthandItems("tool-actions-auto-mode-question", []string{"snapshot", "tool", "spec", "actions", "autoMode", "questions"}, cmd.StringSlice("tool-actions-auto-mode-question"), shorthandSpec{Fields: []shorthandField{{Wire: "question", Key: "question", Kind: scalarString, Enum: nil, Required: true}, {Wire: "threshold", Key: "threshold", Kind: scalarFloat, Enum: nil, Required: true}}}); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-actions-auto-mode-passing-mode") {
		_v, err := enumSpec{Values: []string{"PASSING_MODE_ALL", "PASSING_MODE_NONE", "PASSING_MODE_MOST"}, Short: []string{"all", "none", "most"}}.parse("tool-actions-auto-mode-passing-mode", cmd.String("tool-actions-auto-mode-passing-mode"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-actions-auto-mode-passing-mode", []string{"snapshot", "tool", "spec", "actions", "autoMode", "passingMode"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-actions-auto-mode-failure-message") {
		_v, err := stringArg("tool-actions-auto-mode-failure-message", cmd.String("tool-actions-auto-mode-failure-message"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-actions-auto-mode-failure-message", []string{"snapshot", "tool", "spec", "actions", "autoMode", "failureMessage"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-skill-name") {
		_v, err := stringArg("tool-set-skill-name", cmd.String("tool-set-skill-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-skill-name", []string{"snapshot", "toolSetSkill", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-skill-external-id") {
		_v, err := stringArg("tool-set-skill-external-id", cmd.String("tool-set-skill-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-skill-external-id", []string{"snapshot", "toolSetSkill", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-skill-label") {
		if err := _body.applyEntries("tool-set-skill-label", []string{"snapshot", "toolSetSkill", "metadata", "labels"}, cmd.StringSlice("tool-set-skill-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-secret-name") {
		_v, err := stringArg("tool-set-secret-name", cmd.String("tool-set-secret-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-secret-name", []string{"snapshot", "toolSetSecret", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-secret-external-id") {
		_v, err := stringArg("tool-set-secret-external-id", cmd.String("tool-set-secret-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-secret-external-id", []string{"snapshot", "toolSetSecret", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-secret-label") {
		if err := _body.applyEntries("tool-set-secret-label", []string{"snapshot", "toolSetSecret", "metadata", "labels"}, cmd.StringSlice("tool-set-secret-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-secret-value") {
		_v, err := stringArg("tool-set-secret-value", cmd.String("tool-set-secret-value"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-secret-value", []string{"snapshot", "toolSetSecret", "spec", "value"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("tool-set-secret-remote-url") {
		_v, err := stringArg("tool-set-secret-remote-url", cmd.String("tool-set-secret-remote-url"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("tool-set-secret-remote-url", []string{"snapshot", "toolSetSecret", "spec", "remote", "url"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("workspace-secret-name") {
		_v, err := stringArg("workspace-secret-name", cmd.String("workspace-secret-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("workspace-secret-name", []string{"snapshot", "workspaceSecret", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("workspace-secret-external-id") {
		_v, err := stringArg("workspace-secret-external-id", cmd.String("workspace-secret-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("workspace-secret-external-id", []string{"snapshot", "workspaceSecret", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("workspace-secret-label") {
		if err := _body.applyEntries("workspace-secret-label", []string{"snapshot", "workspaceSecret", "metadata", "labels"}, cmd.StringSlice("workspace-secret-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("workspace-secret-value") {
		_v, err := stringArg("workspace-secret-value", cmd.String("workspace-secret-value"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("workspace-secret-value", []string{"snapshot", "workspaceSecret", "spec", "value"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("workspace-secret-remote-url") {
		_v, err := stringArg("workspace-secret-remote-url", cmd.String("workspace-secret-remote-url"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("workspace-secret-remote-url", []string{"snapshot", "workspaceSecret", "spec", "remote", "url"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-name") {
		_v, err := stringArg("ai-provider-key-name", cmd.String("ai-provider-key-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("ai-provider-key-name", []string{"snapshot", "aiProviderKey", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-external-id") {
		_v, err := stringArg("ai-provider-key-external-id", cmd.String("ai-provider-key-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("ai-provider-key-external-id", []string{"snapshot", "aiProviderKey", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-label") {
		if err := _body.applyEntries("ai-provider-key-label", []string{"snapshot", "aiProviderKey", "metadata", "labels"}, cmd.StringSlice("ai-provider-key-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-provider") {
		_v, err := enumSpec{Values: []string{"AI_PROVIDER_OPENROUTER", "AI_PROVIDER_OPENAI", "AI_PROVIDER_ANTHROPIC", "AI_PROVIDER_GEMINI", "AI_PROVIDER_OPENAI_COMPATIBLE", "AI_PROVIDER_VERTEX", "AI_PROVIDER_BEDROCK", "AI_PROVIDER_DEMO"}, Short: []string{"openrouter", "openai", "anthropic", "gemini", "openai-compatible", "vertex", "bedrock", "demo"}}.parse("ai-provider-key-provider", cmd.String("ai-provider-key-provider"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("ai-provider-key-provider", []string{"snapshot", "aiProviderKey", "spec", "provider"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-credentials-api-key") {
		_v, err := stringArg("ai-provider-key-credentials-api-key", cmd.String("ai-provider-key-credentials-api-key"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("ai-provider-key-credentials-api-key", []string{"snapshot", "aiProviderKey", "spec", "credentials", "apiKey", "apiKey"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-credentials-header") {
		if err := _body.applyEntries("ai-provider-key-credentials-header", []string{"snapshot", "aiProviderKey", "spec", "credentials", "headers", "headers"}, cmd.StringSlice("ai-provider-key-credentials-header"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-credentials-google-service-account-json") {
		_v, err := stringArg("ai-provider-key-credentials-google-service-account-json", cmd.String("ai-provider-key-credentials-google-service-account-json"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("ai-provider-key-credentials-google-service-account-json", []string{"snapshot", "aiProviderKey", "spec", "credentials", "googleServiceAccount", "json"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-credentials-aws-access-key-access-key-id") {
		_v, err := stringArg("ai-provider-key-credentials-aws-access-key-access-key-id", cmd.String("ai-provider-key-credentials-aws-access-key-access-key-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("ai-provider-key-credentials-aws-access-key-access-key-id", []string{"snapshot", "aiProviderKey", "spec", "credentials", "awsAccessKey", "accessKeyId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-credentials-aws-access-key-secret-access-key") {
		_v, err := stringArg("ai-provider-key-credentials-aws-access-key-secret-access-key", cmd.String("ai-provider-key-credentials-aws-access-key-secret-access-key"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("ai-provider-key-credentials-aws-access-key-secret-access-key", []string{"snapshot", "aiProviderKey", "spec", "credentials", "awsAccessKey", "secretAccessKey"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-credentials-aws-access-key-session-token") {
		_v, err := stringArg("ai-provider-key-credentials-aws-access-key-session-token", cmd.String("ai-provider-key-credentials-aws-access-key-session-token"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("ai-provider-key-credentials-aws-access-key-session-token", []string{"snapshot", "aiProviderKey", "spec", "credentials", "awsAccessKey", "sessionToken"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-config-openrouter-region") {
		_v, err := stringArg("ai-provider-key-config-openrouter-region", cmd.String("ai-provider-key-config-openrouter-region"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("ai-provider-key-config-openrouter-region", []string{"snapshot", "aiProviderKey", "spec", "config", "openrouter", "region"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-config-openai-organization-id") {
		_v, err := stringArg("ai-provider-key-config-openai-organization-id", cmd.String("ai-provider-key-config-openai-organization-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("ai-provider-key-config-openai-organization-id", []string{"snapshot", "aiProviderKey", "spec", "config", "openai", "organizationId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-config-openai-project-id") {
		_v, err := stringArg("ai-provider-key-config-openai-project-id", cmd.String("ai-provider-key-config-openai-project-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("ai-provider-key-config-openai-project-id", []string{"snapshot", "aiProviderKey", "spec", "config", "openai", "projectId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-config-openai-compatible-base-url") {
		_v, err := stringArg("ai-provider-key-config-openai-compatible-base-url", cmd.String("ai-provider-key-config-openai-compatible-base-url"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("ai-provider-key-config-openai-compatible-base-url", []string{"snapshot", "aiProviderKey", "spec", "config", "openaiCompatible", "baseUrl"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-config-vertex-project-id") {
		_v, err := stringArg("ai-provider-key-config-vertex-project-id", cmd.String("ai-provider-key-config-vertex-project-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("ai-provider-key-config-vertex-project-id", []string{"snapshot", "aiProviderKey", "spec", "config", "vertex", "projectId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-config-vertex-location") {
		_v, err := stringArg("ai-provider-key-config-vertex-location", cmd.String("ai-provider-key-config-vertex-location"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("ai-provider-key-config-vertex-location", []string{"snapshot", "aiProviderKey", "spec", "config", "vertex", "location"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("ai-provider-key-config-bedrock-region") {
		_v, err := stringArg("ai-provider-key-config-bedrock-region", cmd.String("ai-provider-key-config-bedrock-region"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("ai-provider-key-config-bedrock-region", []string{"snapshot", "aiProviderKey", "spec", "config", "bedrock", "region"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("widget-name") {
		_v, err := stringArg("widget-name", cmd.String("widget-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("widget-name", []string{"snapshot", "widget", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("widget-external-id") {
		_v, err := stringArg("widget-external-id", cmd.String("widget-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("widget-external-id", []string{"snapshot", "widget", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("widget-label") {
		if err := _body.applyEntries("widget-label", []string{"snapshot", "widget", "metadata", "labels"}, cmd.StringSlice("widget-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("widget-agent-id") {
		_v, err := stringArg("widget-agent-id", cmd.String("widget-agent-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("widget-agent-id", []string{"snapshot", "widget", "spec", "agentId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("widget-variation-id") {
		_v, err := stringArg("widget-variation-id", cmd.String("widget-variation-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("widget-variation-id", []string{"snapshot", "widget", "spec", "variationId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("widget-origin-allowlist") {
		if err := _body.applyScalarItems("widget-origin-allowlist", []string{"snapshot", "widget", "spec", "originAllowlist"}, cmd.StringSlice("widget-origin-allowlist"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-pool-name") {
		_v, err := stringArg("agent-pool-name", cmd.String("agent-pool-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-pool-name", []string{"snapshot", "agentPool", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-pool-external-id") {
		_v, err := stringArg("agent-pool-external-id", cmd.String("agent-pool-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-pool-external-id", []string{"snapshot", "agentPool", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-pool-label") {
		if err := _body.applyEntries("agent-pool-label", []string{"snapshot", "agentPool", "metadata", "labels"}, cmd.StringSlice("agent-pool-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-pool-description") {
		_v, err := stringArg("agent-pool-description", cmd.String("agent-pool-description"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-pool-description", []string{"snapshot", "agentPool", "spec", "description"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-pool-state") {
		if err := _body.applyEntryDocs("agent-pool-state", []string{"snapshot", "agentPool", "spec", "state"}, cmd.StringSlice("agent-pool-state")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-pool-assignment") {
		if err := _body.applyShorthandItems("agent-pool-assignment", []string{"snapshot", "agentPool", "spec", "assignments"}, cmd.StringSlice("agent-pool-assignment"), shorthandSpec{Fields: []shorthandField{{Wire: "agentId", Key: "agent-id", Kind: scalarString, Enum: nil, Required: true}}}); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-pool-instructions") {
		_v, err := stringArg("agent-pool-instructions", cmd.String("agent-pool-instructions"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-pool-instructions", []string{"snapshot", "agentPool", "spec", "instructions"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule-name") {
		_v, err := stringArg("agent-schedule-name", cmd.String("agent-schedule-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-schedule-name", []string{"snapshot", "agentSchedule", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule-external-id") {
		_v, err := stringArg("agent-schedule-external-id", cmd.String("agent-schedule-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-schedule-external-id", []string{"snapshot", "agentSchedule", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule-label") {
		if err := _body.applyEntries("agent-schedule-label", []string{"snapshot", "agentSchedule", "metadata", "labels"}, cmd.StringSlice("agent-schedule-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule-schedule-calendar") {
		if err := _body.applyDocItems("agent-schedule-schedule-calendar", []string{"snapshot", "agentSchedule", "spec", "schedule", "calendars"}, cmd.StringSlice("agent-schedule-schedule-calendar")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule-schedule-interval") {
		if err := _body.applyShorthandItems("agent-schedule-schedule-interval", []string{"snapshot", "agentSchedule", "spec", "schedule", "intervals"}, cmd.StringSlice("agent-schedule-schedule-interval"), shorthandSpec{Fields: []shorthandField{{Wire: "every", Key: "every", Kind: scalarString, Enum: nil, Required: false}, {Wire: "offset", Key: "offset", Kind: scalarString, Enum: nil, Required: false}}}); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule-schedule-timezone") {
		_v, err := stringArg("agent-schedule-schedule-timezone", cmd.String("agent-schedule-schedule-timezone"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-schedule-schedule-timezone", []string{"snapshot", "agentSchedule", "spec", "schedule", "timezone"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule-overlap-policy") {
		_v, err := enumSpec{Values: []string{"OVERLAP_POLICY_ALLOW", "OVERLAP_POLICY_SKIP"}, Short: []string{"allow", "skip"}}.parse("agent-schedule-overlap-policy", cmd.String("agent-schedule-overlap-policy"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-schedule-overlap-policy", []string{"snapshot", "agentSchedule", "spec", "overlapPolicy"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule-first-user-message") {
		_v, err := stringArg("agent-schedule-first-user-message", cmd.String("agent-schedule-first-user-message"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-schedule-first-user-message", []string{"snapshot", "agentSchedule", "spec", "firstUserMessage"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule-variation-id") {
		_v, err := stringArg("agent-schedule-variation-id", cmd.String("agent-schedule-variation-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-schedule-variation-id", []string{"snapshot", "agentSchedule", "spec", "variationId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule-system-prompt-data") {
		if err := _body.applyEntryDocs("agent-schedule-system-prompt-data", []string{"snapshot", "agentSchedule", "spec", "systemPromptData"}, cmd.StringSlice("agent-schedule-system-prompt-data")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule-first-user-message-data") {
		if err := _body.applyEntryDocs("agent-schedule-first-user-message-data", []string{"snapshot", "agentSchedule", "spec", "firstUserMessageData"}, cmd.StringSlice("agent-schedule-first-user-message-data")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule-completion-notification-destination") {
		if err := _body.applyDocItems("agent-schedule-completion-notification-destination", []string{"snapshot", "agentSchedule", "spec", "completionNotification", "destinations"}, cmd.StringSlice("agent-schedule-completion-notification-destination")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule-completion-notification-include-last-assistant-message") {
		if err := _body.set("agent-schedule-completion-notification-include-last-assistant-message", []string{"snapshot", "agentSchedule", "spec", "completionNotification", "includeLastAssistantMessage"}, cmd.Bool("agent-schedule-completion-notification-include-last-assistant-message")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-schedule-episodic-memory-key") {
		_v, err := stringArg("agent-schedule-episodic-memory-key", cmd.String("agent-schedule-episodic-memory-key"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-schedule-episodic-memory-key", []string{"snapshot", "agentSchedule", "spec", "episodicMemoryKey"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-name") {
		_v, err := stringArg("model-name", cmd.String("model-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("model-name", []string{"snapshot", "model", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-external-id") {
		_v, err := stringArg("model-external-id", cmd.String("model-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("model-external-id", []string{"snapshot", "model", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-label") {
		if err := _body.applyEntries("model-label", []string{"snapshot", "model", "metadata", "labels"}, cmd.StringSlice("model-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-type") {
		_v, err := enumSpec{Values: []string{"TYPE_LLM", "TYPE_DECISION"}, Short: []string{"llm", "decision"}}.parse("model-type", cmd.String("model-type"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("model-type", []string{"snapshot", "model", "spec", "type"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-provider") {
		_v, err := stringArg("model-provider", cmd.String("model-provider"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("model-provider", []string{"snapshot", "model", "spec", "provider"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-family") {
		_v, err := stringArg("model-family", cmd.String("model-family"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("model-family", []string{"snapshot", "model", "spec", "family"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-max-input-tokens") {
		if err := _body.set("model-max-input-tokens", []string{"snapshot", "model", "spec", "maxInputTokens"}, cmd.Int32("model-max-input-tokens")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-max-output-tokens") {
		if err := _body.set("model-max-output-tokens", []string{"snapshot", "model", "spec", "maxOutputTokens"}, cmd.Int32("model-max-output-tokens")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-input-price-per-million-tokens") {
		_v, err := stringArg("model-input-price-per-million-tokens", cmd.String("model-input-price-per-million-tokens"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("model-input-price-per-million-tokens", []string{"snapshot", "model", "spec", "inputPricePerMillionTokens"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-output-price-per-million-tokens") {
		_v, err := stringArg("model-output-price-per-million-tokens", cmd.String("model-output-price-per-million-tokens"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("model-output-price-per-million-tokens", []string{"snapshot", "model", "spec", "outputPricePerMillionTokens"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-cached-input-price-per-million-tokens") {
		_v, err := stringArg("model-cached-input-price-per-million-tokens", cmd.String("model-cached-input-price-per-million-tokens"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("model-cached-input-price-per-million-tokens", []string{"snapshot", "model", "spec", "cachedInputPricePerMillionTokens"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-capability") {
		if err := _body.applyDocItems("model-capability", []string{"snapshot", "model", "spec", "capabilities"}, cmd.StringSlice("model-capability")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("model-provider-model-id") {
		_v, err := stringArg("model-provider-model-id", cmd.String("model-provider-model-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("model-provider-model-id", []string{"snapshot", "model", "spec", "providerModelId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("telemetry-destination-name") {
		_v, err := stringArg("telemetry-destination-name", cmd.String("telemetry-destination-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("telemetry-destination-name", []string{"snapshot", "telemetryDestination", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("telemetry-destination-external-id") {
		_v, err := stringArg("telemetry-destination-external-id", cmd.String("telemetry-destination-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("telemetry-destination-external-id", []string{"snapshot", "telemetryDestination", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("telemetry-destination-label") {
		if err := _body.applyEntries("telemetry-destination-label", []string{"snapshot", "telemetryDestination", "metadata", "labels"}, cmd.StringSlice("telemetry-destination-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("telemetry-destination-traces-endpoint") {
		_v, err := stringArg("telemetry-destination-traces-endpoint", cmd.String("telemetry-destination-traces-endpoint"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("telemetry-destination-traces-endpoint", []string{"snapshot", "telemetryDestination", "spec", "tracesEndpoint"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("telemetry-destination-header") {
		if err := _body.applyEntries("telemetry-destination-header", []string{"snapshot", "telemetryDestination", "spec", "headers"}, cmd.StringSlice("telemetry-destination-header"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("telemetry-destination-resource-attribute") {
		if err := _body.applyEntries("telemetry-destination-resource-attribute", []string{"snapshot", "telemetryDestination", "spec", "resourceAttributes"}, cmd.StringSlice("telemetry-destination-resource-attribute"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("telemetry-destination-convention") {
		_v, err := enumSpec{Values: []string{"ATTRIBUTE_CONVENTION_GEN_AI", "ATTRIBUTE_CONVENTION_OPENINFERENCE"}, Short: []string{"gen-ai", "openinference"}}.parse("telemetry-destination-convention", cmd.String("telemetry-destination-convention"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("telemetry-destination-convention", []string{"snapshot", "telemetryDestination", "spec", "convention"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("telemetry-destination-sample-ratio") {
		if err := _body.set("telemetry-destination-sample-ratio", []string{"snapshot", "telemetryDestination", "spec", "sampleRatio"}, cmd.Float64("telemetry-destination-sample-ratio")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("telemetry-destination-disable-compression") {
		if err := _body.set("telemetry-destination-disable-compression", []string{"snapshot", "telemetryDestination", "spec", "disableCompression"}, cmd.Bool("telemetry-destination-disable-compression")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("telemetry-destination-span-attribute") {
		if err := _body.applyEntries("telemetry-destination-span-attribute", []string{"snapshot", "telemetryDestination", "spec", "spanAttributes"}, cmd.StringSlice("telemetry-destination-span-attribute"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge-name") {
		_v, err := stringArg("agent-judge-name", cmd.String("agent-judge-name"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-judge-name", []string{"snapshot", "agentJudge", "metadata", "name"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge-external-id") {
		_v, err := stringArg("agent-judge-external-id", cmd.String("agent-judge-external-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-judge-external-id", []string{"snapshot", "agentJudge", "metadata", "externalId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge-label") {
		if err := _body.applyEntries("agent-judge-label", []string{"snapshot", "agentJudge", "metadata", "labels"}, cmd.StringSlice("agent-judge-label"), scalarString, nil); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge-trigger-type") {
		_v, err := enumSpec{Values: []string{"TYPE_MANUAL", "TYPE_IDLE"}, Short: []string{"manual", "idle"}}.parse("agent-judge-trigger-type", cmd.String("agent-judge-trigger-type"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-judge-trigger-type", []string{"snapshot", "agentJudge", "spec", "trigger", "type"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge-trigger-sampling-percentage") {
		if err := _body.set("agent-judge-trigger-sampling-percentage", []string{"snapshot", "agentJudge", "spec", "trigger", "samplingPercentage"}, cmd.Float64("agent-judge-trigger-sampling-percentage")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge-trigger-max-judgements-per-objective") {
		if err := _body.set("agent-judge-trigger-max-judgements-per-objective", []string{"snapshot", "agentJudge", "spec", "trigger", "maxJudgementsPerObjective"}, cmd.Int32("agent-judge-trigger-max-judgements-per-objective")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge-rubric-criterion") {
		_v, err := stringArg("agent-judge-rubric-criterion", cmd.String("agent-judge-rubric-criterion"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-judge-rubric-criterion", []string{"snapshot", "agentJudge", "spec", "rubric", "criterion"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge-rubric-not-applicable") {
		_v, err := stringArg("agent-judge-rubric-not-applicable", cmd.String("agent-judge-rubric-not-applicable"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-judge-rubric-not-applicable", []string{"snapshot", "agentJudge", "spec", "rubric", "notApplicable"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge-rubric-level") {
		if err := _body.applyShorthandItems("agent-judge-rubric-level", []string{"snapshot", "agentJudge", "spec", "rubric", "levels"}, cmd.StringSlice("agent-judge-rubric-level"), shorthandSpec{Fields: []shorthandField{{Wire: "name", Key: "name", Kind: scalarString, Enum: nil, Required: true}, {Wire: "description", Key: "description", Kind: scalarString, Enum: nil, Required: true}}}); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge-rubric-flag-below") {
		if err := _body.set("agent-judge-rubric-flag-below", []string{"snapshot", "agentJudge", "spec", "rubric", "flagBelow"}, cmd.Int32("agent-judge-rubric-flag-below")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge-model-config") {
		if err := _body.applyDocItems("agent-judge-model-config", []string{"snapshot", "agentJudge", "spec", "modelConfigs"}, cmd.StringSlice("agent-judge-model-config")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge-info-agent-id") {
		_v, err := stringArg("agent-judge-info-agent-id", cmd.String("agent-judge-info-agent-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("agent-judge-info-agent-id", []string{"snapshot", "agentJudge", "info", "agentId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("agent-judge-info-model") {
		if err := _body.applyDocItems("agent-judge-info-model", []string{"snapshot", "agentJudge", "info", "models"}, cmd.StringSlice("agent-judge-info-model")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if err := _body.resolveUnion(unionSpec{Flag: "snapshot", Path: []string{"snapshot"}, Discriminator: "type", Required: true, Inferable: true, Arms: []unionArm{{Tag: "agent", Keys: []string{"agent"}, Init: []string{"agent"}}, {Tag: "agentVariation", Keys: []string{"agentVariation"}, Init: []string{"agentVariation"}}, {Tag: "agentSkill", Keys: []string{"agentSkill"}, Init: []string{"agentSkill"}}, {Tag: "memoryLayer", Keys: []string{"memoryLayer"}, Init: []string{"memoryLayer"}}, {Tag: "memoryEntry", Keys: []string{"memoryEntry"}, Init: []string{"memoryEntry"}}, {Tag: "toolSet", Keys: []string{"toolSet"}, Init: []string{"toolSet"}}, {Tag: "tool", Keys: []string{"tool"}, Init: []string{"tool"}}, {Tag: "toolSetSkill", Keys: []string{"toolSetSkill"}, Init: []string{"toolSetSkill"}}, {Tag: "toolSetSecret", Keys: []string{"toolSetSecret"}, Init: []string{"toolSetSecret"}}, {Tag: "workspaceSecret", Keys: []string{"workspaceSecret"}, Init: []string{"workspaceSecret"}}, {Tag: "aiProviderKey", Keys: []string{"aiProviderKey"}, Init: []string{"aiProviderKey"}}, {Tag: "widget", Keys: []string{"widget"}, Init: []string{"widget"}}, {Tag: "agentPool", Keys: []string{"agentPool"}, Init: []string{"agentPool"}}, {Tag: "agentSchedule", Keys: []string{"agentSchedule"}, Init: []string{"agentSchedule"}}, {Tag: "model", Keys: []string{"model"}, Init: []string{"model"}}, {Tag: "telemetryDestination", Keys: []string{"telemetryDestination"}, Init: []string{"telemetryDestination"}}, {Tag: "agentJudge", Keys: []string{"agentJudge"}, Init: []string{"agentJudge"}}}}); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	if err := _body.resolveUnion(unionSpec{Flag: "tool-set-adapter", Path: []string{"snapshot", "toolSet", "spec", "adapter"}, Discriminator: "type", Required: true, Inferable: true, Parent: &unionParent{Path: []string{"snapshot"}, Discriminator: "type", Tag: "toolSet"}, Arms: []unionArm{{Tag: "mcp", Keys: []string{"mcp"}, Init: []string{"mcp"}}, {Tag: "http", Keys: []string{"http"}, Init: []string{"http"}}, {Tag: "openapi", Keys: []string{"openapi"}, Init: []string{}}, {Tag: "bare", Keys: []string{"bare"}, Init: []string{"bare"}}}}); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	if err := _body.resolveUnion(unionSpec{Flag: "tool-set-adapter-mcp-tool-approvals", Path: []string{"snapshot", "toolSet", "spec", "adapter", "mcp", "toolApprovals"}, Discriminator: "type", Required: false, Inferable: true, Parent: &unionParent{Path: []string{"snapshot", "toolSet", "spec", "adapter"}, Discriminator: "type", Tag: "mcp"}, Arms: []unionArm{{Tag: "always", Keys: []string{"always"}, Init: []string{}}, {Tag: "only", Keys: []string{"only"}, Init: []string{"only"}}}}); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	if err := _body.resolveUnion(unionSpec{Flag: "tool-set-adapter-openapi", Path: []string{"snapshot", "toolSet", "spec", "adapter", "openapi"}, Discriminator: "type", Required: true, Inferable: true, Parent: &unionParent{Path: []string{"snapshot", "toolSet", "spec", "adapter"}, Discriminator: "type", Tag: "openapi"}, Arms: []unionArm{{Tag: "url", Keys: []string{"url"}, Init: []string{}}, {Tag: "uploadId", Keys: []string{"uploadId"}, Init: []string{}}}}); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	if err := _body.resolveUnion(unionSpec{Flag: "tool-set-adapter-openapi-tool-approvals", Path: []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "toolApprovals"}, Discriminator: "type", Required: false, Inferable: true, Parent: &unionParent{Path: []string{"snapshot", "toolSet", "spec", "adapter", "openapi"}, Discriminator: "type", Tag: "url"}, Arms: []unionArm{{Tag: "always", Keys: []string{"always"}, Init: []string{}}, {Tag: "only", Keys: []string{"only"}, Init: []string{"only"}}}}); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	if err := _body.resolveUnion(unionSpec{Flag: "tool-set-adapter-openapi-tool-approvals", Path: []string{"snapshot", "toolSet", "spec", "adapter", "openapi", "toolApprovals"}, Discriminator: "type", Required: false, Inferable: true, Parent: &unionParent{Path: []string{"snapshot", "toolSet", "spec", "adapter", "openapi"}, Discriminator: "type", Tag: "uploadId"}, Arms: []unionArm{{Tag: "always", Keys: []string{"always"}, Init: []string{}}, {Tag: "only", Keys: []string{"only"}, Init: []string{"only"}}}}); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	if err := _body.resolveUnion(unionSpec{Flag: "tool-config", Path: []string{"snapshot", "tool", "spec", "config"}, Discriminator: "type", Required: true, Inferable: true, Parent: &unionParent{Path: []string{"snapshot"}, Discriminator: "type", Tag: "tool"}, Arms: []unionArm{{Tag: "http", Keys: []string{"http"}, Init: []string{"http"}}, {Tag: "mcp", Keys: []string{"mcp"}, Init: []string{"mcp"}}, {Tag: "openapi", Keys: []string{"openapi"}, Init: []string{"openapi"}}, {Tag: "bare", Keys: []string{"bare"}, Init: []string{"bare"}}}}); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	if err := _body.resolveUnion(unionSpec{Flag: "ai-provider-key-credentials", Path: []string{"snapshot", "aiProviderKey", "spec", "credentials"}, Discriminator: "type", Required: false, Inferable: true, Parent: &unionParent{Path: []string{"snapshot"}, Discriminator: "type", Tag: "aiProviderKey"}, Arms: []unionArm{{Tag: "apiKey", Keys: []string{"apiKey"}, Init: []string{"apiKey"}}, {Tag: "headers", Keys: []string{"headers"}, Init: []string{"headers"}}, {Tag: "googleServiceAccount", Keys: []string{"googleServiceAccount"}, Init: []string{"googleServiceAccount"}}, {Tag: "awsAccessKey", Keys: []string{"awsAccessKey"}, Init: []string{"awsAccessKey"}}}}); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	if err := _body.resolveUnion(unionSpec{Flag: "ai-provider-key-config", Path: []string{"snapshot", "aiProviderKey", "spec", "config"}, Discriminator: "type", Required: false, Inferable: true, Parent: &unionParent{Path: []string{"snapshot"}, Discriminator: "type", Tag: "aiProviderKey"}, Arms: []unionArm{{Tag: "openrouter", Keys: []string{"openrouter"}, Init: []string{"openrouter"}}, {Tag: "openai", Keys: []string{"openai"}, Init: []string{"openai"}}, {Tag: "openaiCompatible", Keys: []string{"openaiCompatible"}, Init: []string{"openaiCompatible"}}, {Tag: "vertex", Keys: []string{"vertex"}, Init: []string{"vertex"}}, {Tag: "bedrock", Keys: []string{"bedrock"}, Init: []string{"bedrock"}}}}); err != nil {
		return cli.Exit(err.Error(), 2)
	}
	if err := _body.finish(_schema, map[string]string{"resourceId": "--resource-id", "parentId": "--parent-id", "description": "--description", "snapshot": "--snapshot", "snapshot.agent": "--agent", "snapshot.agent.metadata.name": "--agent-name", "snapshot.agent.metadata.externalId": "--agent-external-id", "snapshot.agent.metadata.labels": "--agent-label", "snapshot.agent.spec.description": "--agent-description", "snapshot.agent.spec.webhookEventsUrl": "--agent-webhook-events-url", "snapshot.agent.spec.variationSelectionMode": "--agent-variation-selection-mode", "snapshot.agent.spec.systemPromptDataSchema": "--agent-system-prompt-data-schema", "snapshot.agent.spec.outputDefinition": "--agent-output-definition", "snapshot.agent.spec.enableEpisodicMemory": "--agent-enable-episodic-memory", "snapshot.agent.spec.episodicMemoryTtl": "--agent-episodic-memory-ttl", "snapshot.agent.spec.alwaysIncludeSubjectMemories": "--agent-always-include-subject-memories", "snapshot.agent.spec.telemetry": "--agent-telemetry", "snapshot.agent.spec.telemetry.contentCapture": "--agent-telemetry-content-capture", "snapshot.agent.spec.objectiveIdleTimeout": "--agent-objective-idle-timeout", "snapshot.agentVariation": "--agent-variation", "snapshot.agentVariation.metadata.name": "--agent-variation-name", "snapshot.agentVariation.metadata.externalId": "--agent-variation-external-id", "snapshot.agentVariation.metadata.labels": "--agent-variation-label", "snapshot.agentVariation.spec.systemPromptTemplate": "--agent-variation-system-prompt-template", "snapshot.agentVariation.spec.progressiveDiscovery": "--agent-variation-progressive-discovery", "snapshot.agentVariation.spec.progressiveDiscovery.maxTools": "--agent-variation-progressive-discovery-max-tools", "snapshot.agentVariation.spec.progressiveDiscovery.hints": "--agent-variation-progressive-discovery-hint", "snapshot.agentVariation.spec.constraints": "--agent-variation-constraints", "snapshot.agentVariation.spec.constraints.maxToolCalls": "--agent-variation-constraints-max-tool-calls", "snapshot.agentVariation.spec.constraints.maxSubObjectives": "--agent-variation-constraints-max-sub-objectives", "snapshot.agentVariation.spec.constraints.inactivityTimeout": "--agent-variation-constraints-inactivity-timeout", "snapshot.agentVariation.spec.description": "--agent-variation-description", "snapshot.agentVariation.spec.modelConfig": "--agent-variation-model-config", "snapshot.agentVariation.spec.modelConfig.modelId": "--agent-variation-model-config-model-id", "snapshot.agentVariation.spec.modelConfig.temperature": "--agent-variation-model-config-temperature", "snapshot.agentVariation.spec.modelConfig.topP": "--agent-variation-model-config-top-p", "snapshot.agentVariation.spec.modelConfig.topK": "--agent-variation-model-config-top-k", "snapshot.agentVariation.spec.modelConfig.stopSequences": "--agent-variation-model-config-stop-sequence", "snapshot.agentVariation.spec.modelConfig.maxOutputTokens": "--agent-variation-model-config-max-output-tokens", "snapshot.agentVariation.spec.modelConfig.reasoningEffort": "--agent-variation-model-config-reasoning-effort", "snapshot.agentVariation.spec.modelConfig.cachingEnabled": "--agent-variation-model-config-caching-enabled", "snapshot.agentVariation.spec.modelConfig.streamingEnabled": "--agent-variation-model-config-streaming-enabled", "snapshot.agentVariation.spec.compactionConfig": "--agent-variation-compaction-config", "snapshot.agentVariation.spec.compactionConfig.triggerThreshold": "--agent-variation-compaction-config-trigger-threshold", "snapshot.agentVariation.spec.compactionConfig.summarization": "--agent-variation-compaction-config-summarization", "snapshot.agentVariation.spec.compactionConfig.summarization.instructions": "--agent-variation-compaction-config-summarization-instructions", "snapshot.agentVariation.spec.compactionConfig.toolResultClearing": "--agent-variation-compaction-config-tool-result-clearing", "snapshot.agentVariation.spec.compactionConfig.toolResultClearing.preserveRecentResults": "--agent-variation-compaction-config-tool-result-clearing-preserve-recent-results", "snapshot.agentVariation.spec.firstUserMessageTemplate": "--agent-variation-first-user-message-template", "snapshot.agentVariation.spec.assignments": "--agent-variation-assignment", "snapshot.agentVariation.spec.subAgentEvents": "--agent-variation-sub-agent-events", "snapshot.agentVariation.spec.skillAssignments": "--agent-variation-skill-assignment", "snapshot.agentSkill": "--agent-skill", "snapshot.agentSkill.metadata.name": "--agent-skill-name", "snapshot.agentSkill.metadata.externalId": "--agent-skill-external-id", "snapshot.agentSkill.metadata.labels": "--agent-skill-label", "snapshot.agentSkill.spec.key": "--agent-skill-key", "snapshot.agentSkill.spec.description": "--agent-skill-description", "snapshot.agentSkill.spec.frontmatter": "--agent-skill-frontmatter", "snapshot.agentSkill.spec.frontmatter.license": "--agent-skill-frontmatter-license", "snapshot.agentSkill.spec.frontmatter.compatibility": "--agent-skill-frontmatter-compatibility", "snapshot.agentSkill.spec.frontmatter.metadata": "--agent-skill-frontmatter-metadata", "snapshot.memoryLayer": "--memory-layer", "snapshot.memoryLayer.metadata.name": "--memory-layer-name", "snapshot.memoryLayer.metadata.externalId": "--memory-layer-external-id", "snapshot.memoryLayer.metadata.labels": "--memory-layer-label", "snapshot.memoryLayer.spec.description": "--memory-layer-description", "snapshot.memoryLayer.spec.agentId": "--memory-layer-agent-id", "snapshot.memoryLayer.spec.episodicKey": "--memory-layer-episodic-key", "snapshot.memoryEntry": "--memory-entry", "snapshot.memoryEntry.metadata.name": "--memory-entry-name", "snapshot.memoryEntry.metadata.externalId": "--memory-entry-external-id", "snapshot.memoryEntry.metadata.labels": "--memory-entry-label", "snapshot.memoryEntry.spec.key": "--memory-entry-key", "snapshot.memoryEntry.spec.description": "--memory-entry-description", "snapshot.memoryEntry.content": "--memory-entry-content", "snapshot.toolSet": "--tool-set", "snapshot.toolSet.metadata.name": "--tool-set-name", "snapshot.toolSet.metadata.externalId": "--tool-set-external-id", "snapshot.toolSet.metadata.labels": "--tool-set-label", "snapshot.toolSet.spec.description": "--tool-set-description", "snapshot.toolSet.spec.adapter": "--tool-set-adapter", "snapshot.toolSet.spec.adapter.mcp": "--tool-set-adapter-mcp", "snapshot.toolSet.spec.adapter.mcp.url": "--tool-set-adapter-mcp-url", "snapshot.toolSet.spec.adapter.mcp.headers": "--tool-set-adapter-mcp-header", "snapshot.toolSet.spec.adapter.mcp.includeTools": "--tool-set-adapter-mcp-include-tools", "snapshot.toolSet.spec.adapter.mcp.includeTools.filters": "--tool-set-adapter-mcp-include-tools-filter", "snapshot.toolSet.spec.adapter.mcp.includeTools.operator": "--tool-set-adapter-mcp-include-tools-operator", "snapshot.toolSet.spec.adapter.mcp.excludeTools": "--tool-set-adapter-mcp-exclude-tools", "snapshot.toolSet.spec.adapter.mcp.excludeTools.filters": "--tool-set-adapter-mcp-exclude-tools-filter", "snapshot.toolSet.spec.adapter.mcp.excludeTools.operator": "--tool-set-adapter-mcp-exclude-tools-operator", "snapshot.toolSet.spec.adapter.mcp.toolApprovals": "--tool-set-adapter-mcp-tool-approvals", "snapshot.toolSet.spec.adapter.mcp.toolApprovals.always": "--tool-set-adapter-mcp-tool-approvals-always", "snapshot.toolSet.spec.adapter.mcp.toolApprovals.only": "--tool-set-adapter-mcp-tool-approvals-only", "snapshot.toolSet.spec.adapter.mcp.toolApprovals.only.filters": "--tool-set-adapter-mcp-tool-approvals-only-filter", "snapshot.toolSet.spec.adapter.mcp.toolApprovals.only.operator": "--tool-set-adapter-mcp-tool-approvals-only-operator", "snapshot.toolSet.spec.adapter.mcp.justInTime": "--tool-set-adapter-mcp-just-in-time", "snapshot.toolSet.spec.adapter.mcp.justInTime.enabled": "--tool-set-adapter-mcp-just-in-time-enabled", "snapshot.toolSet.spec.adapter.mcp.justInTime.failObjectiveOnToolListError": "--tool-set-adapter-mcp-just-in-time-fail-objective-on-tool-list-error", "snapshot.toolSet.spec.adapter.mcp.elicitationTimeout": "--tool-set-adapter-mcp-elicitation-timeout", "snapshot.toolSet.spec.adapter.mcp.taskTimeout": "--tool-set-adapter-mcp-task-timeout", "snapshot.toolSet.spec.adapter.mcp.skillsEnabled": "--tool-set-adapter-mcp-skills-enabled", "snapshot.toolSet.spec.adapter.http": "--tool-set-adapter-http", "snapshot.toolSet.spec.adapter.http.baseUrl": "--tool-set-adapter-http-base-url", "snapshot.toolSet.spec.adapter.http.headers": "--tool-set-adapter-http-header", "snapshot.toolSet.spec.adapter.openapi": "--tool-set-adapter-openapi", "snapshot.toolSet.spec.adapter.openapi.url": "--tool-set-adapter-openapi-url", "snapshot.toolSet.spec.adapter.openapi.headers": "--tool-set-adapter-openapi-header", "snapshot.toolSet.spec.adapter.openapi.includeTools": "--tool-set-adapter-openapi-include-tools", "snapshot.toolSet.spec.adapter.openapi.includeTools.filters": "--tool-set-adapter-openapi-include-tools-filter", "snapshot.toolSet.spec.adapter.openapi.includeTools.operator": "--tool-set-adapter-openapi-include-tools-operator", "snapshot.toolSet.spec.adapter.openapi.excludeTools": "--tool-set-adapter-openapi-exclude-tools", "snapshot.toolSet.spec.adapter.openapi.excludeTools.filters": "--tool-set-adapter-openapi-exclude-tools-filter", "snapshot.toolSet.spec.adapter.openapi.excludeTools.operator": "--tool-set-adapter-openapi-exclude-tools-operator", "snapshot.toolSet.spec.adapter.openapi.toolApprovals": "--tool-set-adapter-openapi-tool-approvals", "snapshot.toolSet.spec.adapter.openapi.toolApprovals.always": "--tool-set-adapter-openapi-tool-approvals-always", "snapshot.toolSet.spec.adapter.openapi.toolApprovals.only": "--tool-set-adapter-openapi-tool-approvals-only", "snapshot.toolSet.spec.adapter.openapi.toolApprovals.only.filters": "--tool-set-adapter-openapi-tool-approvals-only-filter", "snapshot.toolSet.spec.adapter.openapi.toolApprovals.only.operator": "--tool-set-adapter-openapi-tool-approvals-only-operator", "snapshot.toolSet.spec.adapter.openapi.baseUrl": "--tool-set-adapter-openapi-base-url", "snapshot.toolSet.spec.adapter.openapi.serverName": "--tool-set-adapter-openapi-server-name", "snapshot.toolSet.spec.adapter.openapi.uploadId": "--tool-set-adapter-openapi-upload-id", "snapshot.toolSet.spec.adapter.bare": "--tool-set-adapter-bare", "snapshot.toolSet.spec.adapter.bare.contentTimeout": "--tool-set-adapter-bare-content-timeout", "snapshot.toolSet.spec.secrets": "--tool-set-inline-secret", "snapshot.tool": "--tool", "snapshot.tool.metadata.name": "--tool-name", "snapshot.tool.metadata.externalId": "--tool-external-id", "snapshot.tool.metadata.labels": "--tool-label", "snapshot.tool.spec.description": "--tool-description", "snapshot.tool.spec.requiresApproval": "--tool-requires-approval", "snapshot.tool.spec.parameters": "--tool-parameter", "snapshot.tool.spec.config": "--tool-config", "snapshot.tool.spec.config.http": "--tool-config-http", "snapshot.tool.spec.config.http.requestMethod": "--tool-config-http-request-method", "snapshot.tool.spec.config.http.path": "--tool-config-http-path", "snapshot.tool.spec.config.http.query": "--tool-config-http-query", "snapshot.tool.spec.config.http.headers": "--tool-config-http-header", "snapshot.tool.spec.config.http.requestBodyTemplate": "--tool-config-http-request-body-template", "snapshot.tool.spec.config.http.requestBodyContentType": "--tool-config-http-request-body-content-type", "snapshot.tool.spec.config.mcp": "--tool-config-mcp", "snapshot.tool.spec.config.mcp.annotations": "--tool-config-mcp-annotations", "snapshot.tool.spec.config.mcp.annotations.title": "--tool-config-mcp-annotations-title", "snapshot.tool.spec.config.mcp.annotations.readOnlyHint": "--tool-config-mcp-annotations-read-only-hint", "snapshot.tool.spec.config.mcp.annotations.destructiveHint": "--tool-config-mcp-annotations-destructive-hint", "snapshot.tool.spec.config.mcp.annotations.idempotentHint": "--tool-config-mcp-annotations-idempotent-hint", "snapshot.tool.spec.config.mcp.annotations.openWorldHint": "--tool-config-mcp-annotations-open-world-hint", "snapshot.tool.spec.config.openapi": "--tool-config-openapi", "snapshot.tool.spec.config.openapi.path": "--tool-config-openapi-path", "snapshot.tool.spec.config.openapi.method": "--tool-config-openapi-method", "snapshot.tool.spec.config.bare": "--tool-config-bare", "snapshot.tool.spec.config.bare.alwaysSetResult": "--tool-config-bare-always-set-result", "snapshot.tool.spec.llmToolName": "--tool-llm-tool-name", "snapshot.tool.spec.actions": "--tool-actions", "snapshot.tool.spec.actions.parameterActions": "--tool-actions-parameter-action", "snapshot.tool.spec.actions.resultActions": "--tool-actions-result-action", "snapshot.tool.spec.actions.widgetArgumentExposure": "--tool-actions-widget-argument-exposure", "snapshot.tool.spec.actions.widgetArgumentExposure.enabled": "--tool-actions-widget-argument-exposure-enabled", "snapshot.tool.spec.actions.autoMode": "--tool-actions-auto-mode", "snapshot.tool.spec.actions.autoMode.questions": "--tool-actions-auto-mode-question", "snapshot.tool.spec.actions.autoMode.passingMode": "--tool-actions-auto-mode-passing-mode", "snapshot.tool.spec.actions.autoMode.failureMessage": "--tool-actions-auto-mode-failure-message", "snapshot.toolSetSkill": "--tool-set-skill", "snapshot.toolSetSkill.metadata.name": "--tool-set-skill-name", "snapshot.toolSetSkill.metadata.externalId": "--tool-set-skill-external-id", "snapshot.toolSetSkill.metadata.labels": "--tool-set-skill-label", "snapshot.toolSetSecret": "--tool-set-secret", "snapshot.toolSetSecret.metadata.name": "--tool-set-secret-name", "snapshot.toolSetSecret.metadata.externalId": "--tool-set-secret-external-id", "snapshot.toolSetSecret.metadata.labels": "--tool-set-secret-label", "snapshot.toolSetSecret.spec.value": "--tool-set-secret-value", "snapshot.toolSetSecret.spec.remote": "--tool-set-secret-remote", "snapshot.toolSetSecret.spec.remote.url": "--tool-set-secret-remote-url", "snapshot.workspaceSecret": "--workspace-secret", "snapshot.workspaceSecret.metadata.name": "--workspace-secret-name", "snapshot.workspaceSecret.metadata.externalId": "--workspace-secret-external-id", "snapshot.workspaceSecret.metadata.labels": "--workspace-secret-label", "snapshot.workspaceSecret.spec.value": "--workspace-secret-value", "snapshot.workspaceSecret.spec.remote": "--workspace-secret-remote", "snapshot.workspaceSecret.spec.remote.url": "--workspace-secret-remote-url", "snapshot.aiProviderKey": "--ai-provider-key", "snapshot.aiProviderKey.metadata.name": "--ai-provider-key-name", "snapshot.aiProviderKey.metadata.externalId": "--ai-provider-key-external-id", "snapshot.aiProviderKey.metadata.labels": "--ai-provider-key-label", "snapshot.aiProviderKey.spec.provider": "--ai-provider-key-provider", "snapshot.aiProviderKey.spec.credentials": "--ai-provider-key-credentials", "snapshot.aiProviderKey.spec.credentials.apiKey.apiKey": "--ai-provider-key-credentials-api-key", "snapshot.aiProviderKey.spec.credentials.headers.headers": "--ai-provider-key-credentials-header", "snapshot.aiProviderKey.spec.credentials.googleServiceAccount": "--ai-provider-key-credentials-google-service-account", "snapshot.aiProviderKey.spec.credentials.googleServiceAccount.json": "--ai-provider-key-credentials-google-service-account-json", "snapshot.aiProviderKey.spec.credentials.awsAccessKey": "--ai-provider-key-credentials-aws-access-key", "snapshot.aiProviderKey.spec.credentials.awsAccessKey.accessKeyId": "--ai-provider-key-credentials-aws-access-key-access-key-id", "snapshot.aiProviderKey.spec.credentials.awsAccessKey.secretAccessKey": "--ai-provider-key-credentials-aws-access-key-secret-access-key", "snapshot.aiProviderKey.spec.credentials.awsAccessKey.sessionToken": "--ai-provider-key-credentials-aws-access-key-session-token", "snapshot.aiProviderKey.spec.config": "--ai-provider-key-config", "snapshot.aiProviderKey.spec.config.openrouter": "--ai-provider-key-config-openrouter", "snapshot.aiProviderKey.spec.config.openrouter.region": "--ai-provider-key-config-openrouter-region", "snapshot.aiProviderKey.spec.config.openai": "--ai-provider-key-config-openai", "snapshot.aiProviderKey.spec.config.openai.organizationId": "--ai-provider-key-config-openai-organization-id", "snapshot.aiProviderKey.spec.config.openai.projectId": "--ai-provider-key-config-openai-project-id", "snapshot.aiProviderKey.spec.config.openaiCompatible": "--ai-provider-key-config-openai-compatible", "snapshot.aiProviderKey.spec.config.openaiCompatible.baseUrl": "--ai-provider-key-config-openai-compatible-base-url", "snapshot.aiProviderKey.spec.config.vertex": "--ai-provider-key-config-vertex", "snapshot.aiProviderKey.spec.config.vertex.projectId": "--ai-provider-key-config-vertex-project-id", "snapshot.aiProviderKey.spec.config.vertex.location": "--ai-provider-key-config-vertex-location", "snapshot.aiProviderKey.spec.config.bedrock": "--ai-provider-key-config-bedrock", "snapshot.aiProviderKey.spec.config.bedrock.region": "--ai-provider-key-config-bedrock-region", "snapshot.widget": "--widget", "snapshot.widget.metadata.name": "--widget-name", "snapshot.widget.metadata.externalId": "--widget-external-id", "snapshot.widget.metadata.labels": "--widget-label", "snapshot.widget.spec.agentId": "--widget-agent-id", "snapshot.widget.spec.variationId": "--widget-variation-id", "snapshot.widget.spec.originAllowlist": "--widget-origin-allowlist", "snapshot.agentPool": "--agent-pool", "snapshot.agentPool.metadata.name": "--agent-pool-name", "snapshot.agentPool.metadata.externalId": "--agent-pool-external-id", "snapshot.agentPool.metadata.labels": "--agent-pool-label", "snapshot.agentPool.spec.description": "--agent-pool-description", "snapshot.agentPool.spec.state": "--agent-pool-state", "snapshot.agentPool.spec.assignments": "--agent-pool-assignment", "snapshot.agentPool.spec.instructions": "--agent-pool-instructions", "snapshot.agentSchedule": "--agent-schedule", "snapshot.agentSchedule.metadata.name": "--agent-schedule-name", "snapshot.agentSchedule.metadata.externalId": "--agent-schedule-external-id", "snapshot.agentSchedule.metadata.labels": "--agent-schedule-label", "snapshot.agentSchedule.spec.schedule": "--agent-schedule-schedule", "snapshot.agentSchedule.spec.schedule.calendars": "--agent-schedule-schedule-calendar", "snapshot.agentSchedule.spec.schedule.intervals": "--agent-schedule-schedule-interval", "snapshot.agentSchedule.spec.schedule.timezone": "--agent-schedule-schedule-timezone", "snapshot.agentSchedule.spec.overlapPolicy": "--agent-schedule-overlap-policy", "snapshot.agentSchedule.spec.firstUserMessage": "--agent-schedule-first-user-message", "snapshot.agentSchedule.spec.variationId": "--agent-schedule-variation-id", "snapshot.agentSchedule.spec.systemPromptData": "--agent-schedule-system-prompt-data", "snapshot.agentSchedule.spec.firstUserMessageData": "--agent-schedule-first-user-message-data", "snapshot.agentSchedule.spec.completionNotification": "--agent-schedule-completion-notification", "snapshot.agentSchedule.spec.completionNotification.destinations": "--agent-schedule-completion-notification-destination", "snapshot.agentSchedule.spec.completionNotification.includeLastAssistantMessage": "--agent-schedule-completion-notification-include-last-assistant-message", "snapshot.agentSchedule.spec.episodicMemoryKey": "--agent-schedule-episodic-memory-key", "snapshot.model": "--model", "snapshot.model.metadata.name": "--model-name", "snapshot.model.metadata.externalId": "--model-external-id", "snapshot.model.metadata.labels": "--model-label", "snapshot.model.spec.type": "--model-type", "snapshot.model.spec.provider": "--model-provider", "snapshot.model.spec.family": "--model-family", "snapshot.model.spec.maxInputTokens": "--model-max-input-tokens", "snapshot.model.spec.maxOutputTokens": "--model-max-output-tokens", "snapshot.model.spec.inputPricePerMillionTokens": "--model-input-price-per-million-tokens", "snapshot.model.spec.outputPricePerMillionTokens": "--model-output-price-per-million-tokens", "snapshot.model.spec.cachedInputPricePerMillionTokens": "--model-cached-input-price-per-million-tokens", "snapshot.model.spec.capabilities": "--model-capability", "snapshot.model.spec.providerModelId": "--model-provider-model-id", "snapshot.telemetryDestination": "--telemetry-destination", "snapshot.telemetryDestination.metadata.name": "--telemetry-destination-name", "snapshot.telemetryDestination.metadata.externalId": "--telemetry-destination-external-id", "snapshot.telemetryDestination.metadata.labels": "--telemetry-destination-label", "snapshot.telemetryDestination.spec.tracesEndpoint": "--telemetry-destination-traces-endpoint", "snapshot.telemetryDestination.spec.headers": "--telemetry-destination-header", "snapshot.telemetryDestination.spec.resourceAttributes": "--telemetry-destination-resource-attribute", "snapshot.telemetryDestination.spec.convention": "--telemetry-destination-convention", "snapshot.telemetryDestination.spec.sampleRatio": "--telemetry-destination-sample-ratio", "snapshot.telemetryDestination.spec.disableCompression": "--telemetry-destination-disable-compression", "snapshot.telemetryDestination.spec.spanAttributes": "--telemetry-destination-span-attribute", "snapshot.agentJudge": "--agent-judge", "snapshot.agentJudge.metadata.name": "--agent-judge-name", "snapshot.agentJudge.metadata.externalId": "--agent-judge-external-id", "snapshot.agentJudge.metadata.labels": "--agent-judge-label", "snapshot.agentJudge.spec.trigger": "--agent-judge-trigger", "snapshot.agentJudge.spec.trigger.type": "--agent-judge-trigger-type", "snapshot.agentJudge.spec.trigger.samplingPercentage": "--agent-judge-trigger-sampling-percentage", "snapshot.agentJudge.spec.trigger.maxJudgementsPerObjective": "--agent-judge-trigger-max-judgements-per-objective", "snapshot.agentJudge.spec.rubric": "--agent-judge-rubric", "snapshot.agentJudge.spec.rubric.criterion": "--agent-judge-rubric-criterion", "snapshot.agentJudge.spec.rubric.notApplicable": "--agent-judge-rubric-not-applicable", "snapshot.agentJudge.spec.rubric.levels": "--agent-judge-rubric-level", "snapshot.agentJudge.spec.rubric.flagBelow": "--agent-judge-rubric-flag-below", "snapshot.agentJudge.spec.modelConfigs": "--agent-judge-model-config", "snapshot.agentJudge.info": "--agent-judge-info", "snapshot.agentJudge.info.agentId": "--agent-judge-info-agent-id", "snapshot.agentJudge.info.models": "--agent-judge-info-model"}, _strict); err != nil {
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
