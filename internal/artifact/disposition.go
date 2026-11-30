package artifact

import (
	"net/url"
	"path/filepath"
	"strings"
	"unicode"
)

// Disposition names the attachment twice: an ASCII filename for clients that only read that one, and the real
// UTF-8 name in filename* for the others.
func Disposition(fileName string) string {
	ext := filepath.Ext(fileName)
	var ascii strings.Builder
	for _, r := range strings.TrimSuffix(fileName, ext) {
		if r < 0x80 && r != '"' && r != '\\' && r >= 0x20 && r != '_' {
			ascii.WriteRune(r)
		} else if ascii.Len() > 0 && !strings.HasSuffix(ascii.String(), "_") {
			ascii.WriteByte('_')
		}
	}
	base := strings.Trim(ascii.String(), "_")
	if !strings.ContainsFunc(base, func(r rune) bool { return r < 0x80 && (unicode.IsLetter(r) || unicode.IsDigit(r)) }) {
		base = "download"
	}
	return `attachment; filename="` + base + ext + `"; filename*=UTF-8''` + url.PathEscape(fileName)
}
