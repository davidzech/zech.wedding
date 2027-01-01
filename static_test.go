package main

import (
	"regexp"
	"strings"
	"testing"
)

func TestAsset(t *testing.T) {
	got, err := asset("css/site.css")
	if err != nil || !regexp.MustCompile(`^/static/css/site\.css\?v=[0-9a-f]{8}$`).MatchString(got) {
		t.Errorf("asset: %q, %v", got, err)
	}
	if _, err := asset("img/missing.png"); err == nil {
		t.Error("no error for a missing file")
	}
}

func TestSrcset(t *testing.T) {
	for variant, widths := range flowerWidths {
		got, err := srcset(variant)
		if err != nil {
			t.Fatalf("%s: %v", variant, err)
		}
		if n := len(strings.Split(string(got), ", ")); n != len(widths) {
			t.Errorf("%s: %d entries, want %d", variant, n, len(widths))
		}
	}
}

func TestStaticFiles(t *testing.T) {
	const forever = "public, max-age=31536000, immutable"
	for path, want := range map[string]struct {
		code  int
		cache string
	}{
		"/static/css/site.css":            {200, ""},
		"/static/css/site.css?v=1":        {200, forever},
		"/static/fonts/eb-garamond.woff2": {200, forever},
		"/static/img/venue-map.webp":      {200, ""},
		"/static/css":                     {404, ""},
		"/static/nope.css?v=1":            {404, ""},
	} {
		w := request("GET", path, "", "")
		if w.Code != want.code || w.Header().Get("Cache-Control") != want.cache {
			t.Errorf("GET %s: %d %q, want %d %q", path, w.Code, w.Header().Get("Cache-Control"), want.code, want.cache)
		}
	}
}

func TestPort(t *testing.T) {
	t.Setenv("PORT", "")
	if got := port(); got != "8080" {
		t.Errorf("default port %q", got)
	}
	t.Setenv("PORT", "9000")
	if got := port(); got != "9000" {
		t.Errorf("PORT=9000 gave %q", got)
	}
}
