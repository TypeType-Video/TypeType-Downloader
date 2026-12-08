package pipeline

import (
	"testing"

	"typetype-downloader-go/internal/selector"
	"typetype-downloader-go/internal/typetype"
)

func TestUsesRemoteMuxForHLSSelection(t *testing.T) {
	selection := &selector.Selection{
		Video: typetype.VideoStreamItem{URL: "https://media.example/video.M3U8?token=value"},
		Audio: typetype.AudioStreamItem{URL: "https://media.example/audio.m4a"},
	}
	if !usesRemoteMux(selection) {
		t.Fatal("expected HLS selection to use remote mux")
	}
}

func TestUsesRemoteMuxForAnExtensionlessHLSDelivery(t *testing.T) {
	selection := &selector.Selection{
		Video: typetype.VideoStreamItem{URL: "http://server:8080/media/m1_video", DeliveryMethod: "hls"},
		Audio: typetype.AudioStreamItem{URL: "http://server:8080/media/m1_audio", DeliveryMethod: "progressive"},
	}
	if !usesRemoteMux(selection) {
		t.Fatal("expected an HLS delivery to use remote mux")
	}
}

func TestUsesRemoteMuxSkipsProgressiveSelection(t *testing.T) {
	selection := &selector.Selection{
		Video: typetype.VideoStreamItem{URL: "https://media.example/video.mp4"},
		Audio: typetype.AudioStreamItem{URL: "https://media.example/audio.m4a"},
	}
	if usesRemoteMux(selection) {
		t.Fatal("expected progressive selection to skip remote mux")
	}
}

func TestMediaPathStripsFragment(t *testing.T) {
	got, err := mediaPath("https://delivery.domand.nicovideo.jp/video.m3u8#cookie=domand_bid%3Dabc")
	if err != nil {
		t.Fatal(err)
	}
	if want := "https://delivery.domand.nicovideo.jp/video.m3u8"; got != want {
		t.Fatalf("mediaPath() = %q, want %q", got, want)
	}
}

func TestNicoSourceSeesEveryNicoNicoLink(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://www.nicovideo.jp/watch/sm9":          true,
		"https://nico.ms/sm9":                         true,
		"https://www.bilibili.com/video/BV1DMZFBFEx7": false,
		"https://www.youtube.com/watch?v=WhWc3b3KhnY": false,
	} {
		if got := nicoSource(raw); got != want {
			t.Errorf("nicoSource(%q) = %v", raw, got)
		}
	}
}
