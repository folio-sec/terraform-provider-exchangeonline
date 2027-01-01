package provider

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMailTipText(t *testing.T) {
	wrapped := mailTipPrefix + `1 &lt; 2 &amp; &quot;q&quot; 日本語` + mailTipSuffix
	require.Equal(t, `1 < 2 & "q" 日本語`, mailTipText(&wrapped))
	require.Equal(t, "", mailTipText(nil))
	other := "<html><b>custom</b></html>"
	require.Equal(t, other, mailTipText(&other))
}

func TestMailTipMarkup(t *testing.T) {
	for _, s := range []string{"a <b>", "</p>", "a\nb", " a", "a "} {
		require.True(t, mailTipMarkup.MatchString(s), s)
	}
	for _, s := range []string{"", "1 < 2", "a & b", "http://example.com/?a=1&b=2"} {
		require.False(t, mailTipMarkup.MatchString(s), s)
	}
}

func TestSizes(t *testing.T) {
	require.Equal(t, "36MB", normalizeSize("36 MB (37,748,736 bytes)"))
	require.Equal(t, "1500B", normalizeSize("1.465 KB (1,500 bytes)"))
	require.Equal(t, "0B", normalizeSize("0 B (0 bytes)"))
	require.Equal(t, "unlimited", normalizeSize("Unlimited"))
	require.True(t, sameSize("10 MB", "10240KB"))
	require.True(t, sameSize("Unlimited", "unlimited"))
	require.False(t, sameSize("10MB", "11MB"))
	require.False(t, sameSize("x", "x"))
}
