package provider

import (
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var (
	uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	// mailTipMarkup matches what Exchange removes or rewrites: markup, line breaks
	// and surrounding white space. The value could never be confirmed.
	mailTipMarkup = regexp.MustCompile(`<[A-Za-z/!?]|[\r\n\t]|^\s|\s$`)
)

func uuidValidator() validator.String {
	return stringvalidator.RegexMatches(uuidPattern, "must be a lowercase UUID")
}

var unifiedGroupBoolDescriptions = map[string]string{
	"always_subscribe_members_to_calendar_events": "Whether new members are subscribed to calendar events.",
	"auto_subscribe_new_members":                  "Whether new members are subscribed to conversations and calendar events.",
	"calendar_member_read_only":                   "Whether members have read-only access to the group calendar.",
	"connectors_enabled":                          "Whether connectors can be used in the group.",
	"hidden_from_address_lists_enabled":           "Whether the group is hidden from the global address list and other address lists.",
	"hidden_from_exchange_clients_enabled":        "Whether the group is hidden from Outlook clients. This does not change `hidden_from_address_lists_enabled`, unlike `Set-UnifiedGroup`.",
	"require_sender_authentication_enabled":       "Whether only authenticated (internal) senders can send to the group. This is the opposite of `external_senders_allowed` in `azuread_group`.",
	"subscription_enabled":                        "Whether subscriptions to conversations and calendar events are enabled. `auto_subscribe_new_members` must be `false` to disable this.",
	"welcome_message_enabled":                     "Whether a welcome message is sent to new members.",
}

type stringSetting struct {
	description string
	validators  []validator.String
}

func unifiedGroupStringSettings() map[string]stringSetting {
	size := []validator.String{stringvalidator.RegexMatches(sizePattern, "must be a whole number followed by B, KB, MB or GB, or unlimited")}
	settings := map[string]stringSetting{
		"alias": {
			description: "The Exchange alias. Changing it does not change `primary_smtp_address`.",
			validators:  []validator.String{stringvalidator.LengthBetween(1, 64)},
		},
		"primary_smtp_address": {
			description: "The primary email address. Exchange keeps the previous address as a secondary address.",
			validators:  []validator.String{stringvalidator.LengthAtLeast(3)},
		},
		"mail_tip": {
			description: "The text shown to senders. An empty string removes it. Markup, HTML entities, line breaks and surrounding white space are not supported.",
			validators: []validator.String{
				stringvalidator.UTF8LengthAtMost(175),
				rejecting{check: mailTipMarkup.MatchString, message: "must not contain markup, line breaks, tabs or surrounding white space"},
				rejecting{check: hasHTMLEntity, message: "must not contain HTML entities such as &amp;, write the character itself"},
			},
		},
		"max_send_size":    {description: "The maximum size of messages sent by the group, for example `35MB` or `unlimited`.", validators: size},
		"max_receive_size": {description: "The maximum size of messages sent to the group, for example `36MB` or `unlimited`.", validators: size},
	}
	for i := 1; i <= customAttributeCount; i++ {
		settings[fmt.Sprintf("custom_attribute%d", i)] = stringSetting{
			description: fmt.Sprintf("The value of `CustomAttribute%d`. An empty string removes it.", i),
			validators:  []validator.String{stringvalidator.UTF8LengthAtMost(1024)},
		}
	}
	return settings
}

// addSettingsResourceAttributes makes all settings Optional and Computed without
// defaults. A default would overwrite settings that are managed elsewhere, for
// example by azuread_group.
func addSettingsResourceAttributes(attributes map[string]schema.Attribute) {
	for name, description := range unifiedGroupBoolDescriptions {
		attributes[name] = schema.BoolAttribute{
			MarkdownDescription: description,
			Optional:            true,
			Computed:            true,
			PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
		}
	}
	for name, setting := range unifiedGroupStringSettings() {
		attributes[name] = schema.StringAttribute{
			MarkdownDescription: setting.description,
			Optional:            true,
			Computed:            true,
			Validators:          setting.validators,
			PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		}
	}
}

func addSettingsDataSourceAttributes(attributes map[string]datasourceschema.Attribute) {
	for name, description := range unifiedGroupBoolDescriptions {
		attributes[name] = datasourceschema.BoolAttribute{MarkdownDescription: description, Computed: true}
	}
	for name, setting := range unifiedGroupStringSettings() {
		attributes[name] = datasourceschema.StringAttribute{MarkdownDescription: setting.description, Computed: true}
	}
}
