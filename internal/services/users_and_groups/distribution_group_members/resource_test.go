package distribution_group_members_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/jarcoal/httpmock"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/mocks"
	"github.com/folio-sec/terraform-provider-exchangeonline/internal/services/users_and_groups/distribution_group_members"
	dgmMocks "github.com/folio-sec/terraform-provider-exchangeonline/internal/services/users_and_groups/distribution_group_members/tests/mocks"
	tfresource "github.com/hashicorp/terraform-plugin-framework/resource"
)

func setupMockEnvironment() *dgmMocks.DistributionGroupMembersMock {
	httpmock.Activate()
	mock := &dgmMocks.DistributionGroupMembersMock{}
	mock.RegisterMocks()
	return mock
}

func setupErrorMockEnvironment() *dgmMocks.DistributionGroupMembersMock {
	httpmock.Activate()
	mock := &dgmMocks.DistributionGroupMembersMock{}
	mock.RegisterErrorMocks()
	return mock
}

func TestResource_Schema(t *testing.T) {
	t.Parallel()

	r := distribution_group_members.NewResource()
	resp := &tfresource.SchemaResponse{}
	r.Schema(t.Context(), tfresource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema returned errors: %s", resp.Diagnostics)
	}

	schema := resp.Schema

	requiredAttrs := []string{"distribution_group_id", "members"}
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

	computedAttrs := []string{"id"}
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
}

func TestResource_Metadata(t *testing.T) {
	t.Parallel()

	r := distribution_group_members.NewResource()
	resp := &tfresource.MetadataResponse{}
	r.Metadata(t.Context(), tfresource.MetadataRequest{ProviderTypeName: "exchangeonline"}, resp)

	if resp.TypeName != "exchangeonline_distribution_group_members" {
		t.Errorf("expected type name %q, got %q", "exchangeonline_distribution_group_members", resp.TypeName)
	}
}

func TestUnitResource_MinimalConfig(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	mock := setupMockEnvironment()
	defer httpmock.DeactivateAndReset()
	defer mock.CleanupMockState()

	config := testConfigBasic()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: mocks.TestUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group_members.test", "id", "c3d4e5f6-a7b8-9012-cdef-123456789012"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group_members.test", "distribution_group_id", "c3d4e5f6-a7b8-9012-cdef-123456789012"),
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group_members.test", "members.#", "2"),
					resource.TestCheckTypeSetElemAttr(
						"exchangeonline_distribution_group_members.test", "members.*", "user1@contoso.onmicrosoft.com"),
					resource.TestCheckTypeSetElemAttr(
						"exchangeonline_distribution_group_members.test", "members.*", "user2@contoso.onmicrosoft.com"),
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
				Config: testConfigBasic(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group_members.test", "members.#", "2"),
				),
			},
			{
				Config: testConfigUpdated(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"exchangeonline_distribution_group_members.test", "members.#", "3"),
					resource.TestCheckTypeSetElemAttr(
						"exchangeonline_distribution_group_members.test", "members.*", "user1@contoso.onmicrosoft.com"),
					resource.TestCheckTypeSetElemAttr(
						"exchangeonline_distribution_group_members.test", "members.*", "user2@contoso.onmicrosoft.com"),
					resource.TestCheckTypeSetElemAttr(
						"exchangeonline_distribution_group_members.test", "members.*", "user3@contoso.onmicrosoft.com"),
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
				Config:      testConfigBasic(),
				ExpectError: regexp.MustCompile(`(?i)error|unexpected`),
			},
		},
	})
}

func testConfigBasic() string {
	return `
provider "exchangeonline" {}

resource "exchangeonline_distribution_group_members" "test" {
  distribution_group_id = "c3d4e5f6-a7b8-9012-cdef-123456789012"
  members = [
    "user1@contoso.onmicrosoft.com",
    "user2@contoso.onmicrosoft.com",
  ]
}
`
}

func testConfigUpdated() string {
	return `
provider "exchangeonline" {}

resource "exchangeonline_distribution_group_members" "test" {
  distribution_group_id = "c3d4e5f6-a7b8-9012-cdef-123456789012"
  members = [
    "user1@contoso.onmicrosoft.com",
    "user2@contoso.onmicrosoft.com",
    "user3@contoso.onmicrosoft.com",
  ]
}
`
}
