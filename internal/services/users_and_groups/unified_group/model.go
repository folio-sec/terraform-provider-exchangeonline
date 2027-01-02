package unified_group

import (
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
)

const customAttributeCount = 15

// Settings holds the attributes shared by the settings resource and the data source.
type Settings struct {
	Alias                                  types.String `tfsdk:"alias"`
	PrimarySmtpAddress                     types.String `tfsdk:"primary_smtp_address"`
	AlwaysSubscribeMembersToCalendarEvents types.Bool   `tfsdk:"always_subscribe_members_to_calendar_events"`
	AutoSubscribeNewMembers                types.Bool   `tfsdk:"auto_subscribe_new_members"`
	CalendarMemberReadOnly                 types.Bool   `tfsdk:"calendar_member_read_only"`
	ConnectorsEnabled                      types.Bool   `tfsdk:"connectors_enabled"`
	HiddenFromAddressListsEnabled          types.Bool   `tfsdk:"hidden_from_address_lists_enabled"`
	HiddenFromExchangeClientsEnabled       types.Bool   `tfsdk:"hidden_from_exchange_clients_enabled"`
	RequireSenderAuthenticationEnabled     types.Bool   `tfsdk:"require_sender_authentication_enabled"`
	SubscriptionEnabled                    types.Bool   `tfsdk:"subscription_enabled"`
	WelcomeMessageEnabled                  types.Bool   `tfsdk:"welcome_message_enabled"`
	MailTip                                types.String `tfsdk:"mail_tip"`
	MaxSendSize                            types.String `tfsdk:"max_send_size"`
	MaxReceiveSize                         types.String `tfsdk:"max_receive_size"`
	CustomAttribute1                       types.String `tfsdk:"custom_attribute1"`
	CustomAttribute2                       types.String `tfsdk:"custom_attribute2"`
	CustomAttribute3                       types.String `tfsdk:"custom_attribute3"`
	CustomAttribute4                       types.String `tfsdk:"custom_attribute4"`
	CustomAttribute5                       types.String `tfsdk:"custom_attribute5"`
	CustomAttribute6                       types.String `tfsdk:"custom_attribute6"`
	CustomAttribute7                       types.String `tfsdk:"custom_attribute7"`
	CustomAttribute8                       types.String `tfsdk:"custom_attribute8"`
	CustomAttribute9                       types.String `tfsdk:"custom_attribute9"`
	CustomAttribute10                      types.String `tfsdk:"custom_attribute10"`
	CustomAttribute11                      types.String `tfsdk:"custom_attribute11"`
	CustomAttribute12                      types.String `tfsdk:"custom_attribute12"`
	CustomAttribute13                      types.String `tfsdk:"custom_attribute13"`
	CustomAttribute14                      types.String `tfsdk:"custom_attribute14"`
	CustomAttribute15                      types.String `tfsdk:"custom_attribute15"`
}

func (s *Settings) customAttributes() [customAttributeCount]*types.String {
	return [...]*types.String{
		&s.CustomAttribute1, &s.CustomAttribute2, &s.CustomAttribute3, &s.CustomAttribute4, &s.CustomAttribute5,
		&s.CustomAttribute6, &s.CustomAttribute7, &s.CustomAttribute8, &s.CustomAttribute9, &s.CustomAttribute10,
		&s.CustomAttribute11, &s.CustomAttribute12, &s.CustomAttribute13, &s.CustomAttribute14, &s.CustomAttribute15,
	}
}

func (s *Settings) strings() []*types.String {
	custom := s.customAttributes()
	return append([]*types.String{&s.Alias, &s.PrimarySmtpAddress, &s.MailTip, &s.MaxSendSize, &s.MaxReceiveSize}, custom[:]...)
}

