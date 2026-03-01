provider "exchangeonline" {}

resource "exchangeonline_distribution_group" "minimal" {
  name = "test-dg-001"
  type = "Security"
}
