package provider

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
)

const customAttributeCount = 15

// UnifiedGroupSettings holds the attributes shared by the settings resource and the data source.
type UnifiedGroupSettings struct {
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

func (s *UnifiedGroupSettings) customAttributes() [customAttributeCount]*types.String {
	return [...]*types.String{
		&s.CustomAttribute1, &s.CustomAttribute2, &s.CustomAttribute3, &s.CustomAttribute4, &s.CustomAttribute5,
		&s.CustomAttribute6, &s.CustomAttribute7, &s.CustomAttribute8, &s.CustomAttribute9, &s.CustomAttribute10,
		&s.CustomAttribute11, &s.CustomAttribute12, &s.CustomAttribute13, &s.CustomAttribute14, &s.CustomAttribute15,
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
func (s *UnifiedGroupSettings) refresh(g *users_and_groups.UnifiedGroupResponse) {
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

// updateParameters returns the parameters that turn state into plan. Values
// that are not managed or did not change are omitted. On creation, state is the
// zero value, so that every configured value is sent.
func updateParameters(groupID string, plan, state UnifiedGroupSettings) (users_and_groups.UnifiedGroupRequestUpdateParameters, bool) {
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

	// Exchange copies a changed HiddenFromExchangeClientsEnabled to
	// HiddenFromAddressListsEnabled unless both are sent.
	if p.HiddenFromExchangeClientsEnabled != nil && p.HiddenFromAddressListsEnabled == nil {
		if v := plan.HiddenFromAddressListsEnabled; !v.IsNull() && !v.IsUnknown() {
			p.HiddenFromAddressListsEnabled = v.ValueBoolPointer()
		}
	}

	return p, changed
}

// isApplied reports whether the group already has all values in p.
func isApplied(p users_and_groups.UnifiedGroupRequestUpdateParameters, g *users_and_groups.UnifiedGroupResponse) bool {
	str := func(want *string, got string, same func(a, b string) bool) bool {
		return want == nil || *want == got || (same != nil && same(*want, got))
	}
	boolean := func(want *bool, got bool) bool {
		return want == nil || *want == got
	}

	applied := str(p.Alias, g.Alias, nil) &&
		str(p.PrimarySmtpAddress, g.PrimarySmtpAddress, strings.EqualFold) &&
		boolean(p.AlwaysSubscribeMembersToCalendarEvents, g.AlwaysSubscribeMembersToCalendarEvents) &&
		boolean(p.AutoSubscribeNewMembers, g.AutoSubscribeNewMembers) &&
		boolean(p.CalendarMemberReadOnly, g.CalendarMemberReadOnly) &&
		boolean(p.ConnectorsEnabled, g.ConnectorsEnabled) &&
		boolean(p.HiddenFromAddressListsEnabled, g.HiddenFromAddressListsEnabled) &&
		boolean(p.HiddenFromExchangeClientsEnabled, g.HiddenFromExchangeClientsEnabled) &&
		boolean(p.RequireSenderAuthenticationEnabled, g.RequireSenderAuthenticationEnabled) &&
		boolean(p.SubscriptionEnabled, g.SubscriptionEnabled) &&
		boolean(p.UnifiedGroupWelcomeMessageEnabled, g.WelcomeMessageEnabled) &&
		str(p.MailTip, mailTipText(g.MailTip), nil) &&
		str(p.MaxSendSize, normalizeSize(g.MaxSendSize), sameSize) &&
		str(p.MaxReceiveSize, normalizeSize(g.MaxReceiveSize), sameSize)

	remote := remoteCustomAttributes(g)
	for i, want := range parameterCustomAttributes(&p) {
		applied = applied && str(*want, remote[i], nil)
	}
	return applied
}
