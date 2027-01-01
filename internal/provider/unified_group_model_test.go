package provider

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
)

// settingFields returns the attribute name of every field of UnifiedGroupSettings.
func settingFields() []reflect.StructField {
	return reflect.VisibleFields(reflect.TypeFor[UnifiedGroupSettings]())
}

func TestUnifiedGroupSettings_fieldLists(t *testing.T) {
	var s UnifiedGroupSettings
	require.Equal(t, len(settingFields()), len(s.strings())+len(s.bools()))
	require.Equal(t, len(settingFields()), len(unifiedGroupBoolDescriptions)+len(unifiedGroupStringSettings()))
}

// wireNames maps every attribute to its name in requests and responses. It is
// written down here on purpose, so that it does not repeat a mistake of the code.
var wireNames = map[string][2]string{
	"alias":                {"Alias", "Alias"},
	"primary_smtp_address": {"PrimarySmtpAddress", "PrimarySmtpAddress"},
	"always_subscribe_members_to_calendar_events": {"AlwaysSubscribeMembersToCalendarEvents", "AlwaysSubscribeMembersToCalendarEvents"},
	"auto_subscribe_new_members":                  {"AutoSubscribeNewMembers", "AutoSubscribeNewMembers"},
	"calendar_member_read_only":                   {"CalendarMemberReadOnly", "CalendarMemberReadOnly"},
	"connectors_enabled":                          {"ConnectorsEnabled", "ConnectorsEnabled"},
	"hidden_from_address_lists_enabled":           {"HiddenFromAddressListsEnabled", "HiddenFromAddressListsEnabled"},
	"hidden_from_exchange_clients_enabled":        {"HiddenFromExchangeClientsEnabled", "HiddenFromExchangeClientsEnabled"},
	"require_sender_authentication_enabled":       {"RequireSenderAuthenticationEnabled", "RequireSenderAuthenticationEnabled"},
	"subscription_enabled":                        {"SubscriptionEnabled", "SubscriptionEnabled"},
	"welcome_message_enabled":                     {"UnifiedGroupWelcomeMessageEnabled", "WelcomeMessageEnabled"},
	"mail_tip":                                    {"MailTip", "MailTip"},
	"max_send_size":                               {"MaxSendSize", "MaxSendSize"},
	"max_receive_size":                            {"MaxReceiveSize", "MaxReceiveSize"},
	"custom_attribute1":                           {"CustomAttribute1", "CustomAttribute1"},
	"custom_attribute2":                           {"CustomAttribute2", "CustomAttribute2"},
	"custom_attribute3":                           {"CustomAttribute3", "CustomAttribute3"},
	"custom_attribute4":                           {"CustomAttribute4", "CustomAttribute4"},
	"custom_attribute5":                           {"CustomAttribute5", "CustomAttribute5"},
	"custom_attribute6":                           {"CustomAttribute6", "CustomAttribute6"},
	"custom_attribute7":                           {"CustomAttribute7", "CustomAttribute7"},
	"custom_attribute8":                           {"CustomAttribute8", "CustomAttribute8"},
	"custom_attribute9":                           {"CustomAttribute9", "CustomAttribute9"},
	"custom_attribute10":                          {"CustomAttribute10", "CustomAttribute10"},
	"custom_attribute11":                          {"CustomAttribute11", "CustomAttribute11"},
	"custom_attribute12":                          {"CustomAttribute12", "CustomAttribute12"},
	"custom_attribute13":                          {"CustomAttribute13", "CustomAttribute13"},
	"custom_attribute14":                          {"CustomAttribute14", "CustomAttribute14"},
	"custom_attribute15":                          {"CustomAttribute15", "CustomAttribute15"},
}

// Every attribute is sent, confirmed and read under its own name.
func TestEveryAttribute(t *testing.T) {
	require.Len(t, wireNames, len(settingFields()))
	for _, field := range settingFields() {
		name := field.Tag.Get("tfsdk")
		t.Run(name, func(t *testing.T) {
			require.Contains(t, wireNames, name)
			request, response := wireNames[name][0], wireNames[name][1]

			var plan UnifiedGroupSettings
			var value any
			switch v := reflect.ValueOf(&plan).Elem().FieldByIndex(field.Index).Addr().Interface().(type) {
			case *types.String:
				*v, value = types.StringValue("1KB"), "1KB"
			case *types.Bool:
				*v, value = types.BoolValue(true), true
			}

			p, changed := updateParameters("id", plan, UnifiedGroupSettings{})
			require.True(t, changed)
			data, err := json.Marshal(p)
			require.NoError(t, err)
			var sent map[string]any
			require.NoError(t, json.Unmarshal(data, &sent))
			require.Equal(t, map[string]any{"Identity": "id", request: value}, sent)
			require.Equal(t, []string{name}, pendingParameters(p, &users_and_groups.UnifiedGroupResponse{}))

			// A response that only contains this property changes only this attribute.
			data, err = json.Marshal(map[string]any{response: value})
			require.NoError(t, err)
			var group users_and_groups.UnifiedGroupResponse
			require.NoError(t, json.Unmarshal(data, &group))
			require.Empty(t, pendingParameters(p, &group))

			var got, want UnifiedGroupSettings
			want.refresh(&users_and_groups.UnifiedGroupResponse{})
			reflect.ValueOf(&want).Elem().FieldByIndex(field.Index).Set(reflect.ValueOf(plan).FieldByIndex(field.Index))
			got.refresh(&group)
			require.Equal(t, want, got)

			_, changed = updateParameters("id", plan, plan)
			require.False(t, changed)
		})
	}
}

