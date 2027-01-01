package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func request(method, path, cookie, password string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(url.Values{"password": {password}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: pinCookie, Value: cookie})
	}
	w := httptest.NewRecorder()
	newHandler().ServeHTTP(w, r)
	return w
}

func TestNativePages(t *testing.T) {
	for path, want := range map[string]string{
		"/":         "Attire: Formal",
		"/schedule": "Cocktail Hour",
		"/q-a":      "What will the weather be like?",
		"/travel":   "Getting There",
	} {
		body := request("GET", path, pin, "").Body.String()
		if !strings.Contains(body, want) {
			t.Errorf("GET %s: missing %q", path, want)
		}
		if !strings.Contains(body, `<a href="`+path+`" aria-current="page">`) {
			t.Errorf("GET %s: not marked current in the navigation", path)
		}
		// Every asset the page names must exist.
		for _, m := range regexp.MustCompile(`/static/[^?" ]+`).FindAllString(body, -1) {
			if code := request("GET", m, "", "").Code; code != 200 {
				t.Errorf("GET %s: %s returned %d", path, m, code)
			}
		}
	}
}

func TestPassword(t *testing.T) {
	// Includes the proxied pages, which must not reach The Knot while locked.
	for _, path := range []string{"/", "/schedule", "/q-a", "/travel", "/registry", knotPath + "/rsvp"} {
		for _, cookie := range []string{"", "wrong"} {
			body := request("GET", path, cookie, "").Body.String()
			if !strings.Contains(body, "Enter password") || strings.Contains(body, "Grand Island") {
				t.Errorf("GET %s with cookie %q: not locked", path, cookie)
			}
		}
	}
	if body := request("POST", "/travel", "", "wrong").Body.String(); !strings.Contains(body, "Incorrect Password") {
		t.Error("wrong password: no error shown")
	}
	w := request("POST", "/travel", "", pin)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/travel" ||
		!strings.HasPrefix(w.Header().Get("Set-Cookie"), pinCookie+"="+pin+";") {
		t.Errorf("right password: got %d %v", w.Code, w.Header())
	}
}

func TestRedirects(t *testing.T) {
	for path, want := range map[string]string{
		"/rsvp":                 knotPath + "/rsvp",
		knotPath + "/":          "/",
		knotPath + "/q-a":       "/q-a",
		knotPath + "/registry/": "/registry",
		"/Travel":               "/travel",
		"/nope":                 "/",
	} {
		if got := request("GET", path, pin, "").Header().Get("Location"); got != want {
			t.Errorf("GET %s: redirected to %q, want %q", path, got, want)
		}
	}
}

func TestVersion(t *testing.T) {
	for hash, want := range map[string]string{"": "dev\n", "abc123": "abc123\n"} {
		t.Setenv("COMMIT_HASH", hash)
		// No password, so that anything can check what is deployed.
		w := request("GET", "/version", "", "")
		if w.Body.String() != want || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("COMMIT_HASH=%q: got %q %v", hash, w.Body, w.Header())
		}
	}
}
