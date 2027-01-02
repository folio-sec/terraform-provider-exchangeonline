package unified_group

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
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
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/graph"
)

const defaultGroupTimeout = 5 * time.Minute

// Entra rejects other characters, and the ones that are excluded in the schema.
var mailNicknamePattern = regexp.MustCompile(`^[!-~]+$`)

var (
	_ resource.ResourceWithConfigure   = (*groupResource)(nil)
	_ resource.ResourceWithImportState = (*groupResource)(nil)
	_ resource.ResourceWithIdentity    = (*groupResource)(nil)
	_ resource.ResourceWithModifyPlan  = (*groupResource)(nil)
)

type groupResource struct {
	updater groupUpdater
}

func NewResource() resource.Resource {
	return &groupResource{updater: groupUpdater{timing: defaultGroupTiming}}
}

func (r *groupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_unified_group"
}

func (r *groupResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	keep := []planmodifier.String{stringplanmodifier.UseStateForUnknown()}
	ids := []validator.Set{setvalidator.NoNullValues(), setvalidator.ValueStringsAre(validate.UUID())}
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Microsoft 365 group.\n\n" +
			"Use `exchangeonline_unified_group_settings` for its Exchange Online settings. " +
			"If you already use the azuread provider, `azuread_group` works as well.\n\n" +
			"Service principals also need the application permission `Group.ReadWrite.All` (Microsoft Graph).\n\n" +
			"~> Destroying this resource deletes the group with its mailbox and files. It can be restored for 30 days.",
		Attributes: map[string]schema.Attribute{
			"id":       schema.StringAttribute{MarkdownDescription: "The same value as `group_id`.", Computed: true, PlanModifiers: keep},
			"group_id": schema.StringAttribute{MarkdownDescription: "The Entra object ID of the group.", Computed: true, PlanModifiers: keep},
			"mail":     schema.StringAttribute{MarkdownDescription: "The primary email address. Use `exchangeonline_unified_group_settings` to change it.", Computed: true, PlanModifiers: keep},
			"display_name": schema.StringAttribute{
				MarkdownDescription: "The display name.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthBetween(1, 256),
					// Entra removes it, so that the value could never be confirmed.
					validate.Rejecting{Check: func(s string) bool { return strings.TrimSpace(s) != s }, Message: "must not have surrounding white space"},
				},
			},
			"mail_nickname": schema.StringAttribute{
				MarkdownDescription: "The alias, unique in the tenant. Changing it does not change the email address, unless an email address policy derives the address from the alias. " +
					"Do not set `alias` in `exchangeonline_unified_group_settings` to a different value.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 64),
					stringvalidator.RegexMatches(mailNicknamePattern, "must contain only ASCII characters and no spaces"),
					validate.Rejecting{Check: func(s string) bool { return strings.ContainsAny(s, `@()\[]";:<>,`) }, Message: `must not contain any of @ ( ) \ [ ] " ; : < > ,`},
					validate.Rejecting{Check: func(s string) bool { return strings.HasSuffix(s, ".") }, Message: "must not end with a period"},
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "The description. An empty string removes it.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{stringvalidator.UTF8LengthAtMost(1024)},
				PlanModifiers:       keep,
			},
			"visibility": schema.StringAttribute{
				MarkdownDescription: "`Public`, `Private` or `HiddenMembership`. Changing from or to `HiddenMembership` forces a new resource to be created.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{stringvalidator.OneOf("Public", "Private", hiddenMembership)},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplaceIf(func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
						resp.RequiresReplace = (req.StateValue.ValueString() == hiddenMembership) != (req.PlanValue.ValueString() == hiddenMembership)
					}, "Entra only accepts HiddenMembership on creation.", "Entra only accepts `HiddenMembership` on creation."),
				},
			},
			"owners": schema.SetAttribute{
				MarkdownDescription: "The object IDs of all owners. Owners are not added as members. Not managed if it is not set.",
				ElementType:         types.StringType,
				Optional:            true,
				Validators:          append([]validator.Set{setvalidator.SizeAtLeast(1)}, ids...),
			},
			"members": schema.SetAttribute{
				MarkdownDescription: "The object IDs of all members. Not managed if it is not set.",
				ElementType:         types.StringType,
				Optional:            true,
				Validators:          ids,
			},
			"timeouts": timeouts.Attributes(ctx, timeouts.Opts{Create: true, Read: true, Update: true, Delete: true}),
		},
	}
}

