resource "exchangeonline_distribution_group" "example" {
  name         = "example-distribution-group"
  display_name = "Example Distribution Group"
  type         = "Distribution"

  member_join_restriction   = "Closed"
  member_depart_restriction = "Open"

  require_sender_authentication_enabled = true
  hidden_from_address_lists_enabled     = false
}
