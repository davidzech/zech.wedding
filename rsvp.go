package main

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"sync/atomic"
	"time"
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

// rsvpBroken is set while the RSVP app cannot be made to work here. RSVP then
// sends guests to The Knot.
var rsvpBroken atomic.Bool

// checkRSVP sets rsvpBroken according to whether the app's script still has the
// check we change. If The Knot cannot be asked, it leaves rsvpBroken alone.
func checkRSVP() {
	client := http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(rsvpOrigin + "/static/js/main.js")
	if err != nil {
		log.Print("rsvp: check failed: ", err)
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	switch {
	case resp.StatusCode == http.StatusNotFound:
		setRSVPBroken(true)
	case err != nil || resp.StatusCode != http.StatusOK:
		log.Printf("rsvp: check failed: %s %v", resp.Status, err)
	default:
		setRSVPBroken(bytes.Count(body, domainLookup) != 1)
	}
}

func setRSVPBroken(broken bool) {
	if rsvpBroken.Swap(broken) == broken {
		return
	}
	if broken {
		log.Print("rsvp: The Knot changed its app; sending guests to theknot.com to RSVP (see rsvp.go)")
	} else {
		log.Print("rsvp: The Knot's app works here again")
	}
}

// watchRSVP runs checkRSVP now and then every interval.
func watchRSVP(interval time.Duration) {
	for {
		checkRSVP()
		time.Sleep(interval)
	}
}

// rsvpFallback redirects to the RSVP page on The Knot while ours is broken.
func rsvpFallback(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rsvpBroken.Load() {
			w.Header().Set("Cache-Control", "no-store") // it may recover
			http.Redirect(w, r, knotOrigin+knotPath+"/rsvp", http.StatusFound)
			return
		}
		next.ServeHTTP(w, r)
	})
}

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
		setRSVPBroken(true) // without waiting for the next check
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
