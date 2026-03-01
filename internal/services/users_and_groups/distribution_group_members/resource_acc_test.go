package distribution_group_members_test

import (
	"fmt"
	"testing"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/acceptance"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDistributionGroupMembers_basic(t *testing.T) {
	td := acceptance.NewTestData(t, "exchangeonline_distribution_group_members", "test")
	dgName := fmt.Sprintf("acctest-dgm-%s", td.RandomStringOfLength(5))

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acceptance.TestAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDistributionGroupMembersConfig_basic(dgName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(td.ResourceName, "id"),
					resource.TestCheckResourceAttrSet(td.ResourceName, "distribution_group_id"),
				),
			},
			{
				ResourceName:      td.ResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccDistributionGroupMembersConfig_basic(dgName string) string {
	return acceptance.ProviderConfig + fmt.Sprintf(`
resource "exchangeonline_distribution_group" "test" {
  name = %[1]q
}

resource "exchangeonline_distribution_group_members" "test" {
  distribution_group_id = exchangeonline_distribution_group.test.id
  members               = []
}
`, dgName)
}
