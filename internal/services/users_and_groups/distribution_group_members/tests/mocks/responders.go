package mocks

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/jarcoal/httpmock"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/mocks"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange"
)

const invokeCommandURL = exchange.TestInvokeCommandURL

var mockState struct {
	sync.Mutex
	// members maps distribution group identity to a list of member objects
	members map[string][]map[string]any
}

func init() {
	mockState.members = make(map[string][]map[string]any)
	mocks.GlobalRegistry.Register("distribution_group_members", &DistributionGroupMembersMock{})
}

// DistributionGroupMembersMock implements mocks.MockRegistrar for distribution group members operations.
type DistributionGroupMembersMock struct{}

var _ mocks.MockRegistrar = (*DistributionGroupMembersMock)(nil)

type cmdletRequest struct {
	CmdletInput struct {
		CmdletName string         `json:"CmdletName"`
		Parameters map[string]any `json:"Parameters"`
	} `json:"CmdletInput"`
}

func (m *DistributionGroupMembersMock) RegisterMocks() {
	mockState.Lock()
	mockState.members = make(map[string][]map[string]any)
	mockState.Unlock()

	httpmock.RegisterResponder("POST", invokeCommandURL,
		func(req *http.Request) (*http.Response, error) {
			var body cmdletRequest
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				return httpmock.NewStringResponse(400, `{"error":"invalid request body"}`), err
			}

			switch body.CmdletInput.CmdletName {
			case "Get-DistributionGroupMember":
				return handleList(body.CmdletInput.Parameters)
			case "Update-DistributionGroupMember":
				return handleUpdate(body.CmdletInput.Parameters)
			case "Add-DistributionGroupMember":
				return handleAdd(body.CmdletInput.Parameters)
			case "Remove-DistributionGroupMember":
				return handleRemove(body.CmdletInput.Parameters)
			default:
				return httpmock.NewStringResponse(400,
					fmt.Sprintf(`{"error":"unknown cmdlet: %s"}`, body.CmdletInput.CmdletName)), nil
			}
		},
	)
}

func handleList(params map[string]any) (*http.Response, error) {
	identity, _ := params["Identity"].(string)

	mockState.Lock()
	defer mockState.Unlock()

	members, ok := mockState.members[identity]
	if !ok {
		members = []map[string]any{}
	}

	var values []any
	for _, m := range members {
		values = append(values, m)
	}
	if values == nil {
		values = []any{}
	}

	return httpmock.NewJsonResponse(200, map[string]any{"value": values})
}

func handleUpdate(params map[string]any) (*http.Response, error) {
	identity, _ := params["Identity"].(string)

	mockState.Lock()
	defer mockState.Unlock()

	membersRaw, ok := params["Members"]
	var newMembers []map[string]any

	if ok {
		switch v := membersRaw.(type) {
		case []any:
			for _, memberVal := range v {
				memberStr, ok := memberVal.(string)
				if !ok {
					continue
				}
				newMembers = append(newMembers, makeMemberEntry(memberStr))
			}
		case []string:
			for _, memberStr := range v {
				newMembers = append(newMembers, makeMemberEntry(memberStr))
			}
		}
	}

	if newMembers == nil {
		newMembers = []map[string]any{}
	}

	mockState.members[identity] = newMembers

	return httpmock.NewStringResponse(200, `{}`), nil
}

func handleAdd(params map[string]any) (*http.Response, error) {
	identity, _ := params["Identity"].(string)
	member, _ := params["Member"].(string)

	mockState.Lock()
	defer mockState.Unlock()

	members := mockState.members[identity]
	members = append(members, makeMemberEntry(member))
	mockState.members[identity] = members

	return httpmock.NewStringResponse(200, `{}`), nil
}

func handleRemove(params map[string]any) (*http.Response, error) {
	identity, _ := params["Identity"].(string)
	member, _ := params["Member"].(string)

	mockState.Lock()
	defer mockState.Unlock()

	members := mockState.members[identity]
	var filtered []map[string]any
	for _, m := range members {
		if m["PrimarySmtpAddress"] != member {
			filtered = append(filtered, m)
		}
	}
	if filtered == nil {
		filtered = []map[string]any{}
	}
	mockState.members[identity] = filtered

	return httpmock.NewStringResponse(200, `{}`), nil
}

func makeMemberEntry(email string) map[string]any {
	return map[string]any{
		"Name":               email,
		"Alias":              email,
		"DisplayName":        email,
		"PrimarySmtpAddress": email,
		"RecipientType":      "UserMailbox",
		"Identity":           email,
		"Guid":               fmt.Sprintf("mock-guid-%s", email),
	}
}

func (m *DistributionGroupMembersMock) RegisterErrorMocks() {
	mockState.Lock()
	mockState.members = make(map[string][]map[string]any)
	mockState.Unlock()

	httpmock.RegisterResponder("POST", invokeCommandURL,
		func(req *http.Request) (*http.Response, error) {
			var body cmdletRequest
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				return httpmock.NewStringResponse(400, `{"error":"invalid request body"}`), err
			}

			switch body.CmdletInput.CmdletName {
			case "Update-DistributionGroupMember":
				return httpmock.NewStringResponse(400,
					`{"error":{"code":"BadRequest","message":"Invalid Operation"}}`), nil
			case "Get-DistributionGroupMember":
				return httpmock.NewStringResponse(200, `{"value":[]}`), nil
			default:
				return httpmock.NewStringResponse(400,
					fmt.Sprintf(`{"error":"error mock: cmdlet %s"}`, body.CmdletInput.CmdletName)), nil
			}
		},
	)
}

func (m *DistributionGroupMembersMock) CleanupMockState() {
	mockState.Lock()
	defer mockState.Unlock()
	for id := range mockState.members {
		delete(mockState.members, id)
	}
}
