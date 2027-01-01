package users_and_groups_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
)

type recorder struct {
	response string
	bodies   []string
}

func (r *recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	data, err := io.ReadAll(req.Body)
	r.bodies = append(r.bodies, strings.TrimSpace(string(data)))
	return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(r.response))}, err
}

func TestUnifiedGroup(t *testing.T) {
	r := &recorder{}
	client, err := exchange.NewExchangeOnlineClientForTest(&http.Client{Transport: r})
	require.NoError(t, err)
	groups, ctx := client.UnifiedGroup, context.Background()

	// An empty identity would return all groups.
	_, err = groups.Get(ctx, " ")
	require.ErrorContains(t, err, "must not be empty")
	require.Empty(t, r.bodies)

	r.response = `{"value":[{"Alias":"a","MailTip":null,"WhenCreatedUTC":"2026-01-23T15:25:36.0000000Z"}]}`
	group, err := groups.Get(ctx, "id")
	require.NoError(t, err)
	require.Equal(t, "a", group.Alias)
	require.Nil(t, group.MailTip)
	require.Equal(t, 2026, group.WhenCreatedUTC.Year())
	require.JSONEq(t, `{"CmdletInput":{"CmdletName":"Get-UnifiedGroup","Parameters":{"Identity":"id","IncludeAllProperties":true}}}`, r.bodies[0])

	for _, response := range []string{`{"value":[]}`, `{"value":[{},{}]}`} {
		r.response = response
		_, err = groups.Get(ctx, "id")
		require.ErrorContains(t, err, "exactly one group")
	}

	// Unset parameters must be omitted, because null changes the value. Empty and false values must be sent.
	r.response, r.bodies = `{"value":[],"@adminapi.warnings":["w"]}`, nil
	empty, no := "", false
	warnings, err := groups.Update(ctx, users_and_groups.UnifiedGroupRequestUpdateParameters{Identity: "id", MailTip: &empty, ConnectorsEnabled: &no})
	require.NoError(t, err)
	require.Equal(t, []string{"w"}, warnings)
	require.JSONEq(t, `{"CmdletInput":{"CmdletName":"Set-UnifiedGroup","Parameters":{"Identity":"id","MailTip":"","ConnectorsEnabled":false}}}`, r.bodies[0])
}
