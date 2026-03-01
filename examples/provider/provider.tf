terraform {
  required_providers {
    exchangeonline = {
      source  = "folio-sec/exchangeonline"
      version = "~> 0.0.0"
    }
  }
}

# Authentication using Client Secret
provider "exchangeonline" {
  initial_domain = "contoso.onmicrosoft.com"
  tenant_id      = var.entra_tenant_id
  client_id      = var.entra_client_id
  client_secret  = var.entra_client_secret
}

variable "entra_tenant_id" {}

variable "entra_client_id" {}

variable "entra_client_secret" {
  sensitive = true
}
