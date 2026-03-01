resource "exchangeonline_distribution_group" "example" {
  name = "example-distribution-group"
}

resource "exchangeonline_distribution_group_members" "example" {
  distribution_group_id = exchangeonline_distribution_group.example.id
  members = [
    "user1@contoso.onmicrosoft.com",
    "user2@contoso.onmicrosoft.com",
  ]
}
