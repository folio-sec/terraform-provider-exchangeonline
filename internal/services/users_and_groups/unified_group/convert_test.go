package unified_group

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMailTipText(t *testing.T) {
	// The literal is a real response.
	wrapped := "<html>\r\n<body>\r\n1 &lt; 2 &amp; &quot;q&quot; 日本語\r\n</body>\r\n</html>\r\n"
	require.Equal(t, `1 < 2 & "q" 日本語`, mailTipText(&wrapped))
	require.Equal(t, "", mailTipText(nil))
	for _, other := range []string{"<html><b>custom</b></html>", "<html>\r\n<body>\r\na &amp; b", "a &amp; b\r\n</body>\r\n</html>\r\n"} {
		require.Equal(t, other, mailTipText(&other))
	}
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
	require.Equal(t, "1GB", normalizeSize("1 GB (1,073,741,824 bytes)"))
	require.Equal(t, "1500B", normalizeSize("1.465 KB (1,500 bytes)"))
	require.Equal(t, "0B", normalizeSize("0 B (0 bytes)"))
	require.Equal(t, "unlimited", normalizeSize("Unlimited"))
	require.True(t, sameSize("10 MB", "10240KB"))
	require.True(t, sameSize("Unlimited", "unlimited"))
	require.False(t, sameSize("10MB", "11MB"))
	require.False(t, sameSize("x", "x"))
	require.False(t, sameSize("99999999999 GB", "99999999999 GB"), "sizes that overflow are not valid")
	require.False(t, sameSize("99999999999999999999 B", "99999999999999999999 B"))
}

func TestHasHTMLEntity(t *testing.T) {
	for _, s := range []string{"R&amp;D", "&lt;", "&#65;", "&nbsp;", "a &copy b"} {
		require.True(t, hasHTMLEntity(s), s)
	}
	for _, s := range []string{"", "R&D", "a & b", "1 < 2", "http://example.com/?a=1&b=2"} {
		require.False(t, hasHTMLEntity(s), s)
	}
}
