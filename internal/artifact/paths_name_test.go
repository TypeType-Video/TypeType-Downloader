package artifact

import (
	"mime"
	"strings"
	"testing"
)

func TestSafeNameKeepsEveryAlphabet(t *testing.T) {
	cases := map[string]string{
		"Spring - Blender Open Movie": "Spring_-_Blender_Open_Movie",
		"最美丽的10首极简柔板钢琴曲 | 深度专注的宁静音乐":  "最美丽的10首极简柔板钢琴曲_深度专注的宁静音乐",
		"新・豪血寺一族 -煩悩解放 - レッツゴー！陰陽師":   "新_豪血寺一族_-煩悩解放_-_レッツゴー_陰陽師",
		"../../etc/passwd": "etc_passwd",
		"Café déjà vu":     "Café_déjà_vu",
	}
	for in, want := range cases {
		if got := SafeName(in); got != want {
			t.Errorf("SafeName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSafeNameStaysShort(t *testing.T) {
	got := SafeName(strings.Repeat("音", 200))
	if len(got) > maxNameBytes || got == "" {
		t.Fatalf("len %d", len(got))
	}
}

func TestUnicodeNameSurvivesTheHeader(t *testing.T) {
	header := mime.FormatMediaType("attachment", map[string]string{"filename": "陰陽師.mp4"})
	_, params, err := mime.ParseMediaType(header)
	if err != nil || params["filename"] != "陰陽師.mp4" {
		t.Fatalf("%q -> %v %v", header, params, err)
	}
}
