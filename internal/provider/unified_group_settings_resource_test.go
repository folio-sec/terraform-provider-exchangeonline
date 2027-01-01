package provider

import (
	"context"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"

	exchangetypes "github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/types"
)

// These tests call the resource directly, because warnings, deadlines and
// changes between plan and apply are not visible through Terraform.

// settingsModel returns the values of the resource. With timeouts, every operation gets a different one.
func settingsModel(withTimeouts bool, settings UnifiedGroupSettings) unifiedGroupSettingsModel {
	timeoutTypes := map[string]attr.Type{"create": types.StringType, "read": types.StringType, "update": types.StringType}
	m := unifiedGroupSettingsModel{
		ID: types.StringValue("id"), GroupID: types.StringValue("id"),
		UnifiedGroupSettings: settings, Timeouts: timeouts.Value{Object: types.ObjectNull(timeoutTypes)},
	}
	if withTimeouts {
		m.Timeouts.Object = types.ObjectValueMust(timeoutTypes, map[string]attr.Value{
			"create": types.StringValue("41m"), "read": types.StringValue("42m"), "update": types.StringValue("43m"),
		})
	}
	return m
}

func settingsState(t *testing.T, r *unifiedGroupSettingsResource, m *unifiedGroupSettingsModel) tfsdk.State {
	t.Helper()
	ctx := context.Background()
	var s resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &s)
	state := tfsdk.State{Schema: s.Schema, Raw: tftypes.NewValue(s.Schema.Type().TerraformType(ctx), nil)}
	if m != nil {
		require.Empty(t, state.Set(ctx, m))
	}
	return state
}

func settingsIdentity(t *testing.T, r *unifiedGroupSettingsResource) *tfsdk.ResourceIdentity {
	t.Helper()
	ctx := context.Background()
	var s resource.IdentitySchemaResponse
	r.IdentitySchema(ctx, resource.IdentitySchemaRequest{}, &s)
	return &tfsdk.ResourceIdentity{Schema: s.IdentitySchema, Raw: tftypes.NewValue(s.IdentitySchema.Type().TerraformType(ctx), nil)}
}

func runCreate(t *testing.T, r *unifiedGroupSettingsResource, plan unifiedGroupSettingsModel) diag.Diagnostics {
	t.Helper()
	p := settingsState(t, r, &plan)
	resp := resource.CreateResponse{State: settingsState(t, r, nil), Identity: settingsIdentity(t, r)}
	r.Create(context.Background(), resource.CreateRequest{Plan: tfsdk.Plan(p), Config: tfsdk.Config(p)}, &resp)
	require.Equal(t, resp.Diagnostics.HasError(), resp.State.Raw.IsNull(), "only a successful creation is saved")
	return resp.Diagnostics
}

func runUpdate(t *testing.T, r *unifiedGroupSettingsResource, config, plan, state unifiedGroupSettingsModel) diag.Diagnostics {
	t.Helper()
	before := settingsState(t, r, &state)
	resp := resource.UpdateResponse{State: before, Identity: settingsIdentity(t, r)}
	r.Update(context.Background(), resource.UpdateRequest{
		Config: tfsdk.Config(settingsState(t, r, &config)), Plan: tfsdk.Plan(settingsState(t, r, &plan)), State: before,
	}, &resp)
	return resp.Diagnostics
}

func runRead(t *testing.T, r *unifiedGroupSettingsResource, state unifiedGroupSettingsModel) diag.Diagnostics {
	t.Helper()
	s := settingsState(t, r, &state)
	resp := resource.ReadResponse{State: s, Identity: settingsIdentity(t, r)}
	r.Read(context.Background(), resource.ReadRequest{State: s}, &resp)
	return resp.Diagnostics
}

func newStubResource() (*stubGroups, *unifiedGroupSettingsResource) {
	s, u := newStub()
	return s, &unifiedGroupSettingsResource{updater: *u}
}

func aliasSettings(alias string) UnifiedGroupSettings {
	return UnifiedGroupSettings{Alias: types.StringValue(alias)}
}

