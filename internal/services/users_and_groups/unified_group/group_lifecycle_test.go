package unified_group

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/stretchr/testify/require"
)

const (
	groupName = "exchangeonline_unified_group.test"
	userA     = "00000000-0000-0000-0000-00000000000a"
	userB     = "00000000-0000-0000-0000-00000000000b"
	userC     = "00000000-0000-0000-0000-00000000000c"
)

func groupConfig(attributes string) string {
	if !strings.Contains(attributes, "display_name") {
		attributes += "\ndisplay_name = \"Name\""
	}
	if !strings.Contains(attributes, "mail_nickname") {
		attributes += "\nmail_nickname = \"nick\""
	}
	if !strings.Contains(attributes, "timeouts") {
		attributes += "\ntimeouts = { create = \"20s\", update = \"20s\", delete = \"20s\" }"
	}
	return "resource \"exchangeonline_unified_group\" \"test\" {\n" + attributes + "\n}"
}

func checkGroup(pairs ...string) resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for i := 0; i < len(pairs); i += 2 {
		checks = append(checks, resource.TestCheckResourceAttr(groupName, pairs[i], pairs[i+1]))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func action(a plancheck.ResourceActionType) resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(groupName, a)}}
}

// Every step also checks that the plan is empty after the apply. That fails if an
// old answer is taken for the result of a change.
func TestGroup_lifecycle(t *testing.T) {
	t.Parallel()
	f := &fakeGraph{staleAnswers: 9}
	expect := func(changes []string, bodies ...map[string]any) resource.TestCheckFunc {
		return func(*terraform.State) error {
			log, got := f.takeLog()
			log = slices.Compact(log) // a server that lags behind can refuse a removal at first
			if fmt.Sprint(log) != fmt.Sprint(changes) {
				return fmt.Errorf("expected the changes %v, got %v", changes, log)
			}
			for i, want := range bodies {
				delete(got[i], "@odata.type")
				if fmt.Sprint(got[i]) != fmt.Sprint(want) {
					return fmt.Errorf("expected the request %v, got %v", want, got[i])
				}
			}
			return nil
		}
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		CheckDestroy: func(*terraform.State) error {
			if f.group != nil {
				return fmt.Errorf("the group still exists")
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: groupConfig(`description = "text"` + "\n" + `visibility = "Private"` + "\nowners = [\"" + userA + "\"]\nmembers = [\"" + userA + "\", \"" + userB + "\"]"),
				Check: resource.ComposeAggregateTestCheckFunc(
					checkGroup("id", testGroupID, "group_id", testGroupID, "display_name", "Name", "mail_nickname", "nick", "description", "text",
						"visibility", "Private", "mail", "nick@example.com", "owners.#", "1", "members.#", "2"),
					expect([]string{"POST "})),
			},
			{
				// Only what changed is sent. The last owner cannot be removed before the new one is added.
				Config: groupConfig(`display_name = "New"` + "\n" + `description = ""` + "\nowners = [\"" + userB + "\"]\nmembers = [\"" + userB + "\", \"" + userC + "\"]"),
				Check: resource.ComposeAggregateTestCheckFunc(
					checkGroup("display_name", "New", "description", "", "visibility", "Private", "owners.0", userB),
					expect([]string{"PATCH ", "POST /owners/$ref", "DELETE /owners/" + userA + "/$ref", "POST /members/$ref", "DELETE /members/" + userA + "/$ref"},
						map[string]any{"displayName": "New", "description": nil})),
			},
			{
				// No longer configured: nothing is changed.
				Config: groupConfig(`display_name = "New"`),
				Check:  resource.ComposeAggregateTestCheckFunc(resource.TestCheckNoResourceAttr(groupName, "owners.#"), resource.TestCheckNoResourceAttr(groupName, "members.#"), expect([]string{})),
			},
			{
				Config:           groupConfig(`display_name = "New"` + "\n" + `mail_nickname = "other"`),
				ConfigPlanChecks: action(plancheck.ResourceActionUpdate),
				Check: resource.ComposeAggregateTestCheckFunc(checkGroup("mail_nickname", "other", "mail", "nick@example.com", "group_id", testGroupID),
					expect([]string{"PATCH "}, map[string]any{"mailNickname": "other"})),
			},
			{
				Config: groupConfig(`display_name = "New"` + "\n" + `mail_nickname = "other"` + "\nmembers = []"),
				Check:  resource.ComposeAggregateTestCheckFunc(checkGroup("members.#", "0"), expect([]string{"DELETE /members/" + userB + "/$ref", "DELETE /members/" + userC + "/$ref"})),
			},
			{
				Config:           groupConfig(`display_name = "New"` + "\n" + `mail_nickname = "other"` + "\nmembers = []\n" + `visibility = "HiddenMembership"`),
				ConfigPlanChecks: action(plancheck.ResourceActionDestroyBeforeCreate),
				Check:            resource.ComposeAggregateTestCheckFunc(checkGroup("visibility", "HiddenMembership"), expect([]string{"DELETE ", "POST "})),
			},
			{
				ResourceName: groupName, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"members.#", "timeouts"},
			},
		},
	})
}

