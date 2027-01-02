package unified_group

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/stretchr/testify/require"
)

const settingsName = "exchangeonline_unified_group_settings.test"

// settingsConfig uses short timeouts, so that a value that is never confirmed fails the test quickly.
func settingsConfig(attributes string) string {
	if !strings.Contains(attributes, "timeouts") {
		attributes += "\ntimeouts = { create = \"20s\", update = \"20s\" }"
	}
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

func TestSettings_lifecycle(t *testing.T) {
	t.Parallel()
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
				ImportStateVerifyIgnore: []string{"max_send_size", "timeouts"},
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

func TestSettings_hiddenSettings(t *testing.T) {
	t.Parallel()
	f := newFakeExchange()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{
			{
				Config: settingsConfig(`hidden_from_exchange_clients_enabled = true`),
				Check:  check("hidden_from_exchange_clients_enabled", "true", "hidden_from_address_lists_enabled", "false"),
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
			{
				Config: settingsConfig("hidden_from_exchange_clients_enabled = true"),
				Check:  check("hidden_from_exchange_clients_enabled", "true", "hidden_from_address_lists_enabled", "true"),
			},
			{
				// The setting that is not configured keeps its value.
				Config: settingsConfig("hidden_from_exchange_clients_enabled = false"),
				Check:  check("hidden_from_exchange_clients_enabled", "false", "hidden_from_address_lists_enabled", "true"),
			},
		},
	})
}

func TestSettings_newGroup(t *testing.T) {
	t.Parallel()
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

func TestSettings_deletedGroup(t *testing.T) {
	t.Parallel()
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
				RefreshPlanChecks: resource.RefreshPlanChecks{PostRefresh: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(settingsName, plancheck.ResourceActionCreate),
				}},
			},
		},
	})
}

func TestSettings_validation(t *testing.T) {
	t.Parallel()
	f := newFakeExchange()
	factories := f.factories(t)
	for attribute, message := range map[string]string{
		`mail_tip = "<b>x</b>"`:       "markup",
		`mail_tip = "R&amp;D"`:        "HTML entities",
		`alias = ""`:                  "string length must be between 1 and 64",
		`max_send_size = "10 apples"`: "must be a whole number",
		"timeouts = { create = \"50ms\" }\nalias = \"renamed\"": "Unable to find the Microsoft 365 group",
	} {
		f.notFound = 1 << 20
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps:                    []resource.TestStep{{Config: settingsConfig(attribute), ExpectError: regexp.MustCompile(message)}},
		})
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      `resource "exchangeonline_unified_group_settings" "test" { group_id = "11111111-2222-3333-4444-55555555555A" }`,
			ExpectError: regexp.MustCompile("must be a lowercase UUID"),
		}},
	})
	require.Empty(t, f.sets)
}

// An update would only send the differences to the settings of the old group.
func TestSettings_changedGroup(t *testing.T) {
	t.Parallel()
	f := newFakeExchange()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{
			{Config: settingsConfig(`custom_attribute1 = "x"`)},
			{
				Config: `resource "exchangeonline_unified_group_settings" "test" {
					group_id = "99999999-2222-3333-4444-555555555555"
					timeouts = { create = "50ms" }
				}`,
				ExpectError: regexp.MustCompile("Unable to find the Microsoft 365 group"), // the fake has only one group
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(settingsName, plancheck.ResourceActionReplace),
				}},
			},
		},
	})
}

func TestDataSource(t *testing.T) {
	t.Parallel()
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
				resource.TestCheckResourceAttr(name, "access_type", "Private"),
				resource.TestCheckResourceAttr(name, "notes", "Notes"),
				resource.TestCheckResourceAttr(name, "email_addresses.#", "1"),
				resource.TestCheckResourceAttr(name, "max_receive_size", "36MB"),
			),
		})
	}
	// The configured case is kept, otherwise Terraform reports an inconsistent result.
	steps = append(steps, resource.TestStep{Config: config(`alias = "EXAMPLE"`), Check: resource.TestCheckResourceAttr(name, "alias", "EXAMPLE")})
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: f.factories(t), Steps: steps})
}

func TestSettings_changeDuringApply(t *testing.T) {
	t.Parallel()
	f := newFakeExchange()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{
			{Config: settingsConfig(`custom_attribute1 = "a"`)},
			{
				PreConfig: func() {
					f.onSet = func(group map[string]any) { group["RequireSenderAuthenticationEnabled"] = false }
				},
				Config: settingsConfig(`custom_attribute1 = "b"`),
				Check:  check("custom_attribute1", "b"),
			},
			{
				RefreshState: true,
				Check:        check("require_sender_authentication_enabled", "false"),
			},
		},
	})
}

func TestSettings_errorsWhileAliasIsWatched(t *testing.T) {
	t.Parallel()
	f := newFakeExchange()
	f.group["WhenCreatedUTC"] = time.Now().Add(time.Hour).UTC().Format("2006-01-02T15:04:05.0000000Z")
	f.onSet = func(map[string]any) { f.getStatus, f.onSet = []int{0, 404, 502, 0, 404}, nil }
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps:                    []resource.TestStep{{Config: settingsConfig(`alias = "renamed"`), Check: check("alias", "renamed")}},
	})
	require.Empty(t, f.getStatus)
}

func TestSettings_unconfirmedValue(t *testing.T) {
	t.Parallel()
	f := newFakeExchange()
	f.onSet = func(group map[string]any) { group["CustomAttribute3"] = "rewritten" }
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{{
			Config:      settingsConfig("custom_attribute3 = \"x\"\ntimeouts = { create = \"300ms\" }"),
			ExpectError: regexp.MustCompile(`(?s)does\s+not\s+return\s+the\s+new\s+value\s+of\s+custom_attribute3`),
		}},
	})
}

