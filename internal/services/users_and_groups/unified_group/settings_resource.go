package unified_group

import (
	"context"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/providerdata"
	"github.com/folio-sec/terraform-provider-exchangeonline/internal/validate"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
)

const (
	defaultCreateTimeout = 5 * time.Minute
	defaultReadTimeout   = 2 * time.Minute
	defaultUpdateTimeout = 3 * time.Minute
)

var (
	_ resource.ResourceWithConfigure   = (*settingsResource)(nil)
	_ resource.ResourceWithImportState = (*settingsResource)(nil)
	_ resource.ResourceWithIdentity    = (*settingsResource)(nil)
	_ resource.ResourceWithModifyPlan  = (*settingsResource)(nil)
)

type settingsResource struct {
	updater updater
}

type settingsIdentityModel struct {
	GroupID types.String `tfsdk:"group_id"`
}

type settingsResourceModel struct {
	ID      types.String `tfsdk:"id"`
	GroupID types.String `tfsdk:"group_id"`
	Settings
	Timeouts timeouts.Value `tfsdk:"timeouts"`
}

func NewSettingsResource() resource.Resource {
	return &settingsResource{updater: updater{timing: defaultTiming}}
}

func (r *settingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_unified_group_settings"
}

func (r *settingsResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attributes := map[string]schema.Attribute{
		"id": schema.StringAttribute{
			MarkdownDescription: "The same value as `group_id`.",
			Computed:            true,
			PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"group_id": schema.StringAttribute{
			MarkdownDescription: "The Entra object ID of the Microsoft 365 group. Changing this forces a new resource to be created.",
			Required:            true,
			Validators:          []validator.String{validate.UUID()},
			PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
		},
		"timeouts": timeouts.Attributes(ctx, timeouts.Opts{Create: true, Read: true, Update: true}),
	}
	addSettingsResourceAttributes(attributes)

	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the Exchange Online settings of an existing Microsoft 365 group, for example one created with `exchangeonline_unified_group` or `azuread_group`.\n\n" +
			"Settings that are not configured are left unchanged. Destroying this resource does not change the group.\n\n" +
			"~> Use only one `exchangeonline_unified_group_settings` per group.\n\n" +
			"## Use with `azuread_group`\n\n" +
			"Add `mail_nickname` to `ignore_changes` and set `alias` here. Changing `mail_nickname` replaces the group.\n\n" +
			"These settings exist in both resources. Manage each one in only one of them, and add it to `ignore_changes` in `azuread_group` if it is managed here. " +
			"With a service principal, only this resource can change them.\n\n" +
			"| `azuread_group` | `exchangeonline_unified_group_settings` |\n|---|---|\n" +
			"| `auto_subscribe_new_members` | `auto_subscribe_new_members` |\n" +
			"| `external_senders_allowed` | `require_sender_authentication_enabled` (inverted) |\n" +
			"| `hide_from_address_lists` | `hidden_from_address_lists_enabled` |\n" +
			"| `hide_from_outlook_clients` | `hidden_from_exchange_clients_enabled` |\n\n" +
			"~> Changes take a few minutes to reach Microsoft Graph. Updating `azuread_group` before that can fail with a 403 error " +
			"or revert these settings, even with `ignore_changes`. Apply again after a few minutes.\n\n" +
			"Exchange Online resets the alias of a new group once. If `alias` is set right after the group was created, the creation of this resource takes up to a minute longer.",
		Attributes: attributes,
	}
}

func (r *settingsResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"group_id": identityschema.StringAttribute{
				Description:       "The Entra object ID of the Microsoft 365 group.",
				RequiredForImport: true,
			},
		},
	}
}

func (r *settingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if data := providerdata.From(req.ProviderData, &resp.Diagnostics); data != nil {
		r.updater.groups = data.Exchange.UnifiedGroup
	}
}

