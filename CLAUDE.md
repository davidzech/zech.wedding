# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A small Go server for `zech.wedding`. Home, Schedule, Q + A, Travel, and the
password page are rendered from `templates/`. Only the registry and RSVP are
proxied from the couple's page on The Knot and patched on the way through.
Standard library only, no external dependencies.

The native pages were ported pixel for pixel from the site's old proxied
version of The Knot's "Vintage Botanical Sketch" theme. Editing Home, Q + A, or
Travel content in The Knot's website editor has no effect on this site: edit the
templates.

## Commands

```bash
go run .                       # run locally on :8080 (override with PORT=xxxx)
go vet ./... && go test ./...
BROWSER_TESTS=1 go test -run TestBrowser -v   # browser tests, see below
air                            # rebuild on change; browse :8090 for auto-refresh
```

Templates, CSS, and images are compiled in with `//go:embed`, so rebuild and
restart after changing them (`air` does this).

## Tests

`go test ./...` runs the unit tests. The browser tests are a Playwright suite in
`browsertests/`, run against the site with a stand-in for The Knot (`knotPage` in
`browser_test.go`), so they work offline from it. Set them up once with
`cd browsertests && npm ci && npx playwright install chromium`.

The stand-in only has the parts `patch.html` touches. Passing tests do not show
that the patches still match The Knot's real pages: check those by hand.

## Layout

- `main.go`: page list and navigation order (`pages`), routes, password gate,
  static files.
- `templates/layout.html`: shared `<head>`, header, navigation, and footer.
  Each page file defines a `content` block.
- `static/css/site.css`: all native styles.
- `proxy.go`, `rsvp.go`, `patch.html`: the proxied pages.

Reference files in templates with `{{asset "img/x.png"}}`, which adds a content
hash so browsers can cache them forever.

## Password

Guests enter a shared password, **`Europe`** (not sensitive). It is stored in the
`wws-pin` cookie, the name and value The Knot itself uses, so unlocking the site
also unlocks the proxied pages. If it changes in The Knot, change `pin` in
`main.go`. Pass it on every request when testing:

```bash
curl -s -b "wws-pin=Europe" http://localhost:8080/travel
```

## The proxied pages

- `/registry` is served at that path. `/rsvp` redirects to
  `/us/<slug>/rsvp`, because The Knot's RSVP app reads the slug from the URL
  and sends visitors to a 404 without it.
- The RSVP app finds the wedding by the URL's slug only on The Knot's domains
  and `localhost`. Elsewhere it looks the domain up and 404s. `rsvp.go` serves
  the app's script with that check changed, and `patch.html` loads it from
  there. **`localhost` does not show this**: test RSVP under another name, e.g.
  Chrome's `--host-resolver-rules="MAP zech.wedding 127.0.0.1"`.
- If that check disappears from The Knot's script, the server redirects RSVP to
  theknot.com until it returns (`checkRSVP`, every 10 minutes). The Monitor
  workflow loads RSVP on the live site every six hours and opens an issue if it
  fails.
- Other `/us/<slug>/...` paths redirect to the native pages. The Knot's own
  navigation links use them, as do old bookmarks.
- They are React apps. Content in the HTML response can be rewritten in
  `patchResponse` (`proxy.go`), which is how the cookie popup is removed.
  Content rendered in the browser has to be patched by `applyPatches()` in
  `patch.html`, which will **not** show up in `curl` output.
- The Knot's `wws-*` classes are hashed per build. Target `data-testid` or
  visible text instead.
- `applyPatches()` runs on every batch of DOM mutations, so keep each patch
  idempotent, and leave the `MutationObserver` connected.
- The header and navigation on `/registry` are The Knot's. When you change the
  native navigation, update `patch.html` to match.

## Deployment

DigitalOcean App Platform, configured by `.do/app.yaml` (builds from the
`Dockerfile`, deploys on push to `main`, binds the `zech.wedding` apex domain,
TLS auto-provisioned). App Platform does not re-read that file on push: a change
to it also has to be applied to the live app, whose settings have drifted from
it. `/version` returns the deployed commit, from `$COMMIT_HASH`. It sets `$PORT` and health-checks `/`. The
`distroless/static` runtime image includes CA certs, which the proxy needs for
its outbound HTTPS calls to The Knot.
