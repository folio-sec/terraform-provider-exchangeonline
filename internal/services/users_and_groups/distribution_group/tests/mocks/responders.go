package mocks

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/jarcoal/httpmock"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/mocks"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange"
)

const invokeCommandURL = exchange.TestInvokeCommandURL

var mockState struct {
	sync.Mutex
	distributionGroups map[string]map[string]any
}

func init() {
	mockState.distributionGroups = make(map[string]map[string]any)
	mocks.GlobalRegistry.Register("distribution_group", &DistributionGroupMock{})
}

// DistributionGroupMock implements mocks.MockRegistrar for distribution group operations.
type DistributionGroupMock struct{}

var _ mocks.MockRegistrar = (*DistributionGroupMock)(nil)

type cmdletRequest struct {
	CmdletInput struct {
		CmdletName string         `json:"CmdletName"`
		Parameters map[string]any `json:"Parameters"`
	} `json:"CmdletInput"`
}

func (m *DistributionGroupMock) RegisterMocks() {
	mockState.Lock()
	mockState.distributionGroups = make(map[string]map[string]any)
	mockState.Unlock()

	httpmock.RegisterResponder("POST", invokeCommandURL,
		func(req *http.Request) (*http.Response, error) {
			var body cmdletRequest
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				return httpmock.NewStringResponse(400, `{"error":"invalid request body"}`), err
			}

			switch body.CmdletInput.CmdletName {
			case "New-DistributionGroup":
				return handleCreate(body.CmdletInput.Parameters)
			case "Get-DistributionGroup":
				return handleRead(body.CmdletInput.Parameters)
			case "Set-DistributionGroup":
				return handleUpdate(body.CmdletInput.Parameters)
			case "Remove-DistributionGroup":
				return handleDelete(body.CmdletInput.Parameters)
			default:
				return httpmock.NewStringResponse(400,
					fmt.Sprintf(`{"error":"unknown cmdlet: %s"}`, body.CmdletInput.CmdletName)), nil
			}
		},
	)
}

func handleCreate(params map[string]any) (*http.Response, error) {
	responseObj, err := loadFixture("../responses/validate_create/create_response.json")
	if err != nil {
		return httpmock.NewStringResponse(500, fmt.Sprintf(`{"error":"%s"}`, err.Error())), nil
	}

	values, ok := responseObj["value"].([]any)
	if !ok || len(values) == 0 {
		return httpmock.NewStringResponse(500, `{"error":"invalid fixture format"}`), nil
	}

	entry, ok := values[0].(map[string]any)
	if !ok {
		return httpmock.NewStringResponse(500, `{"error":"invalid fixture entry"}`), nil
	}

	if name, ok := params["Name"].(string); ok {
		entry["Name"] = name
		entry["Identity"] = name
		entry["Id"] = name
	}
	if displayName, ok := params["DisplayName"].(string); ok {
		entry["DisplayName"] = displayName
	}
	if alias, ok := params["Alias"].(string); ok {
		entry["Alias"] = alias
	}
	if dgType, ok := params["Type"].(string); ok {
		if dgType == "Security" {
			entry["RecipientType"] = "MailUniversalSecurityGroup"
			entry["RecipientTypeDetails"] = "MailUniversalSecurityGroup"
			entry["GroupType"] = "Universal, SecurityEnabled"
		} else {
			entry["RecipientType"] = "MailUniversalDistributionGroup"
			entry["RecipientTypeDetails"] = "MailUniversalDistributionGroup"
			entry["GroupType"] = "Universal"
		}
	}

	guid, _ := entry["Guid"].(string)

	mockState.Lock()
	mockState.distributionGroups[guid] = entry
	mockState.Unlock()

	return httpmock.NewJsonResponse(200, responseObj)
}

func handleRead(params map[string]any) (*http.Response, error) {
	identity, _ := params["Identity"].(string)

	mockState.Lock()
	defer mockState.Unlock()

	if identity == "" {
		var allGroups []any
		for _, group := range mockState.distributionGroups {
			allGroups = append(allGroups, group)
		}
		return httpmock.NewJsonResponse(200, map[string]any{"value": allGroups})
	}

	for _, group := range mockState.distributionGroups {
		if group["Guid"] == identity || group["Name"] == identity || group["ExchangeObjectId"] == identity {
			return httpmock.NewJsonResponse(200, map[string]any{"value": []any{group}})
		}
	}

	return httpmock.NewStringResponse(200, `{"value":[]}`), nil
}

