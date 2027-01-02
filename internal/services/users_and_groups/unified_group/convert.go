package unified_group

import (
	"html"
	"regexp"
	"strconv"
	"strings"
)

const (
	mailTipPrefix = "<html>\r\n<body>\r\n"
	mailTipSuffix = "\r\n</body>\r\n</html>\r\n"
)

// mailTipText returns the text of a MailTip, which Exchange wraps in HTML.
func mailTipText(remote *string) string {
	if remote == nil {
		return ""
	}
	s, hasPrefix := strings.CutPrefix(*remote, mailTipPrefix)
	s, hasSuffix := strings.CutSuffix(s, mailTipSuffix)
	if !hasPrefix || !hasSuffix {
		return *remote
	}
	return html.UnescapeString(s)
}

var (
	sizePattern       = regexp.MustCompile(`^(?i)(?:unlimited|[0-9]+ ?(?:B|KB|MB|GB))$`)
	sizePartsPattern  = regexp.MustCompile(`^(?i)([0-9]+) ?(B|KB|MB|GB)$`)
	remoteSizePattern = regexp.MustCompile(`\(([0-9,]+) bytes\)$`)
)

const unlimited = "unlimited"

// sizeBytes parses a configured size. unlimited is represented by -1.
func sizeBytes(s string) (int64, bool) {
	if strings.EqualFold(s, unlimited) {
		return -1, true
	}
	parts := sizePartsPattern.FindStringSubmatch(s)
	if parts == nil {
		return 0, false
	}
	n, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, false
	}
	shift := map[string]uint{"B": 0, "KB": 10, "MB": 20, "GB": 30}[strings.ToUpper(parts[2])]
	if n > (1<<62)>>shift {
		return 0, false
	}
	return n << shift, true
}

// normalizeSize turns "36 MB (37,748,736 bytes)" into "36MB".
func normalizeSize(remote string) string {
	if strings.EqualFold(remote, unlimited) {
		return unlimited
	}
	match := remoteSizePattern.FindStringSubmatch(remote)
	if match == nil {
		return remote
	}
	n, err := strconv.ParseInt(strings.ReplaceAll(match[1], ",", ""), 10, 64)
	if err != nil {
		return remote
	}
	for _, unit := range []struct {
		name  string
		shift uint
	}{{"GB", 30}, {"MB", 20}, {"KB", 10}} {
		if n > 0 && n%(1<<unit.shift) == 0 {
			return strconv.FormatInt(n>>unit.shift, 10) + unit.name
		}
	}
	return strconv.FormatInt(n, 10) + "B"
}

func sameSize(a, b string) bool {
	x, okX := sizeBytes(a)
	y, okY := sizeBytes(b)
	return okX && okY && x == y
}

// hasHTMLEntity detects text that Exchange does not return as it was sent. It
// stores "&amp;" and "&" in the same way, so the two cannot be told apart.
func hasHTMLEntity(s string) bool {
	return html.UnescapeString(s) != s
}
