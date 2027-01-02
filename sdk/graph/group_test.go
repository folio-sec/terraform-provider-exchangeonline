package graph

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	groupID = "11111111-2222-3333-4444-555555555555"
	userID  = "00000000-0000-0000-0000-00000000000a"
	baseURL = "https://graph.microsoft.com/v1.0"
)

type answer struct {
	status int
	body   string
}

// fakeGraph answers in the given order and records the requests.
type fakeGraph struct {
	answers  []answer
	requests []string
	bodies   []string
	tokens   []string
}

func (f *fakeGraph) RoundTrip(r *http.Request) (*http.Response, error) {
	body := ""
	if r.Body != nil {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		body = string(data)
	}
	f.requests = append(f.requests, r.Method+" "+r.URL.String())
	f.bodies = append(f.bodies, body)
	f.tokens = append(f.tokens, r.Header.Get("Authorization"))
	a := f.answers[0]
	f.answers = f.answers[1:]
	return &http.Response{StatusCode: a.status, Status: http.StatusText(a.status), Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(strings.NewReader(a.body)), Request: r}, nil
}

func newFake(t *testing.T, answers ...answer) (*fakeGraph, *GroupManager) {
	t.Helper()
	f := &fakeGraph{answers: answers}
	m, err := NewGroupManagerForTest(f)
	require.NoError(t, err)
	return f, m
}

const groupBody = `{"id":"` + groupID + `","displayName":"Name","description":null,"mailNickname":"nick","mail":"nick@example.com","visibility":"Private","groupTypes":["Unified"]}`

func graphError(message string) string {
	return `{"error":{"code":"Request_BadRequest","message":"` + message + `","innerError":{}}}`
}

func TestGroupManager_Create(t *testing.T) {
	f, m := newFake(t, answer{201, groupBody}, answer{201, groupBody})
	g, err := m.Create(context.Background(), GroupCreateParameters{DisplayName: "Name", MailNickname: "nick", Description: "text", Visibility: "Private",
		Owners: []string{userID}, Members: []string{userID}})
	require.NoError(t, err)
	require.Equal(t, &Group{ID: groupID, DisplayName: "Name", MailNickname: "nick", Mail: "nick@example.com", Visibility: "Private", Unified: true}, g)
	require.Equal(t, "POST "+baseURL+"/groups", f.requests[0])
	require.Equal(t, "Bearer test-token", f.tokens[0])
	require.JSONEq(t, `{"@odata.type":"#microsoft.graph.group","displayName":"Name","mailNickname":"nick","description":"text","visibility":"Private","mailEnabled":true,
		"securityEnabled":false,"groupTypes":["Unified"],"owners@odata.bind":["`+baseURL+`/directoryObjects/`+userID+`"],"members@odata.bind":["`+baseURL+`/directoryObjects/`+userID+`"]}`, f.bodies[0])

	_, err = m.Create(context.Background(), GroupCreateParameters{DisplayName: "Name", MailNickname: "nick"})
	require.NoError(t, err)
	require.JSONEq(t, `{"@odata.type":"#microsoft.graph.group","displayName":"Name","mailNickname":"nick","mailEnabled":true,"securityEnabled":false,"groupTypes":["Unified"]}`, f.bodies[1])
}

// A repeated request could hide that the first one created a group.
func TestGroupManager_Create_isNotRepeated(t *testing.T) {
	f, m := newFake(t, answer{503, graphError("unavailable")}, answer{201, groupBody})
	_, err := m.Create(context.Background(), GroupCreateParameters{DisplayName: "Name", MailNickname: "nick"})
	require.ErrorContains(t, err, "may have been created nevertheless")
	require.Len(t, f.requests, 1)
}

func TestGroupManager_Update(t *testing.T) {
	name, empty, nick, visibility := "New", "", "new", "Public"
	f, m := newFake(t, answer{204, ""}, answer{204, ""})
	require.NoError(t, m.Update(context.Background(), groupID, GroupUpdateParameters{Description: &empty}))
	require.NoError(t, m.Update(context.Background(), groupID, GroupUpdateParameters{DisplayName: &name, MailNickname: &nick, Visibility: &visibility}))
	require.Equal(t, "PATCH "+baseURL+"/groups/"+groupID, f.requests[0])
	require.JSONEq(t, `{"@odata.type":"#microsoft.graph.group","description":null}`, f.bodies[0])
	require.JSONEq(t, `{"@odata.type":"#microsoft.graph.group","displayName":"New","mailNickname":"new","visibility":"Public"}`, f.bodies[1])
}

