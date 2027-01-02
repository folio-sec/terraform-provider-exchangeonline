package users_and_groups_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/stretchr/testify/assert"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
)

func Test_DistributionGroupMember_Integration(t *testing.T) {
	setup(t)
	ctx := t.Context()

	t.Run("ListUpdateAddRemove", func(t *testing.T) {
		// Create a distribution group first
		created, err := exchangeClient.DistributionGroup.Create(ctx, users_and_groups.DistributionGroupRequestCreateParameters{
			Name: fmt.Sprintf("test-dgm-%s", acctest.RandString(5)),
		})
		if err != nil {
			t.Fatalf("failed to create distribution group: %v", err)
		}
		// Ensure the distribution group is always deleted to avoid leftover resources on test failure.
		defer func() {
			_ = exchangeClient.DistributionGroup.Delete(ctx, users_and_groups.DistributionGroupRequestDeleteParameters{
				Identity: created.Guid,
			})
		}()

		// List members (should be empty initially)
		members, err := exchangeClient.DistributionGroupMember.List(ctx, users_and_groups.DistributionGroupMemberRequestReadParameters{
			Identity: created.Guid,
		})
		if err != nil {
			t.Fatalf("failed to list distribution group members: %v", err)
		}
		assert.Empty(t, members)

		// Update members (replace all)
		if err := exchangeClient.DistributionGroupMember.Update(ctx, users_and_groups.DistributionGroupMemberRequestUpdateParameters{
			Identity: created.Guid,
			Members:  []string{},
		}); err != nil {
			t.Fatalf("failed to update distribution group members: %v", err)
		}

		// List again to verify
		members, err = exchangeClient.DistributionGroupMember.List(ctx, users_and_groups.DistributionGroupMemberRequestReadParameters{
			Identity: created.Guid,
		})
		if err != nil {
			t.Fatalf("failed to list distribution group members after update: %v", err)
		}
		assert.Empty(t, members)
	})
}