func TestUpdateParameters_skipsNullAndUnknown(t *testing.T) {
	plan := UnifiedGroupSettings{Alias: types.StringUnknown(), AutoSubscribeNewMembers: types.BoolUnknown(), MaxSendSize: types.StringNull()}
	p, changed := updateParameters("id", plan, UnifiedGroupSettings{})
	require.False(t, changed)
	require.Equal(t, users_and_groups.UnifiedGroupRequestUpdateParameters{Identity: "id"}, p)
}

func TestPlanSideEffects(t *testing.T) {
	yes, no := types.BoolValue(true), types.BoolValue(false)
	state := UnifiedGroupSettings{
		Alias: types.StringValue("a"), PrimarySmtpAddress: types.StringValue("a@example.com"),
		HiddenFromAddressListsEnabled: no, HiddenFromExchangeClientsEnabled: no,
		SubscriptionEnabled: yes, AutoSubscribeNewMembers: no, AlwaysSubscribeMembersToCalendarEvents: no,
	}

	t.Run("nothing changes", func(t *testing.T) {
		require.Equal(t, state, planSideEffects(UnifiedGroupSettings{}, state, state))
	})
	t.Run("the address can follow the alias unless configured", func(t *testing.T) {
		plan := state
		plan.Alias = types.StringValue("b")
		require.True(t, planSideEffects(UnifiedGroupSettings{}, plan, state).PrimarySmtpAddress.IsUnknown())
		require.Equal(t, state.PrimarySmtpAddress, planSideEffects(UnifiedGroupSettings{PrimarySmtpAddress: state.PrimarySmtpAddress}, plan, state).PrimarySmtpAddress)
	})
	t.Run("subscription settings affect each other unless configured", func(t *testing.T) {
		settings := func(s *UnifiedGroupSettings) []*types.Bool {
			return []*types.Bool{&s.SubscriptionEnabled, &s.AutoSubscribeNewMembers, &s.AlwaysSubscribeMembersToCalendarEvents}
		}
		for changed := range 3 {
			plan, config := state, UnifiedGroupSettings{}
			value := types.BoolValue(!settings(&plan)[changed].ValueBool())
			*settings(&plan)[changed], *settings(&config)[changed] = value, value

			got := planSideEffects(config, plan, state)
			for i, v := range settings(&got) {
				if i == changed {
					require.Equal(t, value, *v)
				} else {
					require.True(t, v.IsUnknown(), "setting %d after a change of %d", i, changed)
				}
			}

			// Configured values stay as they are.
			require.Equal(t, plan, planSideEffects(plan, plan, state))
		}
	})
}

func TestFillUnknown(t *testing.T) {
	s := UnifiedGroupSettings{Alias: types.StringValue("planned"), MailTip: types.StringUnknown(), ConnectorsEnabled: types.BoolUnknown(), SubscriptionEnabled: types.BoolValue(false)}
	s.fillUnknown(&users_and_groups.UnifiedGroupResponse{Alias: "remote", ConnectorsEnabled: true, SubscriptionEnabled: true})
	require.Equal(t, types.StringValue("planned"), s.Alias)
	require.Equal(t, types.StringValue(""), s.MailTip)
	require.Equal(t, types.BoolValue(true), s.ConnectorsEnabled)
	require.Equal(t, types.BoolValue(false), s.SubscriptionEnabled)
}

func TestRefresh_keepsNotation(t *testing.T) {
	s := UnifiedGroupSettings{PrimarySmtpAddress: types.StringValue("A@example.com"), MaxSendSize: types.StringValue("1024 KB"), MaxReceiveSize: types.StringValue("1MB")}
	s.refresh(&users_and_groups.UnifiedGroupResponse{PrimarySmtpAddress: "a@example.com", MaxSendSize: "1 MB (1,048,576 bytes)", MaxReceiveSize: "2 MB (2,097,152 bytes)"})
	require.Equal(t, "A@example.com", s.PrimarySmtpAddress.ValueString())
	require.Equal(t, "1024 KB", s.MaxSendSize.ValueString())
	require.Equal(t, "2MB", s.MaxReceiveSize.ValueString())
}

func TestPendingParameters_equivalentValues(t *testing.T) {
	address, size := "A@example.com", "1024 KB"
	p := users_and_groups.UnifiedGroupRequestUpdateParameters{PrimarySmtpAddress: &address, MaxSendSize: &size}
	require.Empty(t, pendingParameters(p, &users_and_groups.UnifiedGroupResponse{PrimarySmtpAddress: "a@example.com", MaxSendSize: "1 MB (1,048,576 bytes)"}))
}