func TestSettings_wrongGroup(t *testing.T) {
	t.Parallel()
	f := newFakeExchange()
	f.group["ExternalDirectoryObjectId"] = "99999999-2222-3333-4444-555555555555"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps:                    []resource.TestStep{{Config: settingsConfig(`alias = "x"`), ExpectError: regexp.MustCompile(`Exchange\s+Online\s+returned`)}},
	})
	require.Empty(t, f.sets)
}

func TestSettings_importBlock(t *testing.T) {
	t.Parallel()
	f := newFakeExchange()
	step := func(kind resource.ImportStateKind) resource.TestStep {
		return resource.TestStep{
			ResourceName: settingsName, ImportState: true, ImportStateKind: kind, ImportStateId: testGroupID,
			ImportPlanChecks: resource.ImportPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(settingsName, plancheck.ResourceActionNoop),
			}},
		}
	}
	byIdentity := step(resource.ImportBlockWithResourceIdentity)
	byIdentity.ImportStateId = "" // taken from the identity in the state
	resource.UnitTest(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_12_0)},
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{
			{
				Config: settingsConfig("custom_attribute1 = \"x\"\ntimeouts = null"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectIdentity(settingsName, map[string]knownvalue.Check{"group_id": knownvalue.StringExact(testGroupID)}),
				},
			},
			step(resource.ImportBlockWithID),
			byIdentity,
		},
	})
}

func TestSettings_importInvalidIdentity(t *testing.T) {
	t.Parallel()
	f := newFakeExchange()
	resource.UnitTest(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_12_0)},
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{{
			Config:      settingsConfig("") + "\nimport {\n  to = " + settingsName + "\n  identity = { group_id = \"example\" }\n}",
			ExpectError: regexp.MustCompile("Invalid import ID"),
		}},
	})
}

func TestSettings_importInvalidID(t *testing.T) {
	t.Parallel()
	f := newFakeExchange()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{{
			Config: settingsConfig(""), ResourceName: settingsName, ImportState: true, ImportStateId: "example",
			ExpectError: regexp.MustCompile("Invalid import ID"),
		}},
	})
}

// Without settings the resource only reads the group.
func TestSettings_empty(t *testing.T) {
	t.Parallel()
	f := newFakeExchange()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps:                    []resource.TestStep{{Config: settingsConfig(""), Check: check("alias", "example", "mail_tip", "", "max_send_size", "35MB")}},
	})
	require.Empty(t, f.sets)
}

func TestSettings_sideEffects(t *testing.T) {
	t.Parallel()
	f := newFakeExchange()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{
			{Config: settingsConfig(`alias = "one"`)},
			{
				// An address policy derives the address, and a subscription setting changes another one.
				PreConfig: func() {
					f.onSet = func(group map[string]any) {
						group["PrimarySmtpAddress"] = "two@example.com"
						group["AlwaysSubscribeMembersToCalendarEvents"] = true
					}
				},
				Config: settingsConfig("alias = \"two\"\nauto_subscribe_new_members = true"),
				Check:  check("alias", "two", "primary_smtp_address", "two@example.com", "always_subscribe_members_to_calendar_events", "true"),
			},
		},
	})
}

// The case of an address and the notation of a size are not differences.
func TestSettings_equivalentValues(t *testing.T) {
	t.Parallel()
	f := newFakeExchange()
	config := settingsConfig("primary_smtp_address = \"Example@Example.com\"\nmax_receive_size = \"Unlimited\"\nmax_send_size = \"1 GB\"")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{
			{Config: config},
			{PreConfig: f.change("PrimarySmtpAddress", "example@example.com"), Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}},
		},
	})
}

// An import saves the notation of the provider, which can differ from the configured one.
func TestSettings_importEquivalentValues(t *testing.T) {
	t.Parallel()
	f := newFakeExchange()
	config := func(attributes string) string {
		return fmt.Sprintf(`
import {
  to = %s
  id = %q
}
resource "exchangeonline_unified_group_settings" "test" {
  group_id = %q
  %s
}`, settingsName, testGroupID, testGroupID, attributes)
	}
	same := "primary_smtp_address = \"Example@Example.com\"\nmax_receive_size = \"36 MB\"\nmax_send_size = \"35840 KB\"\n"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{
			{Config: config(same), ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(settingsName, plancheck.ResourceActionNoop),
			}}},
			{Config: config(same + `custom_attribute1 = "x"`), Check: check("custom_attribute1", "x", "max_send_size", "35MB")},
		},
	})
	require.Equal(t, map[string]any{"Identity": testGroupID, "CustomAttribute1": "x"}, f.lastSet(t))
}

func TestSettings_unknownValues(t *testing.T) {
	t.Parallel()
	f := newFakeExchange()
	config := func(v string) string {
		return `resource "terraform_data" "v" { input = "` + v + `" }
` + settingsConfig(`custom_attribute1 = terraform_data.v.output`)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{
			{Config: config("a"), Check: check("custom_attribute1", "a")},
			{Config: config("b"), Check: check("custom_attribute1", "b")},
		},
	})
}

func TestDataSource_newGroup(t *testing.T) {
	t.Parallel()
	f := newFakeExchange()
	f.notFound = 3
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{{
			Config: `data "exchangeonline_unified_group" "test" { group_id = "` + testGroupID + `" }`,
			Check:  resource.TestCheckResourceAttr("data.exchangeonline_unified_group.test", "alias", "example"),
		}},
	})
}
