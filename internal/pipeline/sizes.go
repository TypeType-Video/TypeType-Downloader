package pipeline

import (
	"context"
	"log/slog"

	"typetype-downloader-go/internal/downloader"
)

// knowSize asks the source for a size the stream did not give, so the track still gets the parallel range download
// and a real progress instead of a single ffmpeg connection.
func (r *Runner) knowSize(ctx context.Context, rawURL string, size *int64) bool {
	if *size > 0 {
		return true
	}
	probed, err := downloader.ProbeSize(ctx, r.http, rawURL, r.cfg.RangeMode)
	if err != nil {
		slog.Info("size probe failed, falling back to ffmpeg", "error", err)
		return false
	}
	*size = probed
	return true
}
