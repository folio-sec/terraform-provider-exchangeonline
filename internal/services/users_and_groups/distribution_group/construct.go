package distribution_group

import (
	"context"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/utils"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func constructCreateParams(ctx context.Context, model *distributionGroupResourceModel) (users_and_groups.DistributionGroupRequestCreateParameters, diag.Diagnostics) {
	var diags diag.Diagnostics

	params := users_and_groups.DistributionGroupRequestCreateParameters{
		Name: model.Name.ValueString(),
	}

	if !model.Alias.IsNull() && !model.Alias.IsUnknown() {
		params.Alias = utils.ToPtr(model.Alias.ValueString())
	}
	if !model.DisplayName.IsNull() && !model.DisplayName.IsUnknown() {
		params.DisplayName = utils.ToPtr(model.DisplayName.ValueString())
	}
	if !model.Type.IsNull() && !model.Type.IsUnknown() {
		params.Type = utils.ToPtr(model.Type.ValueString())
	}
	if !model.PrimarySmtpAddress.IsNull() && !model.PrimarySmtpAddress.IsUnknown() {
		params.PrimarySmtpAddress = utils.ToPtr(model.PrimarySmtpAddress.ValueString())
	}
	if !model.MemberDepartRestriction.IsNull() && !model.MemberDepartRestriction.IsUnknown() {
		params.MemberDepartRestriction = utils.ToPtr(model.MemberDepartRestriction.ValueString())
	}
	if !model.MemberJoinRestriction.IsNull() && !model.MemberJoinRestriction.IsUnknown() {
		params.MemberJoinRestriction = utils.ToPtr(model.MemberJoinRestriction.ValueString())
	}
	if !model.ModerationEnabled.IsNull() && !model.ModerationEnabled.IsUnknown() {
		params.ModerationEnabled = utils.ToPtr(model.ModerationEnabled.ValueBool())
	}
	if !model.BypassNestedModerationEnabled.IsNull() && !model.BypassNestedModerationEnabled.IsUnknown() {
		params.BypassNestedModerationEnabled = utils.ToPtr(model.BypassNestedModerationEnabled.ValueBool())
	}
	if !model.BccBlocked.IsNull() && !model.BccBlocked.IsUnknown() {
		params.BccBlocked = utils.ToPtr(model.BccBlocked.ValueBool())
	}
	if !model.RequireSenderAuthenticationEnabled.IsNull() && !model.RequireSenderAuthenticationEnabled.IsUnknown() {
		params.RequireSenderAuthenticationEnabled = utils.ToPtr(model.RequireSenderAuthenticationEnabled.ValueBool())
	}
	if !model.SendModerationNotifications.IsNull() && !model.SendModerationNotifications.IsUnknown() {
		params.SendModerationNotifications = utils.ToPtr(model.SendModerationNotifications.ValueString())
	}
	if !model.Notes.IsNull() && !model.Notes.IsUnknown() {
		params.Notes = utils.ToPtr(model.Notes.ValueString())
	}
	if !model.HiddenGroupMembershipEnabled.IsNull() && !model.HiddenGroupMembershipEnabled.IsUnknown() {
		params.HiddenGroupMembershipEnabled = utils.ToPtr(model.HiddenGroupMembershipEnabled.ValueBool())
	}

	if !model.ManagedBy.IsNull() && !model.ManagedBy.IsUnknown() {
		var managedBy []string
		d := model.ManagedBy.ElementsAs(ctx, &managedBy, false)
		diags.Append(d...)
		params.ManagedBy = managedBy
	}
	if !model.ModeratedBy.IsNull() && !model.ModeratedBy.IsUnknown() {
		var moderatedBy []string
		d := model.ModeratedBy.ElementsAs(ctx, &moderatedBy, false)
		diags.Append(d...)
		params.ModeratedBy = moderatedBy
	}

	return params, diags
}

func constructUpdateParams(ctx context.Context, model *distributionGroupResourceModel) (users_and_groups.DistributionGroupRequestUpdateParameters, diag.Diagnostics) {
	var diags diag.Diagnostics

	params := users_and_groups.DistributionGroupRequestUpdateParameters{
		Identity: model.ID.ValueString(),
	}

	if !model.Name.IsNull() && !model.Name.IsUnknown() {
		params.Name = utils.ToPtr(model.Name.ValueString())
	}
	if !model.Alias.IsNull() && !model.Alias.IsUnknown() {
		params.Alias = utils.ToPtr(model.Alias.ValueString())
	}
	if !model.DisplayName.IsNull() && !model.DisplayName.IsUnknown() {
		params.DisplayName = utils.ToPtr(model.DisplayName.ValueString())
	}
	if !model.PrimarySmtpAddress.IsNull() && !model.PrimarySmtpAddress.IsUnknown() {
		params.PrimarySmtpAddress = utils.ToPtr(model.PrimarySmtpAddress.ValueString())
	}
	if !model.MemberDepartRestriction.IsNull() && !model.MemberDepartRestriction.IsUnknown() {
		params.MemberDepartRestriction = utils.ToPtr(model.MemberDepartRestriction.ValueString())
	}
	if !model.MemberJoinRestriction.IsNull() && !model.MemberJoinRestriction.IsUnknown() {
		params.MemberJoinRestriction = utils.ToPtr(model.MemberJoinRestriction.ValueString())
	}
	if !model.ModerationEnabled.IsNull() && !model.ModerationEnabled.IsUnknown() {
		params.ModerationEnabled = utils.ToPtr(model.ModerationEnabled.ValueBool())
	}
	if !model.BypassNestedModerationEnabled.IsNull() && !model.BypassNestedModerationEnabled.IsUnknown() {
		params.BypassNestedModerationEnabled = utils.ToPtr(model.BypassNestedModerationEnabled.ValueBool())
	}
	if !model.BccBlocked.IsNull() && !model.BccBlocked.IsUnknown() {
		params.BccBlocked = utils.ToPtr(model.BccBlocked.ValueBool())
	}
	if !model.RequireSenderAuthenticationEnabled.IsNull() && !model.RequireSenderAuthenticationEnabled.IsUnknown() {
		params.RequireSenderAuthenticationEnabled = utils.ToPtr(model.RequireSenderAuthenticationEnabled.ValueBool())
	}
	if !model.SendModerationNotifications.IsNull() && !model.SendModerationNotifications.IsUnknown() {
		params.SendModerationNotifications = utils.ToPtr(model.SendModerationNotifications.ValueString())
	}
	if !model.Notes.IsNull() && !model.Notes.IsUnknown() {
		params.Notes = utils.ToPtr(model.Notes.ValueString())
	}
	if !model.HiddenFromAddressListsEnabled.IsNull() && !model.HiddenFromAddressListsEnabled.IsUnknown() {
		params.HiddenFromAddressListsEnabled = utils.ToPtr(model.HiddenFromAddressListsEnabled.ValueBool())
	}

	if !model.ManagedBy.IsNull() && !model.ManagedBy.IsUnknown() {
		var managedBy []string
		d := model.ManagedBy.ElementsAs(ctx, &managedBy, false)
		diags.Append(d...)
		params.ManagedBy = managedBy
	}
	if !model.ModeratedBy.IsNull() && !model.ModeratedBy.IsUnknown() {
		var moderatedBy []string
		d := model.ModeratedBy.ElementsAs(ctx, &moderatedBy, false)
		diags.Append(d...)
		params.ModeratedBy = moderatedBy
	}

	return params, diags
}
