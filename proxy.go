package main

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
)

const knotPath = "/us/anne-nguyen-and-david-zech-2027-06-05"

// knotOrigin is a variable so that tests can point the proxy at a stand-in.
var knotOrigin = "https://www.theknot.com"

//go:embed patch.html
var patch string

// newKnotProxy returns a handler that serves a page such as /registry from the
// couple's website on The Knot, patched to match the rest of the site.
func newKnotProxy() http.Handler {
	origin, err := url.Parse(knotOrigin)
	if err != nil {
		panic(err)
	}
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(origin) // also sets the outgoing Host
			r.Out.URL.Path = knotPath + strings.TrimPrefix(r.In.URL.Path, knotPath)
			r.Out.URL.RawPath = ""
			// Ask for gzip only, which patchResponse can decompress.
			r.Out.Header.Set("Accept-Encoding", "gzip")
		},
		ModifyResponse: patchResponse,
	}
}

func patchResponse(resp *http.Response) error {
	if !strings.Contains(resp.Header.Get("Content-Type"), "text/html") {
		return nil
	}

	// Strip headers that would block our injected inline script.
	resp.Header.Del("Content-Security-Policy")
	resp.Header.Del("X-Frame-Options")

	var reader io.Reader = resp.Body
	if resp.Header.Get("Content-Encoding") == "gzip" {
		gz, err := gzip.NewReader(resp.Body)
		if err != nil {
			return err
		}
		defer gz.Close()
		reader = gz
		resp.Header.Del("Content-Encoding")
	}
	body, err := io.ReadAll(reader)
	resp.Body.Close()
	if err != nil {
		return err
	}

	// Neutralize the OneTrust cookie-consent SDK. An inline snippet in the
	// page (id="Union__consent-management__snippet") creates a
	// <script src=".../otSDKStub.js"> at runtime, which builds the cookie
	// popup. Pointing that URL at an empty data URI means the SDK never
	// loads (no popup) while window.UnionConsentManagement stays defined,
	// so the other inline scripts that call it don't throw.
	body = bytes.ReplaceAll(body,
		[]byte("https://cdn.cookielaw.org/scripttemplates/otSDKStub.js"),
		[]byte("data:text/javascript,"))

	body = bytes.Replace(body, []byte("</body>"), []byte(patch+"</body>"), 1)

	resp.Body = io.NopCloser(bytes.NewReader(body))
	resp.ContentLength = int64(len(body))
	resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
	return nil
}
