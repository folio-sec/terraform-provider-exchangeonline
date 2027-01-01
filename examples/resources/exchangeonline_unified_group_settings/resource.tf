resource "azuread_group" "example" {
  display_name     = "example"
  mail_nickname    = "example" # only used when the group is created
  mail_enabled     = true
  security_enabled = false
  types            = ["Unified"]

  lifecycle {
    ignore_changes = [
      # Changing mail_nickname would recreate the group. Use alias below instead.
      mail_nickname,
      # Managed by exchangeonline_unified_group_settings.
      external_senders_allowed,
      hide_from_address_lists,
    ]
  }
}

resource "exchangeonline_unified_group_settings" "example" {
  group_id = azuread_group.example.object_id

  alias                                 = "example-new"
  primary_smtp_address                  = "example-new@example.com"
  hidden_from_address_lists_enabled     = true
  require_sender_authentication_enabled = false
}