func (s *Settings) bools() []*types.Bool {
	return []*types.Bool{
		&s.AlwaysSubscribeMembersToCalendarEvents, &s.AutoSubscribeNewMembers, &s.CalendarMemberReadOnly, &s.ConnectorsEnabled,
		&s.HiddenFromAddressListsEnabled, &s.HiddenFromExchangeClientsEnabled, &s.RequireSenderAuthenticationEnabled,
		&s.SubscriptionEnabled, &s.WelcomeMessageEnabled,
	}
}

func remoteCustomAttributes(g *users_and_groups.UnifiedGroupResponse) [customAttributeCount]string {
	return [...]string{
		g.CustomAttribute1, g.CustomAttribute2, g.CustomAttribute3, g.CustomAttribute4, g.CustomAttribute5,
		g.CustomAttribute6, g.CustomAttribute7, g.CustomAttribute8, g.CustomAttribute9, g.CustomAttribute10,
		g.CustomAttribute11, g.CustomAttribute12, g.CustomAttribute13, g.CustomAttribute14, g.CustomAttribute15,
	}
}

func parameterCustomAttributes(p *users_and_groups.UnifiedGroupRequestUpdateParameters) [customAttributeCount]**string {
	return [...]**string{
		&p.CustomAttribute1, &p.CustomAttribute2, &p.CustomAttribute3, &p.CustomAttribute4, &p.CustomAttribute5,
		&p.CustomAttribute6, &p.CustomAttribute7, &p.CustomAttribute8, &p.CustomAttribute9, &p.CustomAttribute10,
		&p.CustomAttribute11, &p.CustomAttribute12, &p.CustomAttribute13, &p.CustomAttribute14, &p.CustomAttribute15,
	}
}

// refresh overwrites the settings with the remote values. A current value that
// means the same as the remote one keeps its notation.
func (s *Settings) refresh(g *users_and_groups.UnifiedGroupResponse) {
	keep := func(current *types.String, remote string, same func(a, b string) bool) {
		if current.IsNull() || current.IsUnknown() || !same(current.ValueString(), remote) {
			*current = types.StringValue(remote)
		}
	}

	s.Alias = types.StringValue(g.Alias)
	keep(&s.PrimarySmtpAddress, g.PrimarySmtpAddress, strings.EqualFold)
	s.AlwaysSubscribeMembersToCalendarEvents = types.BoolValue(g.AlwaysSubscribeMembersToCalendarEvents)
	s.AutoSubscribeNewMembers = types.BoolValue(g.AutoSubscribeNewMembers)
	s.CalendarMemberReadOnly = types.BoolValue(g.CalendarMemberReadOnly)
	s.ConnectorsEnabled = types.BoolValue(g.ConnectorsEnabled)
	s.HiddenFromAddressListsEnabled = types.BoolValue(g.HiddenFromAddressListsEnabled)
	s.HiddenFromExchangeClientsEnabled = types.BoolValue(g.HiddenFromExchangeClientsEnabled)
	s.RequireSenderAuthenticationEnabled = types.BoolValue(g.RequireSenderAuthenticationEnabled)
	s.SubscriptionEnabled = types.BoolValue(g.SubscriptionEnabled)
	s.WelcomeMessageEnabled = types.BoolValue(g.WelcomeMessageEnabled)
	s.MailTip = types.StringValue(mailTipText(g.MailTip))
	keep(&s.MaxSendSize, normalizeSize(g.MaxSendSize), sameSize)
	keep(&s.MaxReceiveSize, normalizeSize(g.MaxReceiveSize), sameSize)

	remote := remoteCustomAttributes(g)
	for i, attribute := range s.customAttributes() {
		*attribute = types.StringValue(remote[i])
	}
}

// fillUnknown sets the values that were unknown in the plan. Known values have
// to stay as planned, even if someone changed the group in the meantime:
// Terraform rejects a different result, and the next refresh shows the change.
func (s *Settings) fillUnknown(g *users_and_groups.UnifiedGroupResponse) {
	remote := *s
	remote.refresh(g)

	remoteStrings, remoteBools := remote.strings(), remote.bools()
	for i, v := range s.strings() {
		if v.IsUnknown() {
			*v = *remoteStrings[i]
		}
	}
	for i, v := range s.bools() {
		if v.IsUnknown() {
			*v = *remoteBools[i]
		}
	}
}

