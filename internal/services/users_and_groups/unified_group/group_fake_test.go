package unified_group

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/testutil"
)

// fakeGroup is nil in a fakeGraph if the group does not exist.
type fakeGroup struct {
	properties      map[string]any
	owners, members []string
}

func (g *fakeGroup) clone() *fakeGroup {
	if g == nil {
		return nil
	}
	return &fakeGroup{maps.Clone(g.properties), slices.Clone(g.owners), slices.Clone(g.members)}
}

// fakeGraph imitates the behavior that was measured against Microsoft Graph: after
// a change, old states are returned in turn with the new one for some time.
type fakeGraph struct {
	mu            sync.Mutex
	group, old    *fakeGroup
	staleAnswers  int // how many answers alternate after a change
	stale         int
	unknownUser   string // adding it fails with a 404
	addressPolicy bool   // derives the address from the mail nickname
	lostUpdates   int    // how many updates are accepted and then undone by Exchange
	log           []string
	bodies        []map[string]any
}

const graphNotFound = "Resource 'x' does not exist or one of its queried reference-property objects are not present."

func (f *fakeGraph) RoundTrip(r *http.Request) (*http.Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var body map[string]any
	if r.Body != nil {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		if len(data) > 0 {
			if err := json.Unmarshal(data, &body); err != nil {
				return nil, err
			}
		}
	}
	status, response := f.handle(r.Method, strings.TrimPrefix(r.URL.Path, "/v1.0/groups"), body)
	data, err := json.Marshal(response)
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(string(data))), Request: r}, nil
}

func graphFailure(status int, message string) (int, any) {
	return status, map[string]any{"error": map[string]any{"code": "x", "message": message}}
}

func (f *fakeGraph) change(apply func(g *fakeGroup) *fakeGroup) {
	f.old, f.stale = f.group.clone(), f.staleAnswers
	f.group = apply(f.group)
}

func (f *fakeGraph) handle(method, path string, body map[string]any) (int, any) {
	if method != http.MethodGet {
		f.log = append(f.log, method+" "+strings.TrimPrefix(path, "/"+testGroupID))
		f.bodies = append(f.bodies, body)
	}
	if path == "" {
		return f.create(body)
	}

	// Every second answer is an old one, but the last one of them is not the last change.
	g := f.group
	if f.stale > 0 {
		if f.stale--; f.stale%2 == 0 {
			g = f.old
		}
	}
	rest, ok := strings.CutPrefix(path, "/"+testGroupID)
	if !ok || g == nil {
		return graphFailure(404, graphNotFound)
	}
	kind, objectID := "", ""
	if parts := strings.Split(strings.Trim(rest, "/"), "/"); len(parts) > 0 {
		kind = parts[0]
		if len(parts) == 3 {
			objectID = parts[1]
		}
	}
	switch {
	case method == http.MethodGet && kind == "":
		return 200, g.properties
	case method == http.MethodGet:
		objects := []any{}
		for _, id := range *g.list(kind) {
			objects = append(objects, map[string]any{"@odata.type": "#microsoft.graph.user", "id": id})
		}
		return 200, map[string]any{"value": objects}
	case method == http.MethodPatch:
		if f.lostUpdates > 0 {
			f.lostUpdates--
			return 204, nil
		}
		f.change(func(g *fakeGroup) *fakeGroup {
			for k, v := range body {
				if k != "@odata.type" {
					g.properties[k] = v
				}
				if k == "mailNickname" && f.addressPolicy {
					g.properties["mail"] = fmt.Sprint(v) + "@example.com"
				}
			}
			return g
		})
	case method == http.MethodDelete && kind == "":
		f.change(func(*fakeGroup) *fakeGroup { return nil })
	case method == http.MethodPost:
		return f.add(kind, lastSegment(body["@odata.id"]))
	case method == http.MethodDelete:
		return f.remove(g, kind, objectID)
	}
	return 204, nil
}

func (f *fakeGraph) create(body map[string]any) (int, any) {
	if f.group != nil {
		return graphFailure(400, "Another object with the same value for property mailNickname already exists.")
	}
	f.change(func(*fakeGroup) *fakeGroup {
		g := &fakeGroup{properties: map[string]any{"id": testGroupID, "displayName": body["displayName"], "description": body["description"],
			"mailNickname": body["mailNickname"], "mail": fmt.Sprint(body["mailNickname"]) + "@example.com", "visibility": body["visibility"], "groupTypes": body["groupTypes"]}}
		if g.properties["visibility"] == nil {
			g.properties["visibility"] = "Public"
		}
		for _, kind := range []string{"owners", "members"} {
			urls, _ := body[kind+"@odata.bind"].([]any)
			for _, url := range urls {
				*g.list(kind) = append(*g.list(kind), lastSegment(url))
			}
		}
		return g
	})
	return 201, f.group.properties
}

func (f *fakeGraph) add(kind, id string) (int, any) {
	if id == f.unknownUser {
		return graphFailure(404, graphNotFound)
	}
	if slices.Contains(*f.group.list(kind), id) {
		return graphFailure(400, "One or more added object references already exist for the following modified properties: '"+kind+"'.")
	}
	f.change(func(g *fakeGroup) *fakeGroup { *g.list(kind) = append(*g.list(kind), id); return g })
	return 204, nil
}

// remove checks the state of the server that answers, which can be an old one.
func (f *fakeGraph) remove(seen *fakeGroup, kind, id string) (int, any) {
	if !slices.Contains(*seen.list(kind), id) {
		return graphFailure(404, graphNotFound)
	}
	if !slices.Contains(*f.group.list(kind), id) {
		return graphFailure(400, "One or more removed object references do not exist for the following modified properties: '"+kind+"'.")
	}
	if kind == "owners" && len(seen.owners) == 1 {
		return graphFailure(400, "The group must have at least one owner, hence this owner cannot be removed.")
	}
	f.change(func(g *fakeGroup) *fakeGroup {
		*g.list(kind) = slices.DeleteFunc(slices.Clone(*g.list(kind)), func(s string) bool { return s == id })
		return g
	})
	return 204, nil
}

func (g *fakeGroup) list(kind string) *[]string {
	if kind == "owners" {
		return &g.owners
	}
	return &g.members
}

func lastSegment(url any) string {
	s := fmt.Sprint(url)
	return s[strings.LastIndex(s, "/")+1:]
}

// takeLog returns the changes since the last call.
func (f *fakeGraph) takeLog() ([]string, []map[string]any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	log, bodies := f.log, f.bodies
	f.log, f.bodies = nil, nil
	return log, bodies
}

// edit changes the group outside of Terraform.
func (f *fakeGraph) edit(change func(g *fakeGroup) *fakeGroup) func() {
	return func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.stale = 0
		f.group = change(f.group)
	}
}

// stableReads is larger than the longest run of new values in the fake, which is 1.
var testGroupTiming = groupTiming{pollInterval: time.Millisecond, stableReads: 4, referenceWait: 20 * time.Millisecond}

func (f *fakeGraph) factories(t *testing.T) map[string]func() (tfprotov6.ProviderServer, error) {
	t.Helper()
	return testutil.Factories(t, newFakeExchange().handle, f,
		[]func() resource.Resource{func() resource.Resource { return &groupResource{updater: groupUpdater{timing: testGroupTiming}} }}, nil)
}
