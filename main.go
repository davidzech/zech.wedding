// Command zech.wedding serves Anne & David's wedding website. Every page is
// rendered from templates/ except the registry and RSVP, which are proxied
// from The Knot (see proxy.go).
package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// The guest password. The cookie name and value are the ones The Knot uses, so
// unlocking the site here also unlocks the proxied pages. If the password
// changes in The Knot's settings, change it here too.
const (
	pinCookie = "wws-pin"
	pin       = "Europe"
)

//go:embed templates
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

type page struct {
	Path        string
	Label       string // navigation label
	MobileTitle string // shown in the bar at the top on phones
	FootNav     bool   // whether phones get a second list of links below the content
	file        string // template file; empty for pages proxied from The Knot
}

// Pages, in navigation order.
var pages = []page{
	{"/", "Home", "A&D", true, "home.html"},
	{"/schedule", "Schedule", "A&D", true, "schedule.html"},
	{"/q-a", "Q + A", "Q + A", false, "q-a.html"},
	{"/travel", "Travel", "Travel", false, "travel.html"},
	{"/registry", "Registry", "", false, ""},
	{"/rsvp", "RSVP", "", false, ""},
}

func main() {
	go watchRSVP(10 * time.Minute)
	addr := ":" + port()
	log.Printf("Listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, newHandler()))
}

func port() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return "8080"
}

func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/static/", serveStatic)
	mux.HandleFunc("/version", serveVersion)

	knot := newKnotProxy()
	mux.Handle("/registry", requirePassword(knot))
	for _, p := range pages {
		if p.Path == "/" {
			mux.Handle("/{$}", requirePassword(p))
		} else if p.file != "" {
			mux.Handle(p.Path, requirePassword(p))
		}
	}

	// The RSVP app reads the wedding's slug from the URL and gives up without
	// it, so that page has to keep its path from The Knot.
	mux.Handle(rsvpScript, newRSVPProxy())
	mux.Handle("/rsvp", rsvpFallback(http.RedirectHandler(knotPath+"/rsvp", http.StatusFound)))
	mux.Handle(knotPath+"/rsvp", rsvpFallback(requirePassword(knot)))

	// The site used to use The Knot's own paths, such as /us/<slug>/travel.
	// Its proxied pages also still link to them.
	mux.HandleFunc(knotPath+"/", func(w http.ResponseWriter, r *http.Request) {
		redirectToPage(w, r, strings.TrimPrefix(r.URL.Path, knotPath))
	})
	// Send anything else to the matching page, or to the home page.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/_next/") {
			http.NotFound(w, r) // makes The Knot's router do a full page load
			return
		}
		redirectToPage(w, r, r.URL.Path)
	})
	return mux
}

// serveVersion says which commit is running, from $COMMIT_HASH, which App
// Platform sets.
func serveVersion(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprintln(w, cmp.Or(os.Getenv("COMMIT_HASH"), "dev"))
}

// redirectToPage redirects to the page at path, ignoring case and a trailing
// slash, or to the home page if there is none.
func redirectToPage(w http.ResponseWriter, r *http.Request, path string) {
	dest := "/"
	for _, p := range pages {
		if strings.EqualFold(strings.TrimSuffix(path, "/"), p.Path) {
			dest = p.Path
		}
	}
	http.Redirect(w, r, dest, http.StatusFound)
}

// requirePassword shows the password page until the visitor has entered the
// guest password, which it remembers in a cookie.
func requirePassword(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(pinCookie); err == nil && c.Value == pin {
			next.ServeHTTP(w, r)
			return
		}
		wrong := false
		if r.Method == http.MethodPost {
			r.Body = http.MaxBytesReader(w, r.Body, 4096)
			if r.PostFormValue("password") == pin {
				http.SetCookie(w, &http.Cookie{
					Name:     pinCookie,
					Value:    pin,
					Path:     "/",
					MaxAge:   365 * 24 * 60 * 60,
					SameSite: http.SameSiteLaxMode,
				})
				http.Redirect(w, r, r.URL.Path, http.StatusSeeOther)
				return
			}
			wrong = true
		}
		render(w, passwordTemplate, "password", struct{ WrongPassword bool }{wrong})
	})
}

func (p page) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	render(w, pageTemplates[p.file], "layout", struct {
		page
		Nav []page
	}{p, pages})
}

func render(w http.ResponseWriter, t *template.Template, name string, data any) {
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, name, data); err != nil {
		log.Printf("rendering %s: %v", name, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// The same URL serves the password page or the real one.
	w.Header().Set("Cache-Control", "no-store")
	w.Write(buf.Bytes())
}

var templateFuncs = template.FuncMap{
	"asset":  asset,
	"srcset": srcset,
}

var passwordTemplate = parse("password.html")

var pageTemplates = func() map[string]*template.Template {
	m := map[string]*template.Template{}
	for _, p := range pages {
		if p.file != "" {
			m[p.file] = parse(p.file)
		}
	}
	return m
}()

// parse loads a template file together with the shared layout.
func parse(file string) *template.Template {
	return template.Must(template.New(file).Funcs(templateFuncs).
		ParseFS(templateFS, "templates/layout.html", "templates/"+file))
}

// asset returns the URL of a file in static/, with a content hash so that
// browsers can cache it forever and still pick up changes.
func asset(name string) (string, error) {
	data, err := staticFS.ReadFile("static/" + name)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return "/static/" + name + "?v=" + hex.EncodeToString(sum[:4]), nil
}

// Widths of the flower drawings in static/img, smallest first.
var flowerWidths = map[string][]int{
	"desktop": {768, 1024, 1280, 1700, 2048, 2880},
	"mobile":  {384, 430, 480, 768, 1024, 1280, 1700, 2048, 2880},
}

// srcset lists every size of the "desktop" or "mobile" flower drawing.
func srcset(variant string) (template.Srcset, error) {
	var parts []string
	for _, w := range flowerWidths[variant] {
		url, err := asset(fmt.Sprintf("img/flowers-%s-%d.webp", variant, w))
		if err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("%s %dw", url, w))
	}
	return template.Srcset(strings.Join(parts, ", ")), nil
}

func serveStatic(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if info, err := fs.Stat(staticFS, name); err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	if r.URL.Query().Has("v") || strings.HasSuffix(name, ".woff2") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	http.ServeFileFS(w, r, staticFS, name)
}
