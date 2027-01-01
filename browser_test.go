package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// knotPage stands in for a React page on The Knot: the parts patch.html touches,
// a "router" that takes over link clicks, and a button that redraws.
const knotPage = `<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>The Knot</title><link rel="icon" href="data:,"></head><body>
<div data-testid="header-wedding-date-location">6.5.2027</div>
<nav id="nav"></nav>
<div id="more"></div>
<button id="redraw">Redraw</button>
<footer>The Knot footer</footer>
<script>
  var links = '<ul><li><a href="SLUG"><span>Home</span></a></li>' +
    '<li><a href="SLUG/travel"><span>Travel</span></a></li></ul>';
  document.getElementById('nav').innerHTML = links;
  document.addEventListener('click', function (e) {
    if (e.target.closest('a')) e.preventDefault();
  });
  document.getElementById('redraw').onclick = function () {
    document.getElementById('more').innerHTML = links +
      '<div data-testid="header-wedding-date-location">6.5.2027</div>';
  };
</script>
</body></html>`

// useFakeKnot points the proxy at a local server for the length of a test.
func useFakeKnot(t *testing.T, h http.HandlerFunc) {
	t.Helper()
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	old := knotOrigin
	knotOrigin = server.URL
	t.Cleanup(func() { knotOrigin = old })
}

// TestBrowser runs the Playwright suite in browsertests/. It only runs when
// BROWSER_TESTS is set, and needs the suite's packages and Chromium installed:
//
//	cd browsertests && npm ci && npx playwright install chromium
//
// BROWSER_TESTS_ARGS passes more arguments to "playwright test", such as a file
// name or --headed.
func TestBrowser(t *testing.T) {
	if os.Getenv("BROWSER_TESTS") == "" {
		t.Skip("set BROWSER_TESTS=1 to run the Playwright suite in browsertests/")
	}
	npx, err := exec.LookPath("npx")
	if err != nil {
		t.Fatal("the browser tests need Node (npx): ", err)
	}
	useFakeKnot(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, strings.ReplaceAll(knotPage, "SLUG", knotPath))
	})
	site := httptest.NewServer(newHandler())
	defer site.Close()

	args := append([]string{"playwright", "test"}, strings.Fields(os.Getenv("BROWSER_TESTS_ARGS"))...)
	cmd := exec.Command(npx, args...)
	cmd.Dir = "browsertests"
	cmd.Env = append(os.Environ(), "BASE_URL="+site.URL)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal("browser tests failed: ", err)
	}
}
