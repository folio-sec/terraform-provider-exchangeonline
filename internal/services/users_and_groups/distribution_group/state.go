package distribution_group

import (
	"context"
	"strings"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func stateFromResponse(ctx context.Context, resp *users_and_groups.DistributionGroupResponse) (*distributionGroupResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	managedBy, d := types.ListValueFrom(ctx, types.StringType, resp.ManagedBy)
	diags.Append(d...)

	moderatedBy, d := types.ListValueFrom(ctx, types.StringType, resp.ModeratedBy)
	diags.Append(d...)

	emailAddresses, d := types.ListValueFrom(ctx, types.StringType, resp.EmailAddresses)
	diags.Append(d...)

	addressListMembership, d := types.ListValueFrom(ctx, types.StringType, resp.AddressListMembership)
	diags.Append(d...)

	notes := types.StringNull()
	if len(resp.Description) > 0 {
		notes = types.StringValue(strings.Join(resp.Description, "\n"))
	}

	groupType := resp.RecipientTypeDetails
	dgType := "Distribution"
	if strings.Contains(groupType, "Security") {
		dgType = "Security"
	}

	return &distributionGroupResourceModel{
		ID:                                 types.StringValue(resp.Guid),
		Name:                               types.StringValue(resp.Name),
		Alias:                              types.StringValue(resp.Alias),
		DisplayName:                        types.StringValue(resp.DisplayName),
		Type:                               types.StringValue(dgType),
		PrimarySmtpAddress:                 types.StringValue(resp.PrimarySmtpAddress),
		ManagedBy:                          managedBy,
		MemberDepartRestriction:            types.StringValue(resp.MemberDepartRestriction),
		MemberJoinRestriction:              types.StringValue(resp.MemberJoinRestriction),
		ModerationEnabled:                  types.BoolValue(resp.ModerationEnabled),
		ModeratedBy:                        moderatedBy,
		BypassNestedModerationEnabled:      types.BoolValue(resp.BypassNestedModerationEnabled),
		BccBlocked:                         types.BoolValue(resp.BccBlocked),
		RequireSenderAuthenticationEnabled: types.BoolValue(resp.RequireSenderAuthenticationEnabled),
		SendModerationNotifications:        types.StringValue(resp.SendModerationNotifications),
		Notes:                              notes,
		HiddenGroupMembershipEnabled:       types.BoolValue(resp.HiddenGroupMembershipEnabled),
		HiddenFromAddressListsEnabled:      types.BoolValue(resp.HiddenFromAddressListsEnabled),
		ExternalDirectoryObjectId:          types.StringValue(resp.ExternalDirectoryObjectId),
		GroupType:                          types.StringValue(resp.GroupType),
		RecipientType:                      types.StringValue(resp.RecipientType),
		RecipientTypeDetails:               types.StringValue(resp.RecipientTypeDetails),
		SamAccountName:                     types.StringValue(resp.SamAccountName),
		IsDirSynced:                        types.BoolValue(resp.IsDirSynced),
		EmailAddresses:                     emailAddresses,
		WindowsEmailAddress:                types.StringValue(resp.WindowsEmailAddress),
		DistinguishedName:                  types.StringValue(resp.DistinguishedName),
		LegacyExchangeDN:                   types.StringValue(resp.LegacyExchangeDN),
		OrganizationalUnit:                 types.StringValue(resp.OrganizationalUnit),
		EmailAddressPolicyEnabled:          types.BoolValue(resp.EmailAddressPolicyEnabled),
		MaxSendSize:                        types.StringValue(resp.MaxSendSize),
		MaxReceiveSize:                     types.StringValue(resp.MaxReceiveSize),
		AddressListMembership:              addressListMembership,
	}, diags
}