func TestGroup_drift(t *testing.T) {
	t.Parallel()
	f := &fakeGraph{}
	config := groupConfig("members = [\"" + userA + "\"]")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{
			{Config: config, Check: checkGroup("visibility", "Public", "description", "")},
			{
				PreConfig: f.edit(func(g *fakeGroup) *fakeGroup { g.owners = []string{userC}; return g }), // not managed
				Config:    config, ConfigPlanChecks: action(plancheck.ResourceActionNoop),
			},
			{
				PreConfig: f.edit(func(g *fakeGroup) *fakeGroup {
					g.members, g.properties["displayName"] = []string{userB}, "Changed"
					return g
				}),
				Config: config, ConfigPlanChecks: action(plancheck.ResourceActionUpdate), Check: checkGroup("display_name", "Name", "members.0", userA),
			},
			{
				PreConfig: f.edit(func(*fakeGroup) *fakeGroup { return nil }),
				Config:    config, ConfigPlanChecks: action(plancheck.ResourceActionCreate),
			},
		},
	})
}

func TestGroup_addressPolicy(t *testing.T) {
	t.Parallel()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: (&fakeGraph{addressPolicy: true, staleAnswers: 9}).factories(t),
		Steps: []resource.TestStep{
			{Config: groupConfig(""), Check: checkGroup("mail", "nick@example.com")},
			{Config: groupConfig(`mail_nickname = "other"`), Check: checkGroup("mail", "other@example.com")},
		},
	})
}

func TestGroup_manyReferences(t *testing.T) {
	t.Parallel()
	f := &fakeGraph{staleAnswers: 9}
	var ids []string
	for i := range 25 {
		ids = append(ids, fmt.Sprintf("%q", fmt.Sprintf("00000000-0000-0000-0000-0000000000%02d", i)))
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{{
			Config: groupConfig("owners = [\"" + userA + "\"]\nmembers = [" + strings.Join(ids, ",") + "]"),
			Check: resource.ComposeAggregateTestCheckFunc(checkGroup("members.#", "25"), func(*terraform.State) error {
				_, bodies := f.takeLog()
				if n := len(bodies[0]["members@odata.bind"].([]any)); n != 19 {
					return fmt.Errorf("expected 19 members in the first request, got %d", n)
				}
				if len(f.group.members) != 25 || len(f.group.owners) != 1 {
					return fmt.Errorf("unexpected group: %v", f.group)
				}
				return nil
			}),
		}},
	})
}

// The group has to be in the state after an error. Otherwise nothing would delete it.
func TestGroup_unknownMember(t *testing.T) {
	t.Parallel()
	f := &fakeGraph{unknownUser: userC}
	config := groupConfig("members = [\"" + userA + "\"]")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{
			{Config: config},
			{Config: groupConfig("members = [\"" + userC + "\"]"), ExpectError: regexp.MustCompile(`failed to add the\s+member ` + userC)},
			{Config: config, Check: checkGroup("members.0", userA)},
		},
	})
}

