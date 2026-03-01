package distribution_group_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/jarcoal/httpmock"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/mocks"
	"github.com/folio-sec/terraform-provider-exchangeonline/internal/services/users_and_groups/distribution_group"
	dgMocks "github.com/folio-sec/terraform-provider-exchangeonline/internal/services/users_and_groups/distribution_group/tests/mocks"
	tfresource "github.com/hashicorp/terraform-plugin-framework/resource"
)

func setupMockEnvironment() *dgMocks.DistributionGroupMock {
	httpmock.Activate()
	mock := &dgMocks.DistributionGroupMock{}
	mock.RegisterMocks()
	return mock
}

func setupErrorMockEnvironment() *dgMocks.DistributionGroupMock {
	httpmock.Activate()
	mock := &dgMocks.DistributionGroupMock{}
	mock.RegisterErrorMocks()
	return mock
}

func TestResource_Schema(t *testing.T) {
	t.Parallel()

	r := distribution_group.NewResource()
	resp := &tfresource.SchemaResponse{}
	r.Schema(t.Context(), tfresource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema returned errors: %s", resp.Diagnostics)
	}

	schema := resp.Schema

	requiredAttrs := []string{"name"}
	for _, attr := range requiredAttrs {
		a, ok := schema.Attributes[attr]
		if !ok {
			t.Errorf("expected attribute %q to exist in schema", attr)
			continue
		}
		if !a.IsRequired() {
			t.Errorf("expected attribute %q to be required", attr)
		}
	}

	computedAttrs := []string{
		"id", "external_directory_object_id", "group_type", "recipient_type", "recipient_type_details",
		"sam_account_name", "is_dir_synced", "email_addresses", "windows_email_address",
		"distinguished_name", "legacy_exchange_dn", "organizational_unit",
		"email_address_policy_enabled", "max_send_size", "max_receive_size", "address_list_membership",
	}
	for _, attr := range computedAttrs {
		a, ok := schema.Attributes[attr]
		if !ok {
			t.Errorf("expected attribute %q to exist in schema", attr)
			continue
		}
		if !a.IsComputed() {
			t.Errorf("expected attribute %q to be computed", attr)
		}
	}

	optionalAttrs := []string{
		"alias", "display_name", "type", "primary_smtp_address",
		"managed_by", "member_depart_restriction", "member_join_restriction",
		"moderation_enabled", "moderated_by", "bypass_nested_moderation_enabled",
		"bcc_blocked", "require_sender_authentication_enabled",
		"send_moderation_notifications", "notes",
		"hidden_group_membership_enabled", "hidden_from_address_lists_enabled",
	}
	for _, attr := range optionalAttrs {
		a, ok := schema.Attributes[attr]
		if !ok {
			t.Errorf("expected attribute %q to exist in schema", attr)
			continue
		}
		if !a.IsOptional() {
			t.Errorf("expected attribute %q to be optional", attr)
		}
	}
}

func TestResource_Metadata(t *testing.T) {
	t.Parallel()

	r := distribution_group.NewResource()
	resp := &tfresource.MetadataResponse{}
	r.Metadata(t.Context(), tfresource.MetadataRequest{ProviderTypeName: "exchangeonline"}, resp)

	if resp.TypeName != "exchangeonline_distribution_group" {
		t.Errorf("expected type name %q, got %q", "exchangeonline_distribution_group", resp.TypeName)
	}
}

func TestUnitResource_MinimalConfig(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	mock := setupMockEnvironment()
	defer httpmock.DeactivateAndReset()
	defer mock.CleanupMockState()

	config := testConfigMinimal()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: mocks.TestUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(
						"exchangeonline_distribution_group.minimal", "id"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.minimal", "name", "test-dg-001"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.minimal", "type", "Security"),
					resource.TestMatchResourceAttr(
						"exchangeonline_distribution_group.minimal", "id",
						regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					resource.TestCheckResourceAttrSet(
						"exchangeonline_distribution_group.minimal", "alias"),
					resource.TestCheckResourceAttrSet(
						"exchangeonline_distribution_group.minimal", "display_name"),
					resource.TestCheckResourceAttrSet(
						"exchangeonline_distribution_group.minimal", "primary_smtp_address"),
					resource.TestCheckResourceAttrSet(
						"exchangeonline_distribution_group.minimal", "recipient_type"),
					resource.TestCheckResourceAttrSet(
						"exchangeonline_distribution_group.minimal", "recipient_type_details"),
				),
			},
		},
	})
}

func TestUnitResource_FullConfig(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	mock := setupMockEnvironment()
	defer httpmock.DeactivateAndReset()
	defer mock.CleanupMockState()

	config := testConfigFull()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: mocks.TestUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(
						"exchangeonline_distribution_group.full", "id"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.full", "name", "test-dg-001"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.full", "display_name", "test-dg-001"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.full", "alias", "test-dg-001"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.full", "type", "Security"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.full", "member_join_restriction", "Closed"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.full", "member_depart_restriction", "Closed"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.full", "moderation_enabled", "false"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.full", "bypass_nested_moderation_enabled", "false"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.full", "bcc_blocked", "false"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.full", "require_sender_authentication_enabled", "true"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.full", "send_moderation_notifications", "Always"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.full", "hidden_from_address_lists_enabled", "false"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.full", "managed_by.#", "1"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.full", "managed_by.0", "a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				),
			},
		},
	})
}

func TestUnitResource_Update(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	mock := setupMockEnvironment()
	defer httpmock.DeactivateAndReset()
	defer mock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: mocks.TestUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testConfigMinimal(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(
						"exchangeonline_distribution_group.minimal", "id"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.minimal", "name", "test-dg-001"),
				),
			},
			{
				Config: testConfigMinimalUpdated(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(
						"exchangeonline_distribution_group.minimal", "id"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group.minimal", "display_name", "Updated Display Name"),
				),
			},
		},
	})
}

func TestUnitResource_ErrorHandling(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	mock := setupErrorMockEnvironment()
	defer httpmock.DeactivateAndReset()
	defer mock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: mocks.TestUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testConfigMinimal(),
				ExpectError: regexp.MustCompile(`(?i)error|unexpected`),
			},
		},
	})
}

func testConfigMinimal() string {
	return `
provider "exchangeonline" {}

resource "exchangeonline_distribution_group" "minimal" {
  name = "test-dg-001"
  type = "Security"
}
`
}

func testConfigFull() string {
	return `
provider "exchangeonline" {}

resource "exchangeonline_distribution_group" "full" {
  name                                  = "test-dg-001"
  display_name                          = "test-dg-001"
  alias                                 = "test-dg-001"
  type                                  = "Security"
  primary_smtp_address                  = "test-dg-001@contoso.onmicrosoft.com"
  member_join_restriction               = "Closed"
  member_depart_restriction             = "Closed"
  moderation_enabled                    = false
  bypass_nested_moderation_enabled      = false
  bcc_blocked                           = false
  require_sender_authentication_enabled = true
  send_moderation_notifications         = "Always"
  hidden_from_address_lists_enabled     = false
  managed_by                            = ["a1b2c3d4-e5f6-7890-abcd-ef1234567890"]
}
`
}

func testConfigMinimalUpdated() string {
	return `
provider "exchangeonline" {}

resource "exchangeonline_distribution_group" "minimal" {
  name         = "test-dg-001"
  type         = "Security"
  display_name = "Updated Display Name"
}
`
}
