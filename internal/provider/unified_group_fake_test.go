package provider

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/stretchr/testify/require"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange"
)

const testGroupID = "11111111-2222-3333-4444-555555555555"

// fakeExchange imitates the behavior that was measured against Exchange Online.
type fakeExchange struct {
	mu    sync.Mutex
	group map[string]any
	sets  []map[string]any
	// notFound and notReady are the number of calls that fail first.
	notFound, notReady int
	// resetAliasAfter resets the alias once, after that many reads following a change.
	resetAliasAfter int
	originalAlias   string
	// getStatus holds HTTP statuses for the next reads, 0 means success.
	getStatus []int
	// onSet runs after a change was applied.
	onSet func(group map[string]any)
	// warning is returned for every change.
	warning string
}

func newFakeExchange() *fakeExchange {
	f := &fakeExchange{originalAlias: "example", group: map[string]any{
		"ExternalDirectoryObjectId": testGroupID, "DisplayName": "Display name", "Notes": "", "AccessType": "Private",
		"Alias": "example", "PrimarySmtpAddress": "example@example.com", "EmailAddresses": []string{"SMTP:example@example.com"},
		"AlwaysSubscribeMembersToCalendarEvents": false, "AutoSubscribeNewMembers": false, "CalendarMemberReadOnly": false,
		"ConnectorsEnabled": true, "HiddenFromAddressListsEnabled": false, "HiddenFromExchangeClientsEnabled": false,
		"RequireSenderAuthenticationEnabled": true, "SubscriptionEnabled": true, "WelcomeMessageEnabled": true,
		"MailTip": nil, "MaxSendSize": "35 MB (36,700,160 bytes)", "MaxReceiveSize": "36 MB (37,748,736 bytes)",
		"WhenCreatedUTC": "2020-01-01T00:00:00.0000000Z",
	}}
	for i := 1; i <= customAttributeCount; i++ {
		f.group[fmt.Sprintf("CustomAttribute%d", i)] = ""
	}
	return f
}

func (f *fakeExchange) RoundTrip(r *http.Request) (*http.Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	var body struct {
		CmdletInput struct {
			CmdletName string
			Parameters map[string]any
		}
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, err
	}
	status, response := f.handle(body.CmdletInput.CmdletName, body.CmdletInput.Parameters)
	data, err := json.Marshal(response)
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(string(data))), Request: r}, nil
}

func cmdletError(exception, message string) map[string]any {
	return map[string]any{"error": map[string]any{"message": "Error executing cmdlet", "details": []any{map[string]any{"message": "|" + exception + "|" + message}}}}
}

func (f *fakeExchange) handle(cmdlet string, p map[string]any) (int, map[string]any) {
	identity := p["Identity"]
	if f.notFound > 0 || f.group == nil || (identity != testGroupID && !strings.EqualFold(fmt.Sprint(identity), fmt.Sprint(f.group["Alias"])) && identity != f.group["PrimarySmtpAddress"] && identity != f.group["DisplayName"]) {
		f.notFound--
		return 404, cmdletError("Microsoft.Exchange.Configuration.Tasks.ManagementObjectNotFoundException", "couldn't be found")
	}

	switch cmdlet {
	case "Get-UnifiedGroup":
		if len(f.getStatus) > 0 {
			status := f.getStatus[0]
			f.getStatus = f.getStatus[1:]
			if status == 404 {
				return status, cmdletError("Microsoft.Exchange.Configuration.Tasks.ManagementObjectNotFoundException", "couldn't be found")
			}
			if status != 0 {
				return status, map[string]any{}
			}
		}
		if f.resetAliasAfter > 0 && f.group["Alias"] != f.originalAlias {
			if f.resetAliasAfter--; f.resetAliasAfter == 0 {
				f.group["Alias"] = f.originalAlias
			}
		}
		return 200, map[string]any{"value": []any{f.group}}
	case "Set-UnifiedGroup":
		if f.notReady > 0 {
			f.notReady--
			return 500, cmdletError("Microsoft.Exchange.Configuration.Tasks.TaskException", "We failed to update the unified group. Please try again later.")
		}
		f.sets = append(f.sets, p)
		if v, ok := p["HiddenFromExchangeClientsEnabled"]; ok && v != f.group["HiddenFromExchangeClientsEnabled"] {
			f.group["HiddenFromAddressListsEnabled"] = v
		}
		for name, value := range p {
			switch name {
			case "Identity":
			case "UnifiedGroupWelcomeMessageEnabled":
				f.group["WelcomeMessageEnabled"] = value
			case "MailTip":
				f.group[name] = nil
				if value != "" {
					f.group[name] = "<html>\r\n<body>\r\n" + html.EscapeString(html.UnescapeString(value.(string))) + "\r\n</body>\r\n</html>\r\n"
				}
			case "MaxSendSize", "MaxReceiveSize":
				// Real notations, so that the fake does not depend on the conversion under test.
				size, ok := map[string]string{
					"Unlimited": "Unlimited",
					"10240 KB":  "10 MB (10,485,760 bytes)",
					"1 GB":      "1 GB (1,073,741,824 bytes)",
				}[value.(string)]
				if !ok {
					return 400, cmdletError("ParameterBindingException", "the fake does not know this size")
				}
				f.group[name] = size
			case "PrimarySmtpAddress":
				f.group[name] = strings.ToLower(value.(string))
			default:
				f.group[name] = value
			}
		}
		if f.onSet != nil {
			f.onSet(f.group)
		}
		warnings := []string{}
		if f.warning != "" {
			warnings = append(warnings, f.warning)
		}
		return 200, map[string]any{"value": []any{}, "@adminapi.warnings": warnings}
	}
	return 400, map[string]any{}
}

func (f *fakeExchange) change(name string, value any) func() {
	return func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.group[name] = value
	}
}

func (f *fakeExchange) lastSet(t *testing.T) map[string]any {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	require.NotEmpty(t, f.sets)
	return f.sets[len(f.sets)-1]
}

var testTiming = timing{pollInterval: 5 * time.Millisecond, aliasSettlePeriod: 300 * time.Millisecond, dataSourceWait: time.Second}

func (f *fakeExchange) factories(t *testing.T) map[string]func() (tfprotov6.ProviderServer, error) {
	t.Helper()
	return f.factoriesWithTiming(t, testTiming)
}

func (f *fakeExchange) factoriesWithTiming(t *testing.T, timing timing) map[string]func() (tfprotov6.ProviderServer, error) {
	t.Helper()
	client, err := exchange.NewExchangeOnlineClientForTest(&http.Client{Transport: f})
	require.NoError(t, err)
	return map[string]func() (tfprotov6.ProviderServer, error){
		"exchangeonline": providerserver.NewProtocol6WithError(&exchangeOnlineProvider{version: "test", data: &providerData{client: client, timing: timing}}),
	}
}
