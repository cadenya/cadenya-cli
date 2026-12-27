package commands

import (
	cli "github.com/urfave/cli/v3"

	sdk "go.cadenya.com/cadenya-go"
)

const bodySchemaAgentSchedulesUpdate = "{\"$defs\":{\"AgentScheduleSpec\":{\"properties\":{\"completionNotification\":{\"$ref\":\"AgentScheduleSpec_CompletionNotification\",\"description\":\"Who to notify when an objective this schedule created completes. Unset\\n sends nothing.\"},\"episodicMemoryKey\":{\"description\":\"The episodic memory key of every objective this schedule creates, the same\\n as ObjectiveEpisodicConfig.key. Schedules of one agent that set the same\\n key share memory with each other, and with the agent's other objectives\\n that use it and have no tenant or subject. When unset, the key is\\n `schedule:` followed by the schedule's ID, so each schedule has its own\\n memory. Changing it does not move memories already stored. Ignored while\\n the agent has enable_episodic_memory off.\",\"type\":\"string\"},\"firstUserMessage\":{\"description\":\"Optional explicit first user message passed to CreateObjective on each fire.\\n Becomes the first user message in the objective's chat history. When unset, the\\n fired objective defers to the selected variation's first_user_message_template.\",\"type\":\"string\"},\"firstUserMessageData\":{\"additionalProperties\":{},\"description\":\"Optional data rendered into the variation's first_user_message_template when\\n each fired objective is created. Separate from `system_prompt_data`, which\\n renders the system prompt template.\",\"type\":\"object\"},\"overlapPolicy\":{\"$ref\":\"AgentScheduleSpecOverlapPolicy\",\"description\":\"What to do when the previous run is still in flight. Defaults to SKIP.\"},\"schedule\":{\"$ref\":\"AgentScheduleSpec_Schedule\",\"description\":\"When to fire. Required.\"},\"systemPromptData\":{\"additionalProperties\":{},\"description\":\"Optional data rendered into the variation's system_prompt_template when each\\n fired objective is created. If the agent has a system_prompt_data_schema,\\n this must satisfy it.\",\"type\":\"object\"},\"variationId\":{\"description\":\"Optional explicit variation. When unset, the agent's variation_selection_mode\\n chooses per fire.\",\"type\":\"string\"}},\"required\":[\"schedule\"],\"type\":\"object\"},\"AgentScheduleSpecOverlapPolicy\":{\"enum\":[\"OVERLAP_POLICY_ALLOW\",\"OVERLAP_POLICY_SKIP\"],\"enumShort\":{\"allow\":\"OVERLAP_POLICY_ALLOW\",\"skip\":\"OVERLAP_POLICY_SKIP\"},\"type\":\"string\"},\"AgentScheduleSpec_CompletionNotification\":{\"properties\":{\"destinations\":{\"description\":\"Where to send the notification. The same destination may not be listed\\n twice.\",\"items\":{\"$ref\":\"NotificationDestination\"},\"type\":\"array\"},\"includeLastAssistantMessage\":{\"description\":\"Include the agent's last message in the notification, or its structured\\n output when the agent has an output definition. Off by default, because\\n it sends the objective's content outside Cadenya. Long messages are\\n shortened.\",\"type\":\"boolean\"}},\"required\":[\"destinations\"],\"type\":\"object\"},\"AgentScheduleSpec_Schedule\":{\"properties\":{\"calendars\":{\"description\":\"Wall-clock rules. May be empty if `intervals` is non-empty.\",\"items\":{\"$ref\":\"Schedule_Calendar\"},\"type\":\"array\"},\"intervals\":{\"description\":\"Duration-based rules. May be empty if `calendars` is non-empty.\",\"items\":{\"$ref\":\"Schedule_Interval\"},\"type\":\"array\"},\"timezone\":{\"description\":\"IANA tz name (e.g. \\\"America/New_York\\\"). Required. Applies to calendars;\\n intervals fire on wall-clock cadence anchored in this zone.\",\"type\":\"string\"}},\"type\":\"object\"},\"EmailNotificationDestination\":{\"properties\":{\"address\":{\"description\":\"The address to send to. It must belong to a member of the workspace, and\\n is checked again at delivery: a member who has since been removed is not\\n sent anything.\",\"type\":\"string\"}},\"required\":[\"address\"],\"type\":\"object\"},\"NotificationDestination\":{\"discriminator\":{\"propertyName\":\"type\"},\"oneOf\":[{\"$ref\":\"NotificationDestination_Email\"}]},\"NotificationDestination_Email\":{\"properties\":{\"email\":{\"$ref\":\"EmailNotificationDestination\",\"description\":\"Sends an email.\"},\"type\":{\"const\":\"email\"}},\"required\":[\"type\",\"email\"],\"type\":\"object\"},\"Schedule_Calendar\":{\"properties\":{\"comment\":{\"type\":\"string\"},\"dayOfMonth\":{\"items\":{\"$ref\":\"Schedule_Range\"},\"type\":\"array\"},\"dayOfWeek\":{\"items\":{\"$ref\":\"Schedule_Range\"},\"type\":\"array\"},\"hour\":{\"items\":{\"$ref\":\"Schedule_Range\"},\"type\":\"array\"},\"minute\":{\"items\":{\"$ref\":\"Schedule_Range\"},\"type\":\"array\"},\"month\":{\"items\":{\"$ref\":\"Schedule_Range\"},\"type\":\"array\"},\"second\":{\"items\":{\"$ref\":\"Schedule_Range\"},\"type\":\"array\"}},\"type\":\"object\"},\"Schedule_Interval\":{\"properties\":{\"every\":{\"type\":\"string\"},\"offset\":{\"description\":\"Phase shift within `every`. Must be < `every` (enforced at runtime).\",\"type\":\"string\"}},\"type\":\"object\"},\"Schedule_Range\":{\"properties\":{\"end\":{\"type\":\"integer\"},\"start\":{\"type\":\"integer\"},\"step\":{\"type\":\"integer\"}},\"type\":\"object\"},\"UpdateResourceMetadata\":{\"properties\":{\"externalId\":{\"description\":\"External ID for the resource (e.g., a workflow ID from an external system)\",\"type\":\"string\"},\"labels\":{\"additionalProperties\":{\"type\":\"string\"},\"description\":\"Key-value pairs for categorization and filtering. Values are 0-63\\n alphanumeric characters with \\\"-\\\", \\\"_\\\", or \\\".\\\" allowed between; keys\\n follow the same shape and additionally accept an optional DNS-subdomain\\n prefix (e.g. \\\"cadenya.com/\\\") of at most 253 characters.\\n Examples: {\\\"environment\\\": \\\"production\\\", \\\"team\\\": \\\"platform\\\", \\\"version\\\": \\\"v2\\\"}\",\"type\":\"object\"},\"name\":{\"description\":\"Human-readable name for the resource (e.g., \\\"Customer Support Agent\\\", \\\"Email Tool\\\")\",\"type\":\"string\"}},\"required\":[\"name\"],\"type\":\"object\"}},\"properties\":{\"metadata\":{\"$ref\":\"UpdateResourceMetadata\"},\"spec\":{\"$ref\":\"AgentScheduleSpec\"},\"updateMask\":{\"type\":\"string\"}},\"type\":\"object\"}"

