terraform {
  required_providers {
    exchangeonline = {
      source = "folio-sec/exchangeonline"
    }
  }
}

provider "exchangeonline" {
  tenant_id = "00000000-0000-0000-0000-000000000000"
}

# Change the Exchange Online settings of an existing Microsoft 365 group
resource "exchangeonline_unified_group_settings" "example" {
  group_id = "00000000-0000-0000-0000-000000000000"

  alias                             = "example"
  hidden_from_address_lists_enabled = true
}
