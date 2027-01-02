package types_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/types"
)

func TestExchangeByteArray_UnmarshalJSON(t *testing.T) {
	var b types.ExchangeByteArray
	require.NoError(t, json.Unmarshal([]byte("[0, 255]"), &b))
	require.Equal(t, []byte{0, 255}, b.Data)

	for _, data := range []string{"[256]", "[-1]", "[1.5]"} {
		require.Error(t, json.Unmarshal([]byte(data), &types.ExchangeByteArray{}), data)
	}
}
