package users_and_groups_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/stretchr/testify/assert"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/utils"
)

func Test_DistributionGroup_Integration(t *testing.T) {
	setup(t)
	ctx := t.Context()

	t.Run("CRUD", func(t *testing.T) {
		created, err := exchangeClient.DistributionGroup.Create(ctx, users_and_groups.DistributionGroupRequestCreateParameters{
			Name: fmt.Sprintf("test-dg-%s", acctest.RandString(5)),
		})
		if err != nil {
			t.Fatalf("failed to create distribution group: %v", err)
		}

		if _, err := exchangeClient.DistributionGroup.Read(ctx, users_and_groups.DistributionGroupRequestReadParameters{
			Identity: created.Guid,
		}); err != nil {
			t.Fatalf("failed to read distribution group: %v", err)
		}

		updatingDisplayName := "Updated Display Name"

		if err := exchangeClient.DistributionGroup.Update(ctx, users_and_groups.DistributionGroupRequestUpdateParameters{
			Identity:    created.Guid,
			DisplayName: utils.ToPtr(updatingDisplayName),
		}); err != nil {
			t.Fatalf("failed to update distribution group: %v", err)
		}

		res, err := exchangeClient.DistributionGroup.Read(ctx, users_and_groups.DistributionGroupRequestReadParameters{
			Identity: created.Guid,
		})
		if err != nil {
			t.Fatalf("failed to read distribution group: %v", err)
		}
		assert.Equal(t, res.DisplayName, updatingDisplayName)

		if err := exchangeClient.DistributionGroup.Delete(ctx, users_and_groups.DistributionGroupRequestDeleteParameters{
			Identity: created.Guid,
		}); err != nil {
			t.Fatalf("failed to delete distribution group: %v", err)
		}
	})
}
