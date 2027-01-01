package provider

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

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
)

const (
	defaultCreateTimeout = 5 * time.Minute
	defaultReadTimeout   = 2 * time.Minute
	defaultUpdateTimeout = 3 * time.Minute
)

var (
	_ resource.ResourceWithConfigure   = (*unifiedGroupSettingsResource)(nil)
	_ resource.ResourceWithImportState = (*unifiedGroupSettingsResource)(nil)
	_ resource.ResourceWithIdentity    = (*unifiedGroupSettingsResource)(nil)
	_ resource.ResourceWithModifyPlan  = (*unifiedGroupSettingsResource)(nil)
)

type unifiedGroupSettingsResource struct {
	updater unifiedGroupUpdater
}

type unifiedGroupIdentityModel struct {
	GroupID types.String `tfsdk:"group_id"`
}

type unifiedGroupSettingsModel struct {
	ID      types.String `tfsdk:"id"`
	GroupID types.String `tfsdk:"group_id"`
	UnifiedGroupSettings
	Timeouts timeouts.Value `tfsdk:"timeouts"`
}

func newUnifiedGroupSettingsResource() resource.Resource {
	return &unifiedGroupSettingsResource{}
}

func (r *unifiedGroupSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_unified_group_settings"
}

func (r *unifiedGroupSettingsResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attributes := map[string]schema.Attribute{
		"id": schema.StringAttribute{
			MarkdownDescription: "The same value as `group_id`.",
			Computed:            true,
			PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"group_id": schema.StringAttribute{
			MarkdownDescription: "The Entra object ID of the Microsoft 365 group. Changing this forces a new resource to be created.",
			Required:            true,
			Validators:          []validator.String{uuidValidator()},
			PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
		},
		"timeouts": timeouts.Attributes(ctx, timeouts.Opts{Create: true, Read: true, Update: true}),
	}
	addSettingsResourceAttributes(attributes)

	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the Exchange Online settings of an existing Microsoft 365 group, " +
			"for example one that is managed by `azuread_group`.\n\n" +
			"Settings that are not configured are left alone. Removing a setting from the configuration, or destroying this resource, " +
			"keeps its current value in Exchange Online.\n\n" +
			"## Use with `azuread_group`\n\n" +
			"- Add `mail_nickname` to `ignore_changes` of the `azuread_group` and change `alias` here. `mail_nickname` forces a new group, " +
			"so a later synchronization of the alias could otherwise plan to replace the group.\n" +
			"- The following settings exist in both resources. Choose one resource for each setting. In the other one, leave the setting out " +
			"or add it to `ignore_changes`; otherwise both resources overwrite each other. " +
			"`azuread_group` can only change them when it authenticates as a user, this resource also supports service principals.\n\n" +
			"| `azuread_group` | This resource |\n|---|---|\n" +
			"| `auto_subscribe_new_members` | `auto_subscribe_new_members` |\n" +
			"| `external_senders_allowed` | `require_sender_authentication_enabled` (opposite value) |\n" +
			"| `hide_from_address_lists` | `hidden_from_address_lists_enabled` |\n" +
			"| `hide_from_outlook_clients` | `hidden_from_exchange_clients_enabled` |\n\n" +
			"- A change of these settings in Exchange Online takes a few minutes to appear in Microsoft Graph. If `azuread_group` is updated " +
			"during that time, it can write the old value even with `ignore_changes`: this fails with a 403 error for a service principal " +
			"and reverts the setting for a user. Apply again a few minutes later.\n" +
			"- Use only one `exchangeonline_unified_group_settings` per group.\n" +
			"- Entra resets the alias of a new group shortly after its creation. If `alias` is set within the first minute, " +
			"this resource watches the alias for up to one minute and sets it again if necessary.",
		Attributes: attributes,
	}
}

// IdentitySchema allows to import the resource with the identity attribute of an import block.
func (r *unifiedGroupSettingsResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"group_id": identityschema.StringAttribute{
				Description:       "The Entra object ID of the Microsoft 365 group.",
				RequiredForImport: true,
			},
		},
	}
}

func (r *unifiedGroupSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if data := providerDataFrom(req.ProviderData, &resp.Diagnostics); data != nil {
		r.updater = unifiedGroupUpdater{groups: data.client.UnifiedGroup, timing: data.timing}
	}
}

// ModifyPlan plans the values that Exchange changes as a side effect.
func (r *unifiedGroupSettingsResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var config, plan, state unifiedGroupSettingsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.UnifiedGroupSettings = planSideEffects(config.UnifiedGroupSettings, plan.UnifiedGroupSettings, state.UnifiedGroupSettings)
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

func (r *unifiedGroupSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan unifiedGroupSettingsModel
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
	group, err := r.updater.waitForGroup(ctx, groupID, timeout)
	if err != nil {
		resp.Diagnostics.AddError("Unable to find the Microsoft 365 group in Exchange Online",
			err.Error()+"\n\nCheck that group_id is the object ID of a Microsoft 365 group. Security groups are not supported.")
		return
	}

	if parameters, changed := updateParameters(groupID, plan.UnifiedGroupSettings, UnifiedGroupSettings{}); changed {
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
	resp.Diagnostics.Append(resp.Identity.Set(ctx, unifiedGroupIdentityModel{GroupID: plan.GroupID})...)
}

func (r *unifiedGroupSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state unifiedGroupSettingsModel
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
	resp.Diagnostics.Append(resp.Identity.Set(ctx, unifiedGroupIdentityModel{GroupID: state.GroupID})...)
}

func (r *unifiedGroupSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var config, plan, state unifiedGroupSettingsModel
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
	if parameters, changed := updateParameters(groupID, plan.UnifiedGroupSettings, state.UnifiedGroupSettings); changed {
		if changesAddressListVisibility(parameters) {
			parameters.HiddenFromAddressListsEnabled = config.HiddenFromAddressListsEnabled.ValueBoolPointer()
		}
		if changesAddressListVisibility(parameters) {
			// The setting is not configured. Keep the current value, which can be newer than the state.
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
	resp.Diagnostics.Append(resp.Identity.Set(ctx, unifiedGroupIdentityModel{GroupID: plan.GroupID})...)
}

// Delete only removes the settings from the state.
func (r *unifiedGroupSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var groupID types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("group_id"), &groupID)...)
	tflog.Info(ctx, "the Microsoft 365 group keeps its current settings", map[string]any{"group_id": groupID.ValueString()})
}

func (r *unifiedGroupSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	groupID := req.ID
	if groupID == "" {
		var identity unifiedGroupIdentityModel
		resp.Diagnostics.Append(req.Identity.Get(ctx, &identity)...)
		groupID = identity.GroupID.ValueString()
	}
	if !uuidPattern.MatchString(groupID) {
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
