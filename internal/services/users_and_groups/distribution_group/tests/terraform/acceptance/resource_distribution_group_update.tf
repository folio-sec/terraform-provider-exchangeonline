provider "exchangeonline" {}

resource "exchangeonline_distribution_group" "test" {
  name         = "acctest-dg-${var.suffix}"
  display_name = var.display_name
}

variable "suffix" {
  type = string
}

variable "display_name" {
  type = string
}
