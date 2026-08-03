package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRewriteKofiScriptPointsAssetsAtProxy(t *testing.T) {
	body := []byte(fmt.Sprintf(
		`var a="%sfloating-chat-main.css"; var b="%sfloating-chat-wrapper.css"; var c="%s"; var d="https://ko-fi.com/x";`,
		kofiUpstreamBase, kofiUpstreamBase, kofiImageUpstream,
	))
	got := string(rewriteKofiScript(body))
	for _, want := range []string{
		"/api/support/kofi-asset?name=floating-chat-main.css",
		"/api/support/kofi-asset?name=floating-chat-wrapper.css",
		"/api/support/kofi-asset?name=logomarkLogo.png",
		"https://ko-fi.com/x", // payment origin stays direct
	} {
		if !strings.Contains(got, want) {
			t.Errorf("rewrite missing %q", want)
		}
	}
	if strings.Contains(got, "storage.ko-fi.com/cdn") {
		t.Errorf("rewritten script still references storage.ko-fi.com CDN paths")
	}
}

func TestKofiAssetHandlerRejectsUnknownNames(t *testing.T) {
	c := newCache("") // nil redis: cache disabled, handler must still 404 correctly
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/support/kofi-asset?name=../../etc/passwd", nil)
	kofiAssetHandler(c)(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestKofiScriptHandlerServesRewrittenScript(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`css = "MAINCSS"; logo = "LOGOPNG"; draw();`))
	}))
	defer upstream.Close()

	savedScript, savedRewrites := kofiScriptUpstream, kofiScriptRewrites
	defer func() { kofiScriptUpstream, kofiScriptRewrites = savedScript, savedRewrites }()
	kofiScriptUpstream = upstream.URL
	kofiScriptRewrites = []struct{ from, to string }{
		{"MAINCSS", "/api/support/kofi-asset?name=floating-chat-main.css"},
		{"LOGOPNG", "/api/support/kofi-asset?name=logomarkLogo.png"},
	}

	c := newCache("")
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/support/kofi.js", nil)
	kofiScriptHandler(c)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/javascript") {
		t.Errorf("content-type = %q", ct)
	}
	body := rec.Body.String()
	if strings.Contains(body, "MAINCSS") || strings.Contains(body, "LOGOPNG") {
		t.Errorf("proxy tokens not rewritten: %q", body)
	}
	if !strings.Contains(body, "/api/support/kofi-asset") {
		t.Errorf("rewritten proxy paths missing: %q", body)
	}
}

func TestKofiAssetHandlerServesAllowlistedAsset(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("body{clear:both}"))
	}))
	defer upstream.Close()

	// kofiUpstreamBase is a const; asset URLs are composed from it, so point
	// fetchUpstreamBytes at the stub by swapping httpClient transport instead.
	savedTransport := httpClient.Transport
	defer func() { httpClient.Transport = savedTransport }()
	httpClient.Transport = &urlRewriteTransport{target: upstream.URL}

	c := newCache("")
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/support/kofi-asset?name=floating-chat-main.css", nil)
	kofiAssetHandler(c)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/css") {
		t.Errorf("content-type = %q", rec.Header().Get("Content-Type"))
	}
	if rec.Body.String() != "body{clear:both}" {
		t.Errorf("body = %q", rec.Body.String())
	}
}

// urlRewriteTransport redirects every request at the stub server (scheme/host
// swap, path preserved), letting const-shaped upstreams be tested.
type urlRewriteTransport struct{ target string }

func (t *urlRewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req2 := req.Clone(req.Context())
	req2.URL.Scheme = "http"
	req2.URL.Host = strings.TrimPrefix(t.target, "http://")
	return http.DefaultTransport.RoundTrip(req2)
}
