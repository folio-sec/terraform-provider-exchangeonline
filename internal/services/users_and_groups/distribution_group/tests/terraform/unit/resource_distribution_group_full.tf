provider "exchangeonline" {}

resource "exchangeonline_distribution_group" "full" {
  name                                 = "test-dg-001"
  display_name                         = "test-dg-001"
  alias                                = "test-dg-001"
  type                                 = "Security"
  primary_smtp_address                 = "test-dg-001@contoso.onmicrosoft.com"
  member_join_restriction              = "Closed"
  member_depart_restriction            = "Closed"
  moderation_enabled                   = false
  bypass_nested_moderation_enabled     = false
  bcc_blocked                          = false
  require_sender_authentication_enabled = true
  send_moderation_notifications        = "Always"
  hidden_from_address_lists_enabled    = false
  managed_by                           = ["a1b2c3d4-e5f6-7890-abcd-ef1234567890"]
}
