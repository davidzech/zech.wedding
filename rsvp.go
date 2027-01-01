package main

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
)

// rsvpScript is where patch.html loads the RSVP app from, in place of
// rsvp.xogrp.com.
const rsvpScript = "/rsvp-app/main.js"

// rsvpOrigin is a variable so that tests can point the proxy at a stand-in.
var rsvpOrigin = "https://rsvp.xogrp.com"

// The RSVP app finds the wedding by the slug in the URL only on The Knot's own
// domains and localhost. Anywhere else it looks for a wedding registered to the
// domain, finds none for ours, and sends the guest to The Knot's 404 page.
var (
	domainLookup = []byte("!Do(window.location.hostname)){t.next=11;break}")
	slugLookup   = []byte("!0){t.next=11;break}") // always by slug
)

// newRSVPProxy serves the RSVP app's script, changed to look up the wedding by
// slug on this domain too.
func newRSVPProxy() http.Handler {
	origin, err := url.Parse(rsvpOrigin)
	if err != nil {
		panic(err)
	}
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(origin)
			r.Out.URL.Path = "/static/js/main.js"
			r.Out.URL.RawPath = ""
			// Without these the response is the whole file, and the transport
			// decompresses it for us.
			for _, h := range []string{"Accept-Encoding", "If-None-Match", "If-Modified-Since", "Range", "Cookie"} {
				r.Out.Header.Del(h)
			}
		},
		ModifyResponse: patchRSVPScript,
	}
}

func patchRSVPScript(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return err
	}
	if bytes.Count(body, domainLookup) != 1 {
		log.Print("rsvp: The Knot changed its app; RSVP is probably broken (see rsvp.go)")
	} else {
		body = bytes.Replace(body, domainLookup, slugLookup, 1)
	}

	resp.Body = io.NopCloser(bytes.NewReader(body))
	resp.ContentLength = int64(len(body))
	resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
	// The Knot's validators and lifetime describe its file, not ours.
	resp.Header.Del("ETag")
	resp.Header.Del("Last-Modified")
	resp.Header.Del("Expires")
	resp.Header.Set("Cache-Control", "public, max-age=3600")
	return nil
}