// AgentSchedulesUpdateConversion is the typed request produced from one urfave command.
type AgentSchedulesUpdateConversion struct {
	Params sdk.AgentScheduleUpdateParams
	Body   any
}

// ConvertAgentSchedulesUpdate reads urfave values according to Redwood's operation IR.
func ConvertAgentSchedulesUpdate(cmd *cli.Command, out *AgentSchedulesUpdateConversion) error {
	values := map[string]any{}
	if cmd.IsSet("workspace-id") {
		values["workspaceId"] = cmd.String("workspace-id")
	}
	_schema := parseBodySchema(bodySchemaAgentSchedulesUpdate)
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
	if cmd.IsSet("schedule") {
		if err := _body.applyDoc("schedule", []string{"spec", "schedule"}, cmd.String("schedule"), _schema, _strict); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("completion-notification") {
		if err := _body.applyDoc("completion-notification", []string{"spec", "completionNotification"}, cmd.String("completion-notification"), _schema, _strict); err != nil {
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
	if cmd.IsSet("schedule-calendar") {
		if err := _body.applyDocItems("schedule-calendar", []string{"spec", "schedule", "calendars"}, cmd.StringSlice("schedule-calendar")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("schedule-interval") {
		if err := _body.applyShorthandItems("schedule-interval", []string{"spec", "schedule", "intervals"}, cmd.StringSlice("schedule-interval"), shorthandSpec{Fields: []shorthandField{{Wire: "every", Key: "every", Kind: scalarString, Enum: nil, Required: false}, {Wire: "offset", Key: "offset", Kind: scalarString, Enum: nil, Required: false}}}); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("schedule-timezone") {
		_v, err := stringArg("schedule-timezone", cmd.String("schedule-timezone"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("schedule-timezone", []string{"spec", "schedule", "timezone"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("overlap-policy") {
		_v, err := enumSpec{Values: []string{"OVERLAP_POLICY_ALLOW", "OVERLAP_POLICY_SKIP"}, Short: []string{"allow", "skip"}}.parse("overlap-policy", cmd.String("overlap-policy"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("overlap-policy", []string{"spec", "overlapPolicy"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("first-user-message") {
		_v, err := stringArg("first-user-message", cmd.String("first-user-message"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("first-user-message", []string{"spec", "firstUserMessage"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("variation-id") {
		_v, err := stringArg("variation-id", cmd.String("variation-id"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("variation-id", []string{"spec", "variationId"}, _v); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("system-prompt-data") {
		if err := _body.applyEntryDocs("system-prompt-data", []string{"spec", "systemPromptData"}, cmd.StringSlice("system-prompt-data")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("first-user-message-data") {
		if err := _body.applyEntryDocs("first-user-message-data", []string{"spec", "firstUserMessageData"}, cmd.StringSlice("first-user-message-data")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("completion-notification-destination") {
		if err := _body.applyDocItems("completion-notification-destination", []string{"spec", "completionNotification", "destinations"}, cmd.StringSlice("completion-notification-destination")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("completion-notification-include-last-assistant-message") {
		if err := _body.set("completion-notification-include-last-assistant-message", []string{"spec", "completionNotification", "includeLastAssistantMessage"}, cmd.Bool("completion-notification-include-last-assistant-message")); err != nil {
			return cli.Exit(err.Error(), 2)
		}
	}
	if cmd.IsSet("episodic-memory-key") {
		_v, err := stringArg("episodic-memory-key", cmd.String("episodic-memory-key"))
		if err != nil {
			return cli.Exit(err.Error(), 2)
		}
		if err := _body.set("episodic-memory-key", []string{"spec", "episodicMemoryKey"}, _v); err != nil {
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
	if err := _body.finish(_schema, map[string]string{"metadata": "--metadata", "metadata.name": "--name", "metadata.externalId": "--external-id", "metadata.labels": "--label", "spec": "--spec", "spec.schedule": "--schedule", "spec.schedule.calendars": "--schedule-calendar", "spec.schedule.intervals": "--schedule-interval", "spec.schedule.timezone": "--schedule-timezone", "spec.overlapPolicy": "--overlap-policy", "spec.firstUserMessage": "--first-user-message", "spec.variationId": "--variation-id", "spec.systemPromptData": "--system-prompt-data", "spec.firstUserMessageData": "--first-user-message-data", "spec.completionNotification": "--completion-notification", "spec.completionNotification.destinations": "--completion-notification-destination", "spec.completionNotification.includeLastAssistantMessage": "--completion-notification-include-last-assistant-message", "spec.episodicMemoryKey": "--episodic-memory-key", "updateMask": "--update-mask"}, _strict); err != nil {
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
