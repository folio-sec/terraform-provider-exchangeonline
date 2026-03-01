package distribution_group_test

import (
	"fmt"
	"testing"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/acceptance"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDistributionGroup_basic(t *testing.T) {
	td := acceptance.NewTestData(t, "exchangeonline_distribution_group", "test")
	name := fmt.Sprintf("acctest-dg-%s", td.RandomStringOfLength(5))

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acceptance.TestAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDistributionGroupConfig_basic(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(td.ResourceName, "name", name),
					resource.TestCheckResourceAttrSet(td.ResourceName, "id"),
					resource.TestCheckResourceAttrSet(td.ResourceName, "alias"),
					resource.TestCheckResourceAttrSet(td.ResourceName, "display_name"),
					resource.TestCheckResourceAttrSet(td.ResourceName, "primary_smtp_address"),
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

func TestAccDistributionGroup_update(t *testing.T) {
	td := acceptance.NewTestData(t, "exchangeonline_distribution_group", "test")
	name := fmt.Sprintf("acctest-dg-%s", td.RandomStringOfLength(5))
	updatedDisplayName := fmt.Sprintf("Updated DG %s", td.RandomStringOfLength(5))

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acceptance.TestAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDistributionGroupConfig_basic(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(td.ResourceName, "name", name),
					resource.TestCheckResourceAttrSet(td.ResourceName, "id"),
				),
			},
			{
				Config: testAccDistributionGroupConfig_withDisplayName(name, updatedDisplayName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(td.ResourceName, "name", name),
					resource.TestCheckResourceAttr(td.ResourceName, "display_name", updatedDisplayName),
				),
			},
		},
	})
}

func testAccDistributionGroupConfig_basic(name string) string {
	return acceptance.ProviderConfig + fmt.Sprintf(`
resource "exchangeonline_distribution_group" "test" {
  name = %[1]q
}
`, name)
}

func testAccDistributionGroupConfig_withDisplayName(name, displayName string) string {
	return acceptance.ProviderConfig + fmt.Sprintf(`
resource "exchangeonline_distribution_group" "test" {
  name         = %[1]q
  display_name = %[2]q
}
`, name, displayName)
}
