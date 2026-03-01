package distribution_group_members

import (
	"context"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func stateFromResponse(ctx context.Context, identity string, members []users_and_groups.DistributionGroupMemberResponse) (*distributionGroupMembersResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	memberAddresses := make([]string, 0, len(members))
	for _, m := range members {
		memberAddresses = append(memberAddresses, m.PrimarySmtpAddress)
	}

	membersSet, d := types.SetValueFrom(ctx, types.StringType, memberAddresses)
	diags.Append(d...)

	return &distributionGroupMembersResourceModel{
		ID:                  types.StringValue(identity),
		DistributionGroupID: types.StringValue(identity),
		Members:             membersSet,
	}, diags
}
