package provider

import (
	"regexp"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/require"
)

const settingsName = "exchangeonline_unified_group_settings.test"

func settingsConfig(attributes string) string {
	return `resource "exchangeonline_unified_group_settings" "test" {
  group_id = "` + testGroupID + `"
` + attributes + `
}`
}

func check(pairs ...string) resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for i := 0; i < len(pairs); i += 2 {
		checks = append(checks, resource.TestCheckResourceAttr(settingsName, pairs[i], pairs[i+1]))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func TestUnifiedGroupSettings_lifecycle(t *testing.T) {
	f := newFakeExchange()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{
			{
				Config: settingsConfig(`
  alias             = "renamed"
  mail_tip          = "1 < 2 & more"
  max_send_size     = "10240 KB"
  custom_attribute1 = "x"
  require_sender_authentication_enabled = false`),
				Check: resource.ComposeAggregateTestCheckFunc(
					check("id", testGroupID, "alias", "renamed", "primary_smtp_address", "example@example.com", "mail_tip", "1 < 2 & more",
						"max_send_size", "10240 KB", "max_receive_size", "36MB", "custom_attribute1", "x", "custom_attribute2", ""),
					func(*terraform.State) error {
						// Settings that are not configured must not be sent.
						require.Len(t, f.lastSet(t), 6)
						return nil
					},
				),
			},
			{
				ResourceName:            settingsName,
				ImportState:             true,
				ImportStateId:           testGroupID,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"max_send_size"},
			},
			{
				// Drift of a configured setting is repaired, and only that setting is sent.
				PreConfig: f.change("CustomAttribute1", "changed"),
				Config: settingsConfig(`
  mail_tip          = ""
  custom_attribute1 = "x"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					// Removed settings keep their value.
					check("alias", "renamed", "mail_tip", "", "custom_attribute1", "x", "require_sender_authentication_enabled", "false"),
					func(*terraform.State) error {
						require.Equal(t, map[string]any{"Identity": testGroupID, "MailTip": "", "CustomAttribute1": "x"}, f.lastSet(t))
						return nil
					},
				),
			},
			{
				// Drift of a setting that is not configured is ignored.
				PreConfig: f.change("CustomAttribute2", "someone else"),
				Config: settingsConfig(`
  mail_tip          = ""
  custom_attribute1 = "x"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
		},
	})
	require.Equal(t, "renamed", f.group["Alias"], "destroy must not change the group")
}

func TestUnifiedGroupSettings_hiddenSettings(t *testing.T) {
	f := newFakeExchange()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{
			{
				Config: settingsConfig(`hidden_from_exchange_clients_enabled = true`),
				Check:  check("hidden_from_exchange_clients_enabled", "true", "hidden_from_address_lists_enabled", "true"),
			},
			{
				Config: settingsConfig(`hidden_from_exchange_clients_enabled = false`),
				Check:  check("hidden_from_exchange_clients_enabled", "false", "hidden_from_address_lists_enabled", "false"),
			},
			{
				Config: settingsConfig("hidden_from_exchange_clients_enabled = true\nhidden_from_address_lists_enabled = false"),
				Check:  check("hidden_from_exchange_clients_enabled", "true", "hidden_from_address_lists_enabled", "false"),
			},
			{
				Config: settingsConfig("hidden_from_exchange_clients_enabled = false\nhidden_from_address_lists_enabled = true"),
				Check:  check("hidden_from_exchange_clients_enabled", "false", "hidden_from_address_lists_enabled", "true"),
			},
		},
	})
}

func TestUnifiedGroupSettings_newGroup(t *testing.T) {
	f := newFakeExchange()
	f.notFound, f.notReady, f.resetAliasAfter = 3, 2, 4
	f.group["WhenCreatedUTC"] = time.Now().Add(time.Hour).UTC().Format("2006-01-02T15:04:05.0000000Z")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{{
			Config: settingsConfig(`alias = "renamed"`),
			Check:  check("alias", "renamed"),
		}},
	})
	require.Len(t, f.sets, 2, "the alias must be set again after it was reset")
}

func TestUnifiedGroupSettings_deletedGroup(t *testing.T) {
	f := newFakeExchange()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{
			{Config: settingsConfig(`custom_attribute1 = "x"`)},
			{
				PreConfig: func() {
					f.mu.Lock()
					defer f.mu.Unlock()
					f.group = nil
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestUnifiedGroupSettings_validation(t *testing.T) {
	f := newFakeExchange()
	factories := f.factories(t)
	for attribute, message := range map[string]string{
		`mail_tip = "<b>x</b>"`:                                 "markup",
		`max_send_size = "10 apples"`:                           "must be a whole number",
		"timeouts = { create = \"50ms\" }\nalias = \"renamed\"": "Unable to find the Microsoft 365 group",
	} {
		f.notFound = 1 << 20
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps:                    []resource.TestStep{{Config: settingsConfig(attribute), ExpectError: regexp.MustCompile(message)}},
		})
	}
	require.Empty(t, f.sets)
}

func TestUnifiedGroupDataSource(t *testing.T) {
	f := newFakeExchange()
	name := "data.exchangeonline_unified_group.test"
	config := func(s string) string { return "data \"exchangeonline_unified_group\" \"test\" {\n" + s + "\n}" }
	steps := []resource.TestStep{
		{Config: config(""), ExpectError: regexp.MustCompile("Exactly one of")},
		{Config: config(`alias = "missing"`), ExpectError: regexp.MustCompile("couldn't be found")},
		{Config: config(`alias = "Display name"`), ExpectError: regexp.MustCompile("No group has the requested value")},
	}
	for _, lookup := range []string{`group_id = "` + testGroupID + `"`, `alias = "example"`, `primary_smtp_address = "example@example.com"`} {
		steps = append(steps, resource.TestStep{
			Config: config(lookup),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(name, "group_id", testGroupID),
				resource.TestCheckResourceAttr(name, "alias", "example"),
				resource.TestCheckResourceAttr(name, "display_name", "Display name"),
				resource.TestCheckResourceAttr(name, "email_addresses.#", "1"),
				resource.TestCheckResourceAttr(name, "max_receive_size", "36MB"),
			),
		})
	}
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: f.factories(t), Steps: steps})
}
