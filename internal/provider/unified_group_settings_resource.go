package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
)

const (
	defaultCreateTimeout = 10 * time.Minute
	defaultReadTimeout   = 2 * time.Minute
	defaultUpdateTimeout = 3 * time.Minute

	readNotFoundAttempts = 3
)

// These are variables so that unit tests do not have to wait.
var (
	pollInterval = 2 * time.Second
	// aliasSettlePeriod is how long the alias of a new group is watched. Entra
	// resets it once, about 16 seconds after the group was created.
	aliasSettlePeriod = time.Minute
)

var (
	_ resource.ResourceWithConfigure   = (*unifiedGroupSettingsResource)(nil)
	_ resource.ResourceWithImportState = (*unifiedGroupSettingsResource)(nil)
	_ resource.ResourceWithModifyPlan  = (*unifiedGroupSettingsResource)(nil)
)

// unifiedGroupClient is implemented by users_and_groups.UnifiedGroupManager.
type unifiedGroupClient interface {
	Get(ctx context.Context, identity string) (*users_and_groups.UnifiedGroupResponse, error)
	Update(ctx context.Context, parameters users_and_groups.UnifiedGroupRequestUpdateParameters) ([]string, error)
}

type unifiedGroupSettingsResource struct {
	groups unifiedGroupClient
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

func (r *unifiedGroupSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if client := clientFromProviderData(req.ProviderData, &resp.Diagnostics); client != nil {
		r.groups = client.UnifiedGroup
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

	if config.HiddenFromAddressListsEnabled.IsNull() && !plan.HiddenFromExchangeClientsEnabled.Equal(state.HiddenFromExchangeClientsEnabled) {
		plan.HiddenFromAddressListsEnabled = plan.HiddenFromExchangeClientsEnabled
	}

	// An email address policy can derive the address from the alias.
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

	// A group that was just created in Entra takes a while to appear in Exchange.
	groupID := plan.GroupID.ValueString()
	var group *users_and_groups.UnifiedGroupResponse
	err := poll(ctx, func() (bool, error) {
		var err error
		group, err = r.get(ctx, groupID)
		return err == nil, ignoreIf(err, command.IsNotFound)
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to find the Microsoft 365 group in Exchange Online", err.Error())
		return
	}

	parameters, changed := updateParameters(groupID, plan.UnifiedGroupSettings, UnifiedGroupSettings{})
	if changed {
		group, err = r.apply(ctx, parameters, true, &resp.Diagnostics)
		if err == nil && parameters.Alias != nil {
			group, err = r.settleAlias(ctx, group, parameters, &resp.Diagnostics)
		}
		if err != nil {
			resp.Diagnostics.AddError("Unable to apply the Microsoft 365 group settings", err.Error())
			return
		}
	}

	plan.ID = plan.GroupID
	plan.refresh(group)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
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

	// Confirm that the group is really gone before it is dropped from the state.
	var group *users_and_groups.UnifiedGroupResponse
	attempts := 0
	err := poll(ctx, func() (bool, error) {
		attempts++
		var err error
		group, err = r.get(ctx, state.GroupID.ValueString())
		if command.IsNotFound(err) && attempts < readNotFoundAttempts {
			return false, nil
		}
		return err == nil, err
	})
	if command.IsNotFound(err) {
		tflog.Warn(ctx, "the Microsoft 365 group no longer exists, removing its settings from the state", map[string]any{"group_id": state.GroupID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read the Microsoft 365 group settings", err.Error())
		return
	}

	state.ID = state.GroupID
	state.refresh(group)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *unifiedGroupSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state unifiedGroupSettingsModel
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

	var group *users_and_groups.UnifiedGroupResponse
	var err error
	parameters, changed := updateParameters(plan.GroupID.ValueString(), plan.UnifiedGroupSettings, state.UnifiedGroupSettings)
	if changed {
		group, err = r.apply(ctx, parameters, false, &resp.Diagnostics)
		if err == nil && parameters.Alias != nil {
			group, err = r.settleAlias(ctx, group, parameters, &resp.Diagnostics)
		}
	} else {
		group, err = r.get(ctx, plan.GroupID.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to update the Microsoft 365 group settings", err.Error())
		return
	}

	plan.ID = plan.GroupID
	plan.refresh(group)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete only removes the settings from the state.
func (r *unifiedGroupSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var groupID types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("group_id"), &groupID)...)
	tflog.Info(ctx, "the Microsoft 365 group keeps its current settings", map[string]any{"group_id": groupID.ValueString()})
}

func (r *unifiedGroupSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !uuidPattern.MatchString(req.ID) {
		resp.Diagnostics.AddError("Invalid import ID", "The import ID must be the Entra object ID of the group, in lowercase.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("group_id"), req, resp)
}

// get reads the group and makes sure that the identity was resolved as an object ID.
func (r *unifiedGroupSettingsResource) get(ctx context.Context, groupID string) (*users_and_groups.UnifiedGroupResponse, error) {
	group, err := r.groups.Get(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(group.ExternalDirectoryObjectId, groupID) {
		return nil, fmt.Errorf("requested the group %s, but Exchange Online returned %s", groupID, group.ExternalDirectoryObjectId)
	}
	return group, nil
}

// apply changes the group and waits until the new values can be read.
func (r *unifiedGroupSettingsResource) apply(ctx context.Context, parameters users_and_groups.UnifiedGroupRequestUpdateParameters, isNew bool, diags *diag.Diagnostics) (*users_and_groups.UnifiedGroupResponse, error) {
	err := poll(ctx, func() (bool, error) {
		warnings, err := r.groups.Update(ctx, parameters)
		if err != nil {
			return false, ignoreIf(err, func(err error) bool {
				return isNotReady(err) || (isNew && command.IsNotFound(err))
			})
		}
		for _, warning := range warnings {
			if strings.Contains(warning, "no settings of") {
				continue
			}
			diags.AddWarning("Exchange Online returned a warning", warning)
		}
		return true, nil
	})
	if err != nil {
		return nil, err
	}

	var group *users_and_groups.UnifiedGroupResponse
	err = poll(ctx, func() (bool, error) {
		var err error
		group, err = r.get(ctx, parameters.Identity)
		if err != nil {
			return false, ignoreIf(err, func(err error) bool { return isNew && command.IsNotFound(err) })
		}
		return isApplied(parameters, group), nil
	})
	if err != nil {
		return nil, fmt.Errorf("the settings were sent, but could not be confirmed: %w", err)
	}
	return group, nil
}

// settleAlias keeps the alias of a recently created group until Entra no longer resets it.
func (r *unifiedGroupSettingsResource) settleAlias(ctx context.Context, group *users_and_groups.UnifiedGroupResponse, parameters users_and_groups.UnifiedGroupRequestUpdateParameters, diags *diag.Diagnostics) (*users_and_groups.UnifiedGroupResponse, error) {
	if group.WhenCreatedUTC == nil {
		return group, nil
	}
	remaining := min(aliasSettlePeriod-time.Since(group.WhenCreatedUTC.Time), aliasSettlePeriod)
	deadline := time.Now().Add(remaining)

	for time.Now().Before(deadline) {
		if err := wait(ctx, pollInterval); err != nil {
			return nil, err
		}
		var err error
		if group, err = r.get(ctx, parameters.Identity); err != nil {
			return nil, err
		}
		if group.Alias != *parameters.Alias {
			tflog.Info(ctx, "the alias was reset after the group was created, setting it again")
			if group, err = r.apply(ctx, parameters, true, diags); err != nil {
				return nil, err
			}
		}
	}
	return group, nil
}

// isNotReady reports whether the update failed because the group is still being provisioned or updated.
func isNotReady(err error) bool {
	var apiErr *command.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusInternalServerError {
		return false
	}
	for _, message := range []string{
		"We failed to update the unified group",
		"isn't ready for management",
		"group update is in progress",
	} {
		if strings.Contains(apiErr.Message, message) {
			return true
		}
	}
	return false
}

// errRetry marks an error that poll should report only when it gives up.
type errRetry struct{ error }

func (e errRetry) Unwrap() error { return e.error }

func ignoreIf(err error, condition func(error) bool) error {
	if err != nil && condition(err) {
		return errRetry{err}
	}
	return err
}

// poll calls f until it is done, fails, or ctx ends.
func poll(ctx context.Context, f func() (bool, error)) error {
	for {
		done, err := f()
		var retry errRetry
		if err != nil && !errors.As(err, &retry) {
			return err
		}
		if done {
			return nil
		}
		if waitErr := wait(ctx, pollInterval); waitErr != nil {
			if err != nil {
				return fmt.Errorf("%w, last error: %w", waitErr, retry.error)
			}
			return waitErr
		}
	}
}

func wait(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return fmt.Errorf("timed out: %w", ctx.Err())
	case <-timer.C:
		return nil
	}
}
