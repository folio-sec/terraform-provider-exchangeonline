package exchange

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAnchorMailbox(t *testing.T) {
	require.Equal(t, "APP:SystemMailbox{bb558c35-97f1-4cb9-8ff7-d53741dc928c}@tenant", anchorMailbox("tenant"))
}