func (r *groupResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"group_id": identityschema.StringAttribute{Description: "The Entra object ID of the group.", RequiredForImport: true},
		},
	}
}

func (r *groupResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if data := providerdata.From(req.ProviderData, &resp.Diagnostics); data != nil {
		r.updater.groups = data.Groups
	}
}

func (r *groupResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var plan, state types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("mail_nickname"), &plan)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("mail_nickname"), &state)...)
	if !plan.Equal(state) {
		// An email address policy can derive the address from the alias.
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("mail"), types.StringUnknown())...)
	}
}

func (r *groupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan groupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	want := plan.references(ctx, &resp.Diagnostics)
	timeout, diags := plan.Timeouts.Create(ctx, defaultGroupTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	initial := initialReferences(want)
	group, err := r.updater.groups.Create(ctx, graph.GroupCreateParameters{
		DisplayName:  plan.DisplayName.ValueString(),
		MailNickname: plan.MailNickname.ValueString(),
		Description:  plan.Description.ValueString(),
		Visibility:   plan.Visibility.ValueString(),
		Owners:       initial.owners,
		Members:      initial.members,
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to create the Microsoft 365 group", err.Error())
		return
	}

	// Saved before anything else can fail. Otherwise Terraform would not know the
	// group, and could not create it again because of the mail nickname.
	parameters := groupParameters(plan, groupResourceModel{})
	plan.fill(group)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(resp.Identity.Set(ctx, settingsIdentityModel{GroupID: plan.GroupID})...)

	result, err := r.updater.settle(ctx, group.ID, parameters, want, true)
	if err != nil {
		resp.Diagnostics.AddError("Unable to complete the Microsoft 365 group",
			"The group "+group.ID+" was created, but is not complete. Terraform replaces it in the next apply.\n\n"+err.Error())
		return
	}
	plan.fill(result.group)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *groupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state groupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	managed := state.references(ctx, &resp.Diagnostics)
	timeout, diags := state.Timeouts.Read(ctx, defaultReadTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	result, found, err := r.updater.find(ctx, state.GroupID.ValueString(), managed)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read the Microsoft 365 group", err.Error())
		return
	}
	if !found {
		tflog.Warn(ctx, "the Microsoft 365 group no longer exists, removing it from the state", map[string]any{"group_id": state.GroupID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}
	state.refresh(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(resp.Identity.Set(ctx, settingsIdentityModel{GroupID: state.GroupID})...)
}

func (r *groupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state groupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	var want references
	if !plan.Owners.Equal(state.Owners) {
		want.owners = plan.references(ctx, &resp.Diagnostics).owners
	}
	if !plan.Members.Equal(state.Members) {
		want.members = plan.references(ctx, &resp.Diagnostics).members
	}
	timeout, diags := plan.Timeouts.Update(ctx, defaultGroupTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	parameters := groupParameters(plan, state)
	if parameters != (graph.GroupUpdateParameters{}) || want.owners != nil || want.members != nil {
		result, err := r.updater.update(ctx, state.GroupID.ValueString(), parameters, want)
		if err != nil {
			resp.Diagnostics.AddError("Unable to update the Microsoft 365 group", err.Error())
			return
		}
		if plan.Mail.IsUnknown() {
			plan.fill(result.group)
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(resp.Identity.Set(ctx, settingsIdentityModel{GroupID: plan.GroupID})...)
}

func (r *groupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state groupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	timeout, diags := state.Timeouts.Delete(ctx, defaultGroupTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := r.updater.delete(ctx, state.GroupID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Unable to delete the Microsoft 365 group", err.Error())
	}
}

func (r *groupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importGroupID(ctx, req, resp)
}
