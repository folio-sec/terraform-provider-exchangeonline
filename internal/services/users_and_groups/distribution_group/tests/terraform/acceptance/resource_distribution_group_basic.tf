provider "exchangeonline" {}

resource "exchangeonline_distribution_group" "test" {
  name = "acctest-dg-${var.suffix}"
}

variable "suffix" {
  type = string
}
