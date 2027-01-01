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