func TestGroupManager_references(t *testing.T) {
	ctx := context.Background()
	f, m := newFake(t, answer{204, ""}, answer{204, ""}, answer{204, ""}, answer{204, ""})
	require.NoError(t, m.AddOwner(ctx, groupID, userID))
	require.NoError(t, m.AddMember(ctx, groupID, userID))
	require.NoError(t, m.RemoveOwner(ctx, groupID, userID))
	require.NoError(t, m.RemoveMember(ctx, groupID, userID))
	group := baseURL + "/groups/" + groupID
	require.Equal(t, []string{"POST " + group + "/owners/$ref", "POST " + group + "/members/$ref",
		"DELETE " + group + "/owners/" + userID + "/$ref", "DELETE " + group + "/members/" + userID + "/$ref"}, f.requests)
	require.JSONEq(t, `{"@odata.id":"`+baseURL+`/directoryObjects/`+userID+`"}`, f.bodies[0])
	require.JSONEq(t, `{"@odata.id":"`+baseURL+`/directoryObjects/`+userID+`"}`, f.bodies[1])
}

func TestGroupManager_list(t *testing.T) {
	second := "00000000-0000-0000-0000-00000000000b"
	page := func(id, next string) string {
		return `{` + next + `"value":[{"@odata.type":"#microsoft.graph.user","id":"` + id + `"}]}`
	}
	for name, list := range map[string]func(*GroupManager) ([]string, error){
		"owners":  func(m *GroupManager) ([]string, error) { return m.ListOwners(context.Background(), groupID) },
		"members": func(m *GroupManager) ([]string, error) { return m.ListMembers(context.Background(), groupID) },
	} {
		t.Run(name, func(t *testing.T) {
			f, m := newFake(t, answer{200, page(userID, `"@odata.nextLink":"`+baseURL+`/groups/`+groupID+`/`+name+`?$skiptoken=x",`)}, answer{200, page(second, "")}, answer{200, `{"value":[]}`})
			ids, err := list(m)
			require.NoError(t, err)
			require.Equal(t, []string{userID, second}, ids)
			require.Equal(t, "GET "+baseURL+"/groups/"+groupID+"/"+name+"?%24select=id&%24top=999", f.requests[0])
			ids, err = list(m)
			require.NoError(t, err)
			require.Equal(t, []string{}, ids)
		})
	}
}

func TestGroupManager_errors(t *testing.T) {
	ctx := context.Background()
	_, m := newFake(t,
		answer{404, graphError("Resource 'x' does not exist or one of its queried reference-property objects are not present.")},
		answer{400, graphError("One or more added object references already exist for the following modified properties: 'members'.")},
		answer{400, graphError("One or more removed object references do not exist for the following modified properties: 'members'.")},
		answer{400, graphError("The group must have at least one owner, hence this owner cannot be removed.")},
		answer{403, graphError("Insufficient privileges to complete the operation.")},
		answer{200, `{"id":"` + groupID + `","groupTypes":[]}`})
	_, err := m.Get(ctx, groupID)
	require.True(t, IsNotFound(err))
	require.ErrorContains(t, err, "failed to get the group")
	require.NoError(t, m.AddMember(ctx, groupID, userID), "already added")
	require.NoError(t, m.RemoveMember(ctx, groupID, userID), "already removed")
	err = m.RemoveOwner(ctx, groupID, userID)
	require.ErrorContains(t, err, "must have at least one owner")
	require.True(t, IsLastOwner(err))
	require.False(t, IsNotFound(err))
	err = m.Delete(ctx, groupID)
	require.ErrorContains(t, err, "Insufficient privileges")
	require.False(t, IsLastOwner(err))
	g, err := m.Get(ctx, groupID)
	require.NoError(t, err)
	require.False(t, g.Unified)
}
