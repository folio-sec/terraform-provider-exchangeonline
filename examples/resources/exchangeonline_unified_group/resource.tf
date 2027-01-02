resource "exchangeonline_unified_group" "example" {
  display_name  = "Example"
  mail_nickname = "example"
  description   = "Example group"
  visibility    = "Private"

  owners = ["00000000-0000-0000-0000-000000000000"]
  members = [
    "00000000-0000-0000-0000-000000000000",
    "11111111-1111-1111-1111-111111111111",
  ]
}

resource "exchangeonline_unified_group_settings" "example" {
  group_id = exchangeonline_unified_group.example.group_id

  hidden_from_address_lists_enabled     = true
  require_sender_authentication_enabled = false
}
