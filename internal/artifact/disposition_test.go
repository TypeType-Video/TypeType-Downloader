package artifact

import (
	"mime"
	"testing"
)

func TestDispositionKeepsTheRealNameAndAnASCIIFallback(t *testing.T) {
	for name, fallback := range map[string]string{
		"陰陽師.mp4":                         "download.mp4",
		"Spring_-_Blender_Open_Movie.mp4": "Spring_-_Blender_Open_Movie.mp4",
		"Café_déjà_vu.m4a":                "Caf_d_j_vu.m4a",
	} {
		header := Disposition(name)
		_, params, err := mime.ParseMediaType(header)
		if err != nil || params["filename"] != name {
			t.Fatalf("%q parsed as %v %v", header, params, err)
		}
		if want := `attachment; filename="` + fallback + `"`; header[:len(want)] != want {
			t.Fatalf("%q does not start with %q", header, want)
		}
	}
}