func TestSettingsResource_timeouts(t *testing.T) {
	t.Parallel()
	operations := map[string]struct {
		fallback, configured time.Duration
		run                  func(r *unifiedGroupSettingsResource, withTimeouts bool) diag.Diagnostics
	}{
		"create": {5 * time.Minute, 41 * time.Minute, func(r *unifiedGroupSettingsResource, withTimeouts bool) diag.Diagnostics {
			return runCreate(t, r, settingsModel(withTimeouts, aliasSettings("new")))
		}},
		"read": {2 * time.Minute, 42 * time.Minute, func(r *unifiedGroupSettingsResource, withTimeouts bool) diag.Diagnostics {
			return runRead(t, r, settingsModel(withTimeouts, aliasSettings("old")))
		}},
		"update": {3 * time.Minute, 43 * time.Minute, func(r *unifiedGroupSettingsResource, withTimeouts bool) diag.Diagnostics {
			m := settingsModel(withTimeouts, aliasSettings("new"))
			return runUpdate(t, r, m, m, settingsModel(withTimeouts, aliasSettings("old")))
		}},
	}
	for name, operation := range operations {
		for withTimeouts, want := range map[bool]time.Duration{false: operation.fallback, true: operation.configured} {
			s, r := newStubResource()
			require.Empty(t, operation.run(r, withTimeouts), name)
			require.InDelta(t, want.Seconds(), time.Until(s.deadline).Seconds(), 10, "%s %t", name, withTimeouts)
		}
	}
}

func TestSettingsResource_warningsAndErrors(t *testing.T) {
	t.Parallel()
	model, old := settingsModel(false, aliasSettings("new")), settingsModel(false, aliasSettings("old"))
	operations := map[string]func(r *unifiedGroupSettingsResource) diag.Diagnostics{
		"create": func(r *unifiedGroupSettingsResource) diag.Diagnostics { return runCreate(t, r, model) },
		"update": func(r *unifiedGroupSettingsResource) diag.Diagnostics { return runUpdate(t, r, model, model, old) },
	}
	for name, run := range operations {
		s, r := newStubResource()
		s.messages = []string{"careful"}
		diags := run(r)
		require.False(t, diags.HasError(), name)
		require.Len(t, diags.Warnings(), 1, name)
		require.Equal(t, "careful", diags.Warnings()[0].Detail(), name)

		s, r = newStubResource()
		s.updates = []error{errFatal}
		diags = run(r)
		require.Len(t, diags.Errors(), 1, name)
		require.Contains(t, diags.Errors()[0].Detail(), "boom", name)
	}
}

// Only a creation tolerates that the group is missing.
func TestSettingsResource_missingGroup(t *testing.T) {
	t.Parallel()
	model := settingsModel(false, aliasSettings("new"))
	s, r := newStubResource()
	s.updates = []error{errMissing, nil}
	require.Empty(t, runCreate(t, r, model))
	require.Equal(t, 2, s.setCalls)

	s, r = newStubResource()
	s.updates = []error{errMissing, nil}
	require.True(t, runUpdate(t, r, model, model, settingsModel(false, aliasSettings("old"))).HasError())
	require.Equal(t, 1, s.setCalls)
}

// A timeout that only cuts the observation of the alias short must not fail the creation.
func TestSettingsResource_timeoutWhileAliasIsWatched(t *testing.T) {
	t.Parallel()
	s, r := newStubResource()
	r.updater.timing.aliasSettlePeriod = time.Hour
	s.group.WhenCreatedUTC = &exchangetypes.MultiFormatTime{Time: time.Now()}
	model := settingsModel(true, aliasSettings("new"))
	model.Timeouts.Object = types.ObjectValueMust(model.Timeouts.AttributeTypes(context.Background()), map[string]attr.Value{
		"create": types.StringValue("100ms"), "read": types.StringNull(), "update": types.StringNull(),
	})
	diags := runCreate(t, r, model)
	require.False(t, diags.HasError())
	require.Len(t, diags.Warnings(), 1)
	require.Contains(t, diags.Warnings()[0].Summary(), "not watched long enough")
}

// An update of the clients setting must not change the address lists setting.
func TestSettingsResource_addressListVisibility(t *testing.T) {
	t.Parallel()
	yes, no, null := types.BoolValue(true), types.BoolValue(false), types.BoolNull()
	run := func(configured types.Bool, remote bool) bool {
		s, r := newStubResource()
		s.group.HiddenFromAddressListsEnabled = remote
		config := settingsModel(false, UnifiedGroupSettings{HiddenFromExchangeClientsEnabled: yes, HiddenFromAddressListsEnabled: configured})
		plan := settingsModel(false, UnifiedGroupSettings{HiddenFromExchangeClientsEnabled: yes, HiddenFromAddressListsEnabled: no})
		state := settingsModel(false, UnifiedGroupSettings{HiddenFromExchangeClientsEnabled: no, HiddenFromAddressListsEnabled: no})
		require.Empty(t, runUpdate(t, r, config, plan, state))
		require.NotNil(t, s.sent.HiddenFromAddressListsEnabled)
		return s.group.HiddenFromAddressListsEnabled
	}
	require.False(t, run(null, false))
	require.True(t, run(null, true), "a value that changed after the plan is kept if it is not configured")
	require.False(t, run(no, true), "a configured value is enforced")
}
