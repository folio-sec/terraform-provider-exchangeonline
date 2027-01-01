package users_and_groups_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
)

type mockTransport struct {
	status int
	body   string
	cmdlet string
}

func (m *mockTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	var body struct {
		CmdletInput struct{ CmdletName string }
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, err
	}
	m.cmdlet = body.CmdletInput.CmdletName
	return &http.Response{StatusCode: m.status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(m.body))}, nil
}

// TestManagers checks for every operation which cmdlet it runs, and how it
// handles a result, an empty result and an error.
func TestManagers(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		cmdlet string
		// needsResult means that an empty result is an error.
		needsResult bool
		call        func(c *command.Client) error
	}{
		{"Get-DistributionGroup", false, func(c *command.Client) error {
			_, err := users_and_groups.NewDistributionGroupManager(c).List(ctx)
			return err
		}},
		{"Get-DistributionGroup", true, func(c *command.Client) error {
			_, err := users_and_groups.NewDistributionGroupManager(c).Read(ctx, users_and_groups.DistributionGroupRequestReadParameters{})
			return err
		}},
		{"New-DistributionGroup", true, func(c *command.Client) error {
			_, err := users_and_groups.NewDistributionGroupManager(c).Create(ctx, users_and_groups.DistributionGroupRequestCreateParameters{})
			return err
		}},
		{"Set-DistributionGroup", false, func(c *command.Client) error {
			return users_and_groups.NewDistributionGroupManager(c).Update(ctx, users_and_groups.DistributionGroupRequestUpdateParameters{})
		}},
		{"Remove-DistributionGroup", false, func(c *command.Client) error {
			return users_and_groups.NewDistributionGroupManager(c).Delete(ctx, users_and_groups.DistributionGroupRequestDeleteParameters{})
		}},
		{"Get-DistributionGroupMember", false, func(c *command.Client) error {
			_, err := users_and_groups.NewDistributionGroupMemberManager(c).List(ctx, users_and_groups.DistributionGroupMemberRequestReadParameters{})
			return err
		}},
		{"Update-DistributionGroupMember", false, func(c *command.Client) error {
			return users_and_groups.NewDistributionGroupMemberManager(c).Update(ctx, users_and_groups.DistributionGroupMemberRequestUpdateParameters{})
		}},
		{"Add-DistributionGroupMember", false, func(c *command.Client) error {
			return users_and_groups.NewDistributionGroupMemberManager(c).Add(ctx, users_and_groups.DistributionGroupMemberRequestAddParameters{})
		}},
		{"Remove-DistributionGroupMember", false, func(c *command.Client) error {
			return users_and_groups.NewDistributionGroupMemberManager(c).Remove(ctx, users_and_groups.DistributionGroupMemberRequestRemoveParameters{})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.cmdlet, func(t *testing.T) {
			m := &mockTransport{}
			client, err := exchange.NewExchangeOnlineClientForTest(&http.Client{Transport: m})
			require.NoError(t, err)

			m.status, m.body = 200, `{"value":[{}]}`
			require.NoError(t, tt.call(client.CommandClient))
			require.Equal(t, tt.cmdlet, m.cmdlet)

			m.body = `{"value":[]}`
			if err := tt.call(client.CommandClient); tt.needsResult {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			m.status, m.body = 404, `{"error":{"message":"Error","details":[{"message":"|ManagementObjectNotFoundException|gone"}]}}`
			require.True(t, command.IsNotFound(tt.call(client.CommandClient)))
		})
	}
}