// keepNotation removes differences that are only a matter of notation. They
// appear after an import, because the state then has the notation of refresh.
func keepNotation(plan, state Settings) Settings {
	keep := func(plan *types.String, state types.String, same func(a, b string) bool) {
		if !plan.IsNull() && !plan.IsUnknown() && !state.IsNull() && same(plan.ValueString(), state.ValueString()) {
			*plan = state
		}
	}
	keep(&plan.PrimarySmtpAddress, state.PrimarySmtpAddress, strings.EqualFold)
	keep(&plan.MaxSendSize, state.MaxSendSize, sameSize)
	keep(&plan.MaxReceiveSize, state.MaxReceiveSize, sameSize)
	return plan
}

// planSideEffects adjusts the planned values of settings that are not
// configured, but that Exchange changes together with another setting.
func planSideEffects(config, plan, state Settings) Settings {
	// An email address policy can derive the address from the alias. Terraform
	// rejects a result that differs from the plan, so the plan has to be unknown.
	if config.PrimarySmtpAddress.IsNull() && !plan.Alias.Equal(state.Alias) {
		plan.PrimarySmtpAddress = types.StringUnknown()
	}

	if !plan.SubscriptionEnabled.Equal(state.SubscriptionEnabled) ||
		!plan.AutoSubscribeNewMembers.Equal(state.AutoSubscribeNewMembers) ||
		!plan.AlwaysSubscribeMembersToCalendarEvents.Equal(state.AlwaysSubscribeMembersToCalendarEvents) {
		if config.SubscriptionEnabled.IsNull() {
			plan.SubscriptionEnabled = types.BoolUnknown()
		}
		if config.AutoSubscribeNewMembers.IsNull() {
			plan.AutoSubscribeNewMembers = types.BoolUnknown()
		}
		if config.AlwaysSubscribeMembersToCalendarEvents.IsNull() {
			plan.AlwaysSubscribeMembersToCalendarEvents = types.BoolUnknown()
		}
	}

	return plan
}

// updateParameters returns the parameters that turn state into plan. Values
// that are not managed or did not change are omitted. On creation, state is the
// zero value, so that every configured value is sent.
func updateParameters(groupID string, plan, state Settings) (users_and_groups.UnifiedGroupRequestUpdateParameters, bool) {
	changed := false
	str := func(plan, state types.String) *string {
		if plan.IsNull() || plan.IsUnknown() || plan.Equal(state) {
			return nil
		}
		changed = true
		return plan.ValueStringPointer()
	}
	boolean := func(plan, state types.Bool) *bool {
		if plan.IsNull() || plan.IsUnknown() || plan.Equal(state) {
			return nil
		}
		changed = true
		return plan.ValueBoolPointer()
	}

	p := users_and_groups.UnifiedGroupRequestUpdateParameters{
		Identity:                               groupID,
		Alias:                                  str(plan.Alias, state.Alias),
		PrimarySmtpAddress:                     str(plan.PrimarySmtpAddress, state.PrimarySmtpAddress),
		AlwaysSubscribeMembersToCalendarEvents: boolean(plan.AlwaysSubscribeMembersToCalendarEvents, state.AlwaysSubscribeMembersToCalendarEvents),
		AutoSubscribeNewMembers:                boolean(plan.AutoSubscribeNewMembers, state.AutoSubscribeNewMembers),
		CalendarMemberReadOnly:                 boolean(plan.CalendarMemberReadOnly, state.CalendarMemberReadOnly),
		ConnectorsEnabled:                      boolean(plan.ConnectorsEnabled, state.ConnectorsEnabled),
		HiddenFromAddressListsEnabled:          boolean(plan.HiddenFromAddressListsEnabled, state.HiddenFromAddressListsEnabled),
		HiddenFromExchangeClientsEnabled:       boolean(plan.HiddenFromExchangeClientsEnabled, state.HiddenFromExchangeClientsEnabled),
		RequireSenderAuthenticationEnabled:     boolean(plan.RequireSenderAuthenticationEnabled, state.RequireSenderAuthenticationEnabled),
		SubscriptionEnabled:                    boolean(plan.SubscriptionEnabled, state.SubscriptionEnabled),
		UnifiedGroupWelcomeMessageEnabled:      boolean(plan.WelcomeMessageEnabled, state.WelcomeMessageEnabled),
		MailTip:                                str(plan.MailTip, state.MailTip),
		MaxSendSize:                            str(plan.MaxSendSize, state.MaxSendSize),
		MaxReceiveSize:                         str(plan.MaxReceiveSize, state.MaxReceiveSize),
	}

	planned, current := plan.customAttributes(), state.customAttributes()
	for i, parameter := range parameterCustomAttributes(&p) {
		*parameter = str(*planned[i], *current[i])
	}

	return p, changed
}

