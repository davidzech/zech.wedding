package main

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestRSVPScript(t *testing.T) {
	upstream := "a;if(" + string(domainLookup) + "return domain();b"
	var got *http.Request
	useFakeRSVP(t, func(w http.ResponseWriter, r *http.Request) {
		got = r
		w.Header().Set("ETag", `"theirs"`)
		io.WriteString(w, upstream)
	})
	w := request("GET", rsvpScript+"?v=2", "", "")
	if got == nil || got.URL.Path != "/static/js/main.js" || got.URL.RawQuery != "v=2" {
		t.Fatalf("asked the RSVP server for %v", got)
	}
	if want := "a;if(!0){t.next=11;break}return domain();b"; w.Body.String() != want {
		t.Errorf("got %q, want %q", w.Body, want)
	}
	if w.Header().Get("ETag") != "" {
		t.Error("kept The Knot's ETag on a changed file")
	}

	// A script we no longer recognise is passed on as it is.
	upstream = "something else"
	if body := request("GET", rsvpScript, "", "").Body.String(); body != upstream {
		t.Errorf("got %q", body)
	}
}

func TestPatchLoadsRSVPScript(t *testing.T) {
	if !strings.Contains(patch, "'"+rsvpScript+"'") {
		t.Errorf("patch.html does not load %s", rsvpScript)
	}
}