func TestGroup_incompleteCreation(t *testing.T) {
	t.Parallel()
	f := &fakeGraph{staleAnswers: 1 << 30} // never settles
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: f.factories(t),
		Steps: []resource.TestStep{
			{Config: groupConfig(`timeouts = { create = "1s" }`), ExpectError: regexp.MustCompile(`was created, but is not\s+complete`)},
			{
				PreConfig: func() { f.staleAnswers, f.stale = 0, 0 },
				Config:    groupConfig(""), ConfigPlanChecks: action(plancheck.ResourceActionDestroyBeforeCreate),
			},
		},
	})
}

func TestGroup_validation(t *testing.T) {
	t.Parallel()
	for attributes, message := range map[string]string{
		`display_name = " x"`:                "must not have surrounding white space",
		`display_name = ""`:                  "between 1 and 256",
		`mail_nickname = "a b"`:              "only ASCII characters",
		`mail_nickname = "é"`:                "only ASCII characters",
		`mail_nickname = "a@b"`:              "must not contain any of",
		`mail_nickname = "a."`:               "must not end with a period",
		`visibility = "private"`:             "must be one of",
		`owners = []`:                        "at least 1 element",
		`owners = ["x"]`:                     "must be a lowercase UUID",
		`members = ["a@example.com"]`:        "must be a lowercase UUID",
		`members = [null]`:                   "null",
		`description = format("%01025d", 0)`: "at most 1024",
	} {
		t.Run(attributes, func(t *testing.T) {
			t.Parallel()
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: (&fakeGraph{}).factories(t),
				Steps:                    []resource.TestStep{{Config: groupConfig(attributes), PlanOnly: true, ExpectError: regexp.MustCompile(`(?i)` + strings.ReplaceAll(message, " ", `\s+`))}},
			})
		})
	}
}

func TestGroup_import(t *testing.T) {
	t.Parallel()
	existing := func(types ...any) *fakeGraph {
		return &fakeGraph{group: &fakeGroup{properties: map[string]any{"id": testGroupID, "displayName": "Name", "description": nil, "mailNickname": "nick",
			"mail": "nick@example.com", "visibility": "Public", "groupTypes": types}, owners: []string{userA}}}
	}
	imported := func(key string) string {
		return fmt.Sprintf("import {\n to = %s\n %s\n}\n", groupName, key) + groupConfig("")
	}
	identity := fmt.Sprintf("identity = { group_id = %q }", testGroupID)

	t.Run("identity", func(t *testing.T) {
		f := existing("Unified")
		resource.UnitTest(t, resource.TestCase{
			TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_12_0)},
			ProtoV6ProviderFactories: f.factories(t),
			Steps: []resource.TestStep{{Config: imported(identity), Check: resource.ComposeAggregateTestCheckFunc(checkGroup("group_id", testGroupID, "description", ""), func(*terraform.State) error {
				if log, _ := f.takeLog(); len(log) > 0 {
					return fmt.Errorf("the import changed the group: %v", log)
				}
				return nil
			})}},
		})
	})
	t.Run("security group", func(t *testing.T) {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: existing().factories(t),
			Steps:                    []resource.TestStep{{Config: imported(fmt.Sprintf("id = %q", testGroupID)), ExpectError: regexp.MustCompile(`is not a Microsoft 365\s+group`)}},
		})
	})
	t.Run("name", func(t *testing.T) {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: existing("Unified").factories(t),
			Steps:                    []resource.TestStep{{Config: imported(`id = "nick"`), ExpectError: regexp.MustCompile("must be the Entra object ID")}},
		})
	})
}

func TestInitialReferences(t *testing.T) {
	ids := make([]string, 30)
	require.Len(t, initialReferences(references{ids[:1], ids}).members, 19)
	require.Len(t, initialReferences(references{ids, ids}).owners, 20)
	require.Empty(t, initialReferences(references{ids, ids}).members)
	require.Empty(t, initialReferences(references{}))
}