// changesAddressListVisibility reports whether HiddenFromAddressListsEnabled has
// to be sent along. Exchange copies a changed HiddenFromExchangeClientsEnabled to
// it unless both are sent. That would overwrite a setting that is not configured
// here, and that can be managed by azuread_group.
func changesAddressListVisibility(p users_and_groups.UnifiedGroupRequestUpdateParameters) bool {
	return p.HiddenFromExchangeClientsEnabled != nil && p.HiddenFromAddressListsEnabled == nil
}

// pendingParameters returns names instead of a bool, so that a timeout can report what is missing.
func pendingParameters(p users_and_groups.UnifiedGroupRequestUpdateParameters, g *users_and_groups.UnifiedGroupResponse) []string {
	var pending []string
	str := func(name string, want *string, got string, same func(a, b string) bool) {
		if want != nil && *want != got && (same == nil || !same(*want, got)) {
			pending = append(pending, name)
		}
	}
	boolean := func(name string, want *bool, got bool) {
		if want != nil && *want != got {
			pending = append(pending, name)
		}
	}

	str("alias", p.Alias, g.Alias, nil)
	str("primary_smtp_address", p.PrimarySmtpAddress, g.PrimarySmtpAddress, strings.EqualFold)
	boolean("always_subscribe_members_to_calendar_events", p.AlwaysSubscribeMembersToCalendarEvents, g.AlwaysSubscribeMembersToCalendarEvents)
	boolean("auto_subscribe_new_members", p.AutoSubscribeNewMembers, g.AutoSubscribeNewMembers)
	boolean("calendar_member_read_only", p.CalendarMemberReadOnly, g.CalendarMemberReadOnly)
	boolean("connectors_enabled", p.ConnectorsEnabled, g.ConnectorsEnabled)
	boolean("hidden_from_address_lists_enabled", p.HiddenFromAddressListsEnabled, g.HiddenFromAddressListsEnabled)
	boolean("hidden_from_exchange_clients_enabled", p.HiddenFromExchangeClientsEnabled, g.HiddenFromExchangeClientsEnabled)
	boolean("require_sender_authentication_enabled", p.RequireSenderAuthenticationEnabled, g.RequireSenderAuthenticationEnabled)
	boolean("subscription_enabled", p.SubscriptionEnabled, g.SubscriptionEnabled)
	boolean("welcome_message_enabled", p.UnifiedGroupWelcomeMessageEnabled, g.WelcomeMessageEnabled)
	str("mail_tip", p.MailTip, mailTipText(g.MailTip), nil)
	str("max_send_size", p.MaxSendSize, normalizeSize(g.MaxSendSize), sameSize)
	str("max_receive_size", p.MaxReceiveSize, normalizeSize(g.MaxReceiveSize), sameSize)

	remote := remoteCustomAttributes(g)
	for i, want := range parameterCustomAttributes(&p) {
		str(fmt.Sprintf("custom_attribute%d", i+1), *want, remote[i], nil)
	}
	return pending
}
