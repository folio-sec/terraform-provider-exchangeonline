package distribution_group_members

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type distributionGroupMembersResourceModel struct {
	ID                  types.String `tfsdk:"id"`
	DistributionGroupID types.String `tfsdk:"distribution_group_id"`
	Members             types.Set    `tfsdk:"members"`
}
