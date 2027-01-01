package main

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestRSVPScript(t *testing.T) {
	t.Cleanup(func() { rsvpBroken.Store(false) })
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

func TestRSVPFallback(t *testing.T) {
	t.Cleanup(func() { rsvpBroken.Store(false) })
	status, script := 200, string(domainLookup)
	useFakeRSVP(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		io.WriteString(w, script)
	})
	theirs := knotOrigin + knotPath + "/rsvp"
	for _, step := range []struct {
		name   string
		status int
		script string
		broken bool
	}{
		{"works", 200, string(domainLookup), false},
		{"changed", 200, "something else", true},
		{"server error while broken", 500, "", true},
		{"back", 200, string(domainLookup), false},
		{"server error while working", 500, "", false},
		{"gone", 404, "", true},
	} {
		status, script = step.status, step.script
		checkRSVP()
		for path, ours := range map[string]string{"/rsvp": knotPath + "/rsvp", knotPath + "/rsvp": ""} {
			want := ours
			if step.broken {
				want = theirs
			}
			if got := request("GET", path, pin, "").Header().Get("Location"); path == "/rsvp" || step.broken {
				if got != want {
					t.Errorf("%s: GET %s redirected to %q, want %q", step.name, path, got, want)
				}
			}
		}
		if rsvpBroken.Load() != step.broken {
			t.Errorf("%s: broken = %v", step.name, !step.broken)
		}
	}
}

func TestPatchLoadsRSVPScript(t *testing.T) {
	if !strings.Contains(patch, "'"+rsvpScript+"'") {
		t.Errorf("patch.html does not load %s", rsvpScript)
	}
}
