package pipeline

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"typetype-downloader-go/internal/config"
)

func TestKnowSizeProbesAMissingSize(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Range", "bytes 0-0/78668163")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write([]byte{0})
	}))
	defer server.Close()
	r := &Runner{cfg: config.Config{RangeMode: "query"}, http: server.Client()}
	size := int64(0)
	if !r.knowSize(t.Context(), server.URL+"/media/m1_video", &size) || size != 78668163 {
		t.Fatalf("size = %d", size)
	}
}

func TestKnowSizeFallsBackWhenTheSourceHidesIt(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()
	r := &Runner{cfg: config.Config{RangeMode: "query"}, http: server.Client()}
	size := int64(0)
	if r.knowSize(t.Context(), server.URL+"/media/m1_video", &size) || size != 0 {
		t.Fatalf("size = %d", size)
	}
}
