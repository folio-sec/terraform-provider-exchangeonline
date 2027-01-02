package providerdata

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/stretchr/testify/require"
)

func TestFrom(t *testing.T) {
	var diags diag.Diagnostics
	require.Nil(t, From(nil, &diags))
	require.False(t, diags.HasError())
	data := &Data{}
	require.Same(t, data, From(data, &diags))
	require.False(t, diags.HasError())
	require.Nil(t, From("wrong", &diags))
	require.True(t, diags.HasError())
}