func (r *settingsResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var config, plan, state settingsResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.Settings = planSideEffects(config.Settings, keepNotation(plan.Settings, state.Settings), state.Settings)
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

func (r *settingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan settingsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	timeout, diags := plan.Timeouts.Create(ctx, defaultCreateTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	groupID := plan.GroupID.ValueString()
	// The whole timeout is used, unlike in the data source: a group that appears late
	// is more likely here than a wrong ID, and the user would have to apply again.
	group, err := r.updater.waitForGroup(ctx, groupID, timeout)
	if err != nil {
		resp.Diagnostics.AddError("Unable to find the Microsoft 365 group in Exchange Online",
			err.Error()+"\n\nCheck that group_id is the object ID of a Microsoft 365 group. Security groups are not supported.")
		return
	}

	if parameters, changed := updateParameters(groupID, plan.Settings, Settings{}); changed {
		if changesAddressListVisibility(parameters) {
			parameters.HiddenFromAddressListsEnabled = &group.HiddenFromAddressListsEnabled
		}
		var warnings []warning
		group, warnings, err = r.updater.update(ctx, parameters, true)
		addWarnings(&resp.Diagnostics, warnings)
		if err != nil {
			resp.Diagnostics.AddError("Unable to apply the Microsoft 365 group settings", err.Error())
			return
		}
	}

	plan.ID = plan.GroupID
	plan.fillUnknown(group)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(resp.Identity.Set(ctx, settingsIdentityModel{GroupID: plan.GroupID})...)
}

func (r *settingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state settingsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	timeout, diags := state.Timeouts.Read(ctx, defaultReadTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	group, err := r.updater.find(ctx, state.GroupID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read the Microsoft 365 group settings", err.Error())
		return
	}
	if group == nil {
		tflog.Warn(ctx, "the Microsoft 365 group no longer exists, removing its settings from the state", map[string]any{"group_id": state.GroupID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}

	state.ID = state.GroupID
	state.refresh(group)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(resp.Identity.Set(ctx, settingsIdentityModel{GroupID: state.GroupID})...)
}

func (r *settingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var config, plan, state settingsResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	timeout, diags := plan.Timeouts.Update(ctx, defaultUpdateTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	groupID := plan.GroupID.ValueString()
	var group *users_and_groups.UnifiedGroupResponse
	var warnings []warning
	var err error
	if parameters, changed := updateParameters(groupID, plan.Settings, state.Settings); changed {
		if changesAddressListVisibility(parameters) {
			parameters.HiddenFromAddressListsEnabled = config.HiddenFromAddressListsEnabled.ValueBoolPointer()
		}
		if changesAddressListVisibility(parameters) {
			// Not configured here. The state can be outdated, for example with a saved plan.
			group, err = r.updater.get(ctx, groupID)
			if err != nil {
				resp.Diagnostics.AddError("Unable to update the Microsoft 365 group settings", err.Error())
				return
			}
			parameters.HiddenFromAddressListsEnabled = &group.HiddenFromAddressListsEnabled
		}
		group, warnings, err = r.updater.update(ctx, parameters, false)
	} else {
		group, err = r.updater.get(ctx, groupID)
	}
	addWarnings(&resp.Diagnostics, warnings)
	if err != nil {
		resp.Diagnostics.AddError("Unable to update the Microsoft 365 group settings", err.Error())
		return
	}

	plan.ID = plan.GroupID
	plan.fillUnknown(group)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(resp.Identity.Set(ctx, settingsIdentityModel{GroupID: plan.GroupID})...)
}

// Delete does not change the group. Exchange has no "unset" for these settings, and
// the values from before the creation can be outdated.
func (r *settingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var groupID types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("group_id"), &groupID)...)
	tflog.Info(ctx, "the Microsoft 365 group keeps its current settings", map[string]any{"group_id": groupID.ValueString()})
}

func (r *settingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importGroupID(ctx, req, resp)
}

func importGroupID(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	groupID := req.ID
	if groupID == "" {
		var identity settingsIdentityModel
		resp.Diagnostics.Append(req.Identity.Get(ctx, &identity)...)
		groupID = identity.GroupID.ValueString()
	}
	if !validate.IsUUID(groupID) {
		resp.Diagnostics.AddError("Invalid import ID", "The import ID must be the Entra object ID of the group, in lowercase.")
		return
	}
	resource.ImportStatePassthroughWithIdentity(ctx, path.Root("group_id"), path.Root("group_id"), req, resp)
}

func addWarnings(diags *diag.Diagnostics, warnings []warning) {
	for _, w := range warnings {
		diags.AddWarning(w.summary, w.detail)
	}
}
