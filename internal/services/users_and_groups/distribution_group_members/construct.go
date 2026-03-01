package distribution_group_members

import (
	"context"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func constructUpdateParams(ctx context.Context, model *distributionGroupMembersResourceModel) (users_and_groups.DistributionGroupMemberRequestUpdateParameters, diag.Diagnostics) {
	var diags diag.Diagnostics

	var members []string
	d := model.Members.ElementsAs(ctx, &members, false)
	diags.Append(d...)

	params := users_and_groups.DistributionGroupMemberRequestUpdateParameters{
		Identity: model.DistributionGroupID.ValueString(),
		Members:  members,
	}

	return params, diags
}
