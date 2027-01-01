package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

const cookieScript = "https://cdn.cookielaw.org/scripttemplates/otSDKStub.js"

func gzipped(s string) []byte {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	w.Write([]byte(s))
	w.Close()
	return b.Bytes()
}

func response(contentType, encoding string, body []byte) *http.Response {
	h := http.Header{}
	h.Set("Content-Type", contentType)
	h.Set("Content-Security-Policy", "default-src 'self'")
	h.Set("X-Frame-Options", "DENY")
	if encoding != "" {
		h.Set("Content-Encoding", encoding)
	}
	return &http.Response{Header: h, Body: io.NopCloser(bytes.NewReader(body))}
}

func TestPatchResponse(t *testing.T) {
	const page = `<html><body><script src="` + cookieScript + `"></script></body></html>`
	for name, resp := range map[string]*http.Response{
		"plain": response("text/html; charset=utf-8", "", []byte(page)),
		"gzip":  response("text/html", "gzip", gzipped(page)),
	} {
		if err := patchResponse(resp); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		body, _ := io.ReadAll(resp.Body)
		want := `<html><body><script src="data:text/javascript,"></script>` + patch + `</body></html>`
		if string(body) != want {
			t.Errorf("%s: unexpected body %.200q", name, body)
		}
		for _, h := range []string{"Content-Security-Policy", "X-Frame-Options", "Content-Encoding"} {
			if v := resp.Header.Get(h); v != "" {
				t.Errorf("%s: %s is still %q", name, h, v)
			}
		}
		if got := resp.Header.Get("Content-Length"); got != strconv.Itoa(len(body)) || resp.ContentLength != int64(len(body)) {
			t.Errorf("%s: length %s and %d, want %d", name, got, resp.ContentLength, len(body))
		}
	}
}

func TestPatchResponseLeavesOtherContentAlone(t *testing.T) {
	const js = `load("` + cookieScript + `") // </body>`
	resp := response("application/javascript", "", []byte(js))
	if err := patchResponse(resp); err != nil {
		t.Fatal(err)
	}
	if body, _ := io.ReadAll(resp.Body); string(body) != js {
		t.Errorf("body changed to %q", body)
	}
	if resp.Header.Get("Content-Security-Policy") == "" {
		t.Error("headers were stripped from a response we did not patch")
	}
}

func TestPatchResponseBadGzip(t *testing.T) {
	if patchResponse(response("text/html", "gzip", []byte("not gzip"))) == nil {
		t.Error("no error for a corrupt body")
	}
}

func TestProxyRequest(t *testing.T) {
	var got *http.Request
	useFakeKnot(t, func(w http.ResponseWriter, r *http.Request) {
		got = r
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, "<body>knot</body>")
	})
	// The RSVP page's path already starts with knotPath, which must not double.
	for path, want := range map[string]string{
		"/registry":        knotPath + "/registry",
		knotPath + "/rsvp": knotPath + "/rsvp",
	} {
		r := httptest.NewRequest("GET", "http://zech.wedding"+path+"?a=1", nil)
		r.Header.Set("Accept-Encoding", "br, gzip")
		r.AddCookie(&http.Cookie{Name: pinCookie, Value: pin})
		w := httptest.NewRecorder()
		got = nil
		newHandler().ServeHTTP(w, r)
		if got == nil {
			t.Fatalf("%s: never reached The Knot", path)
		}
		if got.URL.Path != want || got.URL.RawQuery != "a=1" {
			t.Errorf("%s: asked for %s?%s", path, got.URL.Path, got.URL.RawQuery)
		}
		if got.Host == "zech.wedding" {
			t.Errorf("%s: passed our Host on", path)
		}
		if e := got.Header.Get("Accept-Encoding"); e != "gzip" {
			t.Errorf("%s: Accept-Encoding %q", path, e)
		}
		if c, err := got.Cookie(pinCookie); err != nil || c.Value != pin {
			t.Errorf("%s: the password cookie was not passed on", path)
		}
		if !strings.Contains(w.Body.String(), "applyPatches") {
			t.Errorf("%s: response not patched", path)
		}
	}
}
