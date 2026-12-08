package job

import "testing"

func TestProgressWithoutTotalStillShowsTheBytes(t *testing.T) {
	var r Response
	applyProgress(&r, Progress{Stage: "download", DownloadedBytes: 4096})
	if r.DownloadedBytes == nil || *r.DownloadedBytes != 4096 || r.TotalBytes != nil || r.ProgressPercent != nil {
		t.Fatalf("got %+v", r)
	}
}

func TestProgressGivesPercentAndTimeLeft(t *testing.T) {
	var r Response
	applyProgress(&r, Progress{Stage: "download", DownloadedBytes: 30, TotalBytes: 100, SpeedBytesPerSecond: 20})
	if *r.ProgressPercent != 30 || *r.TotalBytes != 100 || *r.ETASeconds != 4 {
		t.Fatalf("got percent %d total %d eta %d", *r.ProgressPercent, *r.TotalBytes, *r.ETASeconds)
	}
}
