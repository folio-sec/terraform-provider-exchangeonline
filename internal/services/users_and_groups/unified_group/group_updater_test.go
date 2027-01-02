package unified_group

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/graph"
)

func newGroupUpdater(t *testing.T, f *fakeGraph) *groupUpdater {
	t.Helper()
	m, err := graph.NewGroupManagerForTest(f)
	require.NoError(t, err)
	return &groupUpdater{groups: m, timing: testGroupTiming}
}

func existingGroup() *fakeGroup {
	return &fakeGroup{properties: map[string]any{"id": testGroupID, "displayName": "Name", "description": nil, "mailNickname": "nick", "mail": "nick@example.com",
		"visibility": "Public", "groupTypes": []string{"Unified"}}, owners: []string{userA}, members: []string{userA}}
}

func testContext(t *testing.T, d time.Duration) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), d)
	t.Cleanup(cancel)
	return ctx
}

// A list that was read before an update can lack a member that was added a moment ago.
func TestGroupUpdater_outdatedList(t *testing.T) {
	f := &fakeGraph{group: existingGroup()}
	f.old = f.group.clone()
	f.group.members = []string{userA, userB}
	f.stale = 3 // the second answer, which is the list of members, is an old one
	u := newGroupUpdater(t, f)
	s, err := u.update(testContext(t, 10*time.Second), testGroupID, graph.GroupUpdateParameters{}, references{members: []string{userA}})
	require.NoError(t, err)
	require.Equal(t, []string{userA}, s.members)
	require.Equal(t, []string{userA}, f.group.members)
}

func TestGroupUpdater_settleReportsWhatIsMissing(t *testing.T) {
	name := "Other"
	_, err := newGroupUpdater(t, &fakeGraph{group: existingGroup(), lostUpdates: 1 << 30}).settle(testContext(t, 200*time.Millisecond), testGroupID, graph.GroupUpdateParameters{DisplayName: &name}, references{}, false)
	require.ErrorContains(t, err, "the group does not have the expected display_name")
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestGroupUpdater_settleFailsIfAnExistingGroupIsMissing(t *testing.T) {
	_, err := newGroupUpdater(t, &fakeGraph{}).settle(testContext(t, 10*time.Second), testGroupID, graph.GroupUpdateParameters{}, references{}, false)
	require.True(t, graph.IsNotFound(err))
	require.NotErrorIs(t, err, context.DeadlineExceeded)
}

func TestGroupUpdater_find(t *testing.T) {
	_, found, err := newGroupUpdater(t, &fakeGraph{}).find(testContext(t, 10*time.Second), testGroupID, references{})
	require.NoError(t, err)
	require.False(t, found)

	f := &fakeGraph{group: existingGroup(), stale: 1} // the first answer is a 404
	s, found, err := newGroupUpdater(t, f).find(testContext(t, 10*time.Second), testGroupID, references{})
	require.NoError(t, err)
	require.True(t, found)
	require.Nil(t, s.owners, "not managed")
}

func TestGroupUpdater_delete(t *testing.T) {
	t.Run("repeats a 404 of a server that does not know the group yet", func(t *testing.T) {
		f := &fakeGraph{group: existingGroup(), stale: 1}
		require.NoError(t, newGroupUpdater(t, f).delete(testContext(t, 10*time.Second), testGroupID))
		require.Nil(t, f.group)
		require.Equal(t, []string{"DELETE ", "DELETE "}, f.log)
	})
	t.Run("accepts a group that is already gone", func(t *testing.T) {
		f := &fakeGraph{}
		require.NoError(t, newGroupUpdater(t, f).delete(testContext(t, 10*time.Second), testGroupID))
		require.Len(t, f.log, testGroupTiming.stableReads)
	})
	t.Run("waits until the group is gone", func(t *testing.T) {
		f := &fakeGraph{group: existingGroup(), staleAnswers: 9}
		require.NoError(t, newGroupUpdater(t, f).delete(testContext(t, 10*time.Second), testGroupID))
		require.Zero(t, f.stale)
	})
}

func TestGroupUpdater_readsOnlyManagedReferences(t *testing.T) {
	var paths []string
	f := &fakeGraph{group: existingGroup()}
	m, err := graph.NewGroupManagerForTest(roundTripper(func(r *http.Request) (*http.Response, error) {
		paths = append(paths, r.URL.Path)
		return f.RoundTrip(r)
	}))
	require.NoError(t, err)
	u := &groupUpdater{groups: m, timing: testGroupTiming}
	_, err = u.read(testContext(t, time.Second), testGroupID, references{owners: []string{}})
	require.NoError(t, err)
	require.Equal(t, []string{"/v1.0/groups/" + testGroupID, "/v1.0/groups/" + testGroupID + "/owners"}, paths)
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Only the part that is still missing is sent again.
func TestGroupUpdater_lostUpdate(t *testing.T) {
	name, visibility := "New", "Private"
	f := &fakeGraph{group: existingGroup(), lostUpdates: 1}
	f.group.properties["visibility"] = visibility
	_, err := newGroupUpdater(t, f).update(testContext(t, 10*time.Second), testGroupID, graph.GroupUpdateParameters{DisplayName: &name, Visibility: &visibility}, references{})
	require.NoError(t, err)
	require.Equal(t, "New", f.group.properties["displayName"])
	require.Equal(t, []string{"PATCH ", "PATCH "}, f.log)
	require.Equal(t, map[string]any{"@odata.type": "#microsoft.graph.group", "displayName": "New"}, f.bodies[1])
}

// The list still contains a member that someone else removed.
func TestGroupUpdater_alreadyRemoved(t *testing.T) {
	f := &fakeGraph{group: existingGroup()}
	f.old = f.group.clone()
	f.old.members = []string{userA, userB}
	f.stale = 6 // the list is an old one
	_, err := newGroupUpdater(t, f).update(testContext(t, 10*time.Second), testGroupID, graph.GroupUpdateParameters{}, references{members: []string{userA}})
	require.NoError(t, err)
	require.Equal(t, []string{userA}, f.group.members)
	require.NotEmpty(t, f.log)
}
