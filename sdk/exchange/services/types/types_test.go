package types_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/types"
)

func TestMultiFormatTime(t *testing.T) {
	for _, s := range []string{`"2026-11-06T02:06:03.0000000Z"`, `"2026-11-06T02:06:03.0000000+00:00"`, `"2026-11-06T02:06:03Z"`, `"2026-11-06T02:06:03.1234567"`, `"2026-11-06"`} {
		var v types.MultiFormatTime
		require.NoError(t, json.Unmarshal([]byte(s), &v), s)
		require.Equal(t, "2026-11-06", v.Time.Format("2006-01-02"), s)
	}
	var v types.MultiFormatTime
	require.Error(t, json.Unmarshal([]byte(`"yesterday"`), &v))
}

func TestExchangeByteArray(t *testing.T) {
	data, err := json.Marshal(types.ExchangeByteArray{Data: []byte{0, 255}})
	require.NoError(t, err)
	require.JSONEq(t, `{"@odata.type":"#Exchange.ByteArrayType","Data":[0,255]}`, string(data))

	var v types.ExchangeByteArray
	require.NoError(t, json.Unmarshal([]byte(`[0,255]`), &v))
	require.Equal(t, []byte{0, 255}, v.Data)
	for _, invalid := range []string{`"AP8="`, `[256]`, `[-1]`, `[1.5]`} {
		require.Error(t, json.Unmarshal([]byte(invalid), &v), invalid)
	}
}
