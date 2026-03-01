package provider

import (
	"context"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/services/users_and_groups/distribution_group"
	"github.com/folio-sec/terraform-provider-exchangeonline/internal/services/users_and_groups/distribution_group_members"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Resources returns a slice of functions that each return a resource.Resource.
func (p *ExchangeOnlineProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		// Users and Groups
		distribution_group.NewResource,
		distribution_group_members.NewResource,
	}
}