func handleUpdate(params map[string]any) (*http.Response, error) {
	identity, _ := params["Identity"].(string)

	mockState.Lock()
	defer mockState.Unlock()

	for id, group := range mockState.distributionGroups {
		if group["Guid"] == identity || group["Name"] == identity || group["ExchangeObjectId"] == identity {
			if name, ok := params["Name"].(string); ok {
				group["Name"] = name
				group["Identity"] = name
				group["Id"] = name
			}
			if displayName, ok := params["DisplayName"].(string); ok {
				group["DisplayName"] = displayName
			}
			if alias, ok := params["Alias"].(string); ok {
				group["Alias"] = alias
			}
			if notes, ok := params["Notes"].(string); ok {
				group["Description"] = []any{notes}
			}
			if hiddenFromAL, ok := params["HiddenFromAddressListsEnabled"].(bool); ok {
				group["HiddenFromAddressListsEnabled"] = hiddenFromAL
			}
			if moderationEnabled, ok := params["ModerationEnabled"].(bool); ok {
				group["ModerationEnabled"] = moderationEnabled
			}
			if rsa, ok := params["RequireSenderAuthenticationEnabled"].(bool); ok {
				group["RequireSenderAuthenticationEnabled"] = rsa
			}
			if mjr, ok := params["MemberJoinRestriction"].(string); ok {
				group["MemberJoinRestriction"] = mjr
			}
			if mdr, ok := params["MemberDepartRestriction"].(string); ok {
				group["MemberDepartRestriction"] = mdr
			}
			if smn, ok := params["SendModerationNotifications"].(string); ok {
				group["SendModerationNotifications"] = smn
			}
			if bccBlocked, ok := params["BccBlocked"].(bool); ok {
				group["BccBlocked"] = bccBlocked
			}
			if bypassNested, ok := params["BypassNestedModerationEnabled"].(bool); ok {
				group["BypassNestedModerationEnabled"] = bypassNested
			}
			if primarySmtp, ok := params["PrimarySmtpAddress"].(string); ok {
				group["PrimarySmtpAddress"] = primarySmtp
			}

			mockState.distributionGroups[id] = group
			return httpmock.NewStringResponse(200, `{}`), nil
		}
	}

	return httpmock.NewStringResponse(404, `{"error":"distribution group not found"}`), nil
}

func handleDelete(params map[string]any) (*http.Response, error) {
	identity, _ := params["Identity"].(string)

	mockState.Lock()
	defer mockState.Unlock()

	for id, group := range mockState.distributionGroups {
		if group["Guid"] == identity || group["Name"] == identity || group["ExchangeObjectId"] == identity {
			delete(mockState.distributionGroups, id)
			return httpmock.NewStringResponse(200, `{}`), nil
		}
	}

	return httpmock.NewStringResponse(404, `{"error":"distribution group not found"}`), nil
}

func (m *DistributionGroupMock) RegisterErrorMocks() {
	mockState.Lock()
	mockState.distributionGroups = make(map[string]map[string]any)
	mockState.Unlock()

	httpmock.RegisterResponder("POST", invokeCommandURL,
		func(req *http.Request) (*http.Response, error) {
			var body cmdletRequest
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				return httpmock.NewStringResponse(400, `{"error":"invalid request body"}`), err
			}

			switch body.CmdletInput.CmdletName {
			case "New-DistributionGroup":
				errResp, err := loadFixture("../responses/validate_create/create_error_response.json")
				if err != nil {
					return httpmock.NewStringResponse(400,
						`{"error":{"code":"BadRequest","message":"Invalid Operation"}}`), err
				}
				return httpmock.NewJsonResponse(400, errResp)
			case "Get-DistributionGroup":
				return httpmock.NewStringResponse(200, `{"value":[]}`), nil
			default:
				return httpmock.NewStringResponse(400,
					fmt.Sprintf(`{"error":"error mock: cmdlet %s"}`, body.CmdletInput.CmdletName)), nil
			}
		},
	)
}

func (m *DistributionGroupMock) CleanupMockState() {
	mockState.Lock()
	defer mockState.Unlock()
	for id := range mockState.distributionGroups {
		delete(mockState.distributionGroups, id)
	}
}

func loadFixture(relativePath string) (map[string]any, error) {
	_, callerFile, _, ok := runtime.Caller(1)
	if !ok {
		return nil, fmt.Errorf("failed to get caller information")
	}

	callerDir := filepath.Dir(callerFile)
	fullPath := filepath.Join(callerDir, relativePath)

	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read fixture: %s: %w", fullPath, err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal fixture: %w", err)
	}

	return result, nil
}
