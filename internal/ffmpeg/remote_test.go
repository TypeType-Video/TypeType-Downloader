package ffmpeg

import (
	"slices"
	"testing"
)

func TestRemoteInputAddsBiliBiliReferer(t *testing.T) {
	args := remoteInput(Input{URL: "https://upos-hz-mirrorakam.akamaized.net/video.m4s"})
	if !slices.Contains(args, "Referer: https://www.bilibili.com\r\n") {
		t.Fatalf("args = %v", args)
	}
}

func TestRemoteInputLeavesNicoHeadersGeneric(t *testing.T) {
	args := remoteInput(Input{URL: "http://server:8080/proxy/nicovideo?url=video.m3u8"})
	if slices.Contains(args, "-headers") {
		t.Fatalf("args = %v", args)
	}
	if !slices.Contains(args, "-allowed_segment_extensions") || !slices.Contains(args, "ALL") {
		t.Fatalf("args = %v", args)
	}
}

func TestRemoteAudioMapsOnlyAudio(t *testing.T) {
	args := remoteAudioArgs(Input{URL: "https://example.com/audio.m4s"}, "output.m4a")
	if !slices.Contains(args, "0:a:0") || !slices.Contains(args, "-vn") {
		t.Fatalf("args = %v", args)
	}
}

func TestRemoteInputAcceptsExtensionlessHLS(t *testing.T) {
	args := remoteInput(Input{URL: "http://server:8080/media/m1_audio", HLS: true})
	if !slices.Contains(args, "-extension_picky") || !slices.Contains(args, "ALL") {
		t.Fatalf("args = %v", args)
	}
	if slices.Contains(remoteInput(Input{URL: "http://server:8080/media/m1_audio"}), "-extension_picky") {
		t.Fatal("a progressive input must not get HLS options")
	}
}
