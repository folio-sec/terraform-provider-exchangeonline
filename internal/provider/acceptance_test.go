package provider

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// graphDelay is longer than Microsoft Graph takes to show settings that were
// changed in Exchange Online (115 and 155 seconds were measured). azuread_group
// must not be updated earlier, see the documentation of the resource.
const graphDelay = 200 * time.Second

// The acceptance tests cover the combination with azuread_group. The service
// principal needs the Graph permission Group.ReadWrite.All, the Exchange
// permission Exchange.ManageAsApp and the role Exchange Administrator.
func accTestCase(t *testing.T, steps func(name, domain string, config func(displayName, settings string) string) []resource.TestStep) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC is not set")
	}
	t.Parallel()
	domain := os.Getenv("ENTRA_INITIAL_DOMAIN")
	if domain == "" {
		t.Fatal("ENTRA_INITIAL_DOMAIN must be set")
	}

	name := "tfexo-acc-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlphaNum)
	config := func(displayName, settings string) string {
		return fmt.Sprintf(`
provider "azuread" {
  tenant_id     = %[5]q
  client_id     = %[6]q
  client_secret = %[7]q
  use_oidc      = %[8]t
}

resource "azuread_group" "test" {
  display_name     = %[2]q
  mail_nickname    = %[1]q
  mail_enabled     = true
  security_enabled = false
  types            = ["Unified"]

  lifecycle {
    ignore_changes = [
      mail_nickname,
      auto_subscribe_new_members,
      external_senders_allowed,
      hide_from_address_lists,
      hide_from_outlook_clients,
    ]
  }
}

resource "exchangeonline_unified_group_settings" "test" {
  group_id             = azuread_group.test.object_id
  alias                = "%[1]s-new"
  primary_smtp_address = "%[1]s-new@%[3]s"
%[4]s
}

data "exchangeonline_unified_group" "test" {
  group_id = exchangeonline_unified_group_settings.test.group_id
}
`, name, displayName, domain, settings,
			os.Getenv("ENTRA_TENANT_ID"), os.Getenv("ENTRA_CLIENT_ID"), os.Getenv("ENTRA_CLIENT_SECRET"), os.Getenv("ENTRA_USE_OIDC") == "true")
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"exchangeonline": providerserver.NewProtocol6WithError(New("acc")()),
		},
		ExternalProviders: map[string]resource.ExternalProvider{
			"azuread": {Source: "hashicorp/azuread", VersionConstraint: "~> 3.0"},
		},
		Steps: steps(name, domain, config),
	})
}

const accSettings = `
  hidden_from_exchange_clients_enabled  = true
  hidden_from_address_lists_enabled     = false
  require_sender_authentication_enabled = false
  mail_tip                              = "1 < 2 & more"
  max_send_size                         = "10MB"
  custom_attribute1                     = "a"`

func TestAccUnifiedGroupSettings_lifecycle(t *testing.T) {
	accTestCase(t, func(name, domain string, config func(string, string) string) []resource.TestStep {
		return []resource.TestStep{
			{
				Config: config(name, accSettings),
				Check: resource.ComposeAggregateTestCheckFunc(
					check("alias", name+"-new", "primary_smtp_address", name+"-new@"+domain, "hidden_from_exchange_clients_enabled", "true",
						"hidden_from_address_lists_enabled", "false", "mail_tip", "1 < 2 & more", "max_send_size", "10MB"),
					resource.TestCheckResourceAttr("data.exchangeonline_unified_group.test", "alias", name+"-new"),
				),
			},
			{
				Config:           config(name, accSettings),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
			{
				Config: config(name, `
  hidden_from_exchange_clients_enabled = false
  mail_tip                             = ""
  custom_attribute1                    = "b"`),
				Check: check("alias", name+"-new", "hidden_from_exchange_clients_enabled", "false", "hidden_from_address_lists_enabled", "false",
					"require_sender_authentication_enabled", "false", "mail_tip", "", "custom_attribute1", "b", "max_send_size", "10MB"),
			},
			{
				ResourceName:      settingsName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		}
	})
}

// Both providers update the same group in one run.
func TestAccUnifiedGroupSettings_azureadUpdate(t *testing.T) {
	accTestCase(t, func(name, _ string, config func(string, string) string) []resource.TestStep {
		return []resource.TestStep{
			{Config: config(name, accSettings)},
			{
				PreConfig: func() { time.Sleep(graphDelay) },
				Config:    config(name+" renamed", accSettings+"\n  custom_attribute2 = \"c\""),
				Check: resource.ComposeAggregateTestCheckFunc(
					check("alias", name+"-new", "hidden_from_exchange_clients_enabled", "true", "hidden_from_address_lists_enabled", "false",
						"require_sender_authentication_enabled", "false", "custom_attribute2", "c"),
					resource.TestCheckResourceAttr("data.exchangeonline_unified_group.test", "display_name", name+" renamed"),
				),
			},
		}
	})
}
