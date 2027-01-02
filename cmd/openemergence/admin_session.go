package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"openemergence"
)

// goal-5 M4 (GOAL outcome 2 "Watchers can't touch it"): with an admin
// password set (--admin-password-file FILE or OPENEMERGENCE_ADMIN_PASSWORD),
// every mutating request — pause, speed, rain, save included — and the whole
// /api/admin surface (reads too: an admin read is not watching) is refused
// 401 without a session; POST /api/admin/login trades the right password for
// a session cookie (HttpOnly: scripts can't read it; SameSite: other sites
// can't use it). Watching (GET /api/state, the page) stays open to anyone
// with the address. Without a password the gate is nil and nothing changes.
// M4b adds the wrong-password slowdown (429) on top of this gate.

// adminAuth is the login gate; a nil *adminAuth passes every request
// through, so a serve without a password stays fully usable.
type adminAuth struct {
	password string
	mu       sync.Mutex
	sessions map[string]bool   // issued session tokens
	fails    map[string]*fails // M4b: wrong-password counts per client address
}

// newAdminAuth returns the gate for password ("" → nil: no login needed).
func newAdminAuth(password string) *adminAuth {
	if password == "" {
		return nil
	}
	return &adminAuth{password: password, sessions: map[string]bool{}, fails: map[string]*fails{}}
}

// M4b (GOAL outcome 2 "Wrong passwords are slowed down"): wrongPasswordLimit
// wrong passwords from one address inside wrongPasswordWindow slow the login
// down to 429 — the right password included, until the window passes.
const (
	wrongPasswordLimit  = 3
	wrongPasswordWindow = time.Minute
)

// fails counts one address's wrong passwords since the window opened.
type fails struct {
	count int
	first time.Time
}

const adminSessionCookie = "oe_session"

// goal-5 fix (QA M9 gap 1): a refused change must never look like it
// happened. On a serve that needs a login (password set) — or that is
// watch-only — the page renders the mutating controls (pause, speed, rain,
// save) disabled with the title "log in to change" until an admin session
// exists, so the logged-out watcher cannot click Pause and watch the button
// flip while the world keeps running. The page carries {{OE_LOCK}} where the
// attributes go; the wraps below substitute them per request, and the mux's
// own page handler strips the token, so a raw token never reaches a browser.
const oeLockToken = "{{OE_LOCK}}"
const oeLockAttrs = `disabled title="log in to change"`

// pageFile is the embedded file behind a page's path, "" for what is no page.
// "/" is the 3D game where the server has its models (models.go) and the 2D
// village page where it has not; OPENEMERGENCE_PAGE=game or =classic chooses by
// hand. Both are always there, at /game and /classic.
func pageFile(path string) string {
	switch path {
	case "/", "/index.html":
		if page := os.Getenv("OPENEMERGENCE_PAGE"); page == "game" || page != "classic" && modelsDir() != "" {
			return "game/index.html"
		}
		return "index.html"
	case "/classic":
		return "index.html"
	case "/game", "/game/", "/game/index.html":
		return "game/index.html"
	}
	return ""
}

// isPagePath reports whether the request asks for a watching page itself
// (the only resource the lock rendering applies to).
func isPagePath(r *http.Request) bool { return pageFile(r.URL.Path) != "" }

// serveOEPage renders the embedded page with every oeLockToken
// replaced by attrs ("" for the unlocked page, oeLockAttrs for the locked
// one) and writes it as the response.
func serveOEPage(rw http.ResponseWriter, r *http.Request, attrs string) {
	web, err := fs.Sub(openemergence.Web, "web")
	if err != nil {
		http.Error(rw, "page: "+err.Error(), http.StatusInternalServerError)
		return
	}
	b, err := fs.ReadFile(web, pageFile(r.URL.Path))
	if err != nil {
		http.Error(rw, "page: "+err.Error(), http.StatusInternalServerError)
		return
	}
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	rw.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		rw.Write([]byte(strings.ReplaceAll(string(b), oeLockToken, attrs)))
	}
}

// wrap fronts h with the gate: the login endpoint answers only there, every
// /api/admin request (reads included — an admin read is not watching) and
// every mutating method elsewhere needs a valid session cookie. The page
// itself renders locked (controls disabled, "log in to change") for a
// request without a session, unlocked for one with it.
func (a *adminAuth) wrap(h http.Handler) http.Handler {
	if a == nil {
		return h
	}
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/admin/login" {
			a.login(rw, r)
			return
		}
		adminSurface := strings.HasPrefix(r.URL.Path, "/api/admin/")
		mutating := r.Method != http.MethodGet && r.Method != http.MethodHead
		if isPagePath(r) && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			if a.valid(r) {
				serveOEPage(rw, r, "")
			} else {
				serveOEPage(rw, r, oeLockAttrs)
			}
			return
		}
		if (adminSurface || mutating) && !a.valid(r) {
			http.Error(rw, "login required", http.StatusUnauthorized)
			return
		}
		h.ServeHTTP(rw, r)
	})
}

// valid reports whether the request carries a live session cookie.
func (a *adminAuth) valid(r *http.Request) bool {
	c, err := r.Cookie(adminSessionCookie)
	if err != nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sessions[c.Value]
}

// login trades the password for a session cookie; a wrong password is
// refused 401, and repeated wrong passwords from one address slow the
// login down to 429 (M4b, GOAL outcome 2).
func (a *adminAuth) login(rw http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(rw, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if a.slowed(r) {
		http.Error(rw, "too many wrong passwords", http.StatusTooManyRequests)
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(rw, "login: bad body", http.StatusBadRequest)
		return
	}
	// Constant-time compare: the password never leaks through timing.
	if subtle.ConstantTimeCompare([]byte(body.Password), []byte(a.password)) != 1 {
		a.noteWrong(r)
		http.Error(rw, "wrong password", http.StatusUnauthorized)
		return
	}
	a.noteRight(r)
	token, err := newSessionToken()
	if err != nil {
		http.Error(rw, "login: no randomness", http.StatusInternalServerError)
		return
	}
	a.mu.Lock()
	a.sessions[token] = true
	a.mu.Unlock()
	http.SetCookie(rw, &http.Cookie{
		Name:     adminSessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,                    // scripts can't read it (GOAL "Conventions")
		SameSite: http.SameSiteStrictMode, // other sites can't use it
	})
	writeJSON(rw, map[string]any{"ok": true})
}

// newSessionToken is 32 random bytes, hex — unguessable session ids.
func newSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// slowed reports whether the request's address has spent its wrong-password
// budget inside the window (M4b).
func (a *adminAuth) slowed(r *http.Request) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	f := a.fails[clientAddr(r)]
	return f != nil && f.count >= wrongPasswordLimit && time.Since(f.first) < wrongPasswordWindow
}

// noteWrong counts one wrong password, opening a fresh window when the old
// one has passed.
func (a *adminAuth) noteWrong(r *http.Request) {
	key := clientAddr(r)
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	f := a.fails[key]
	if f == nil || now.Sub(f.first) >= wrongPasswordWindow {
		f = &fails{first: now}
		a.fails[key] = f
	}
	f.count++
}

// noteRight clears the address's wrong-password count: a success ends the
// slowdown.
func (a *adminAuth) noteRight(r *http.Request) {
	a.mu.Lock()
	delete(a.fails, clientAddr(r))
	a.mu.Unlock()
}

// clientAddr is the request's address without its port — the key the
// wrong-password count is kept under.
func clientAddr(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// watchOnlyWrap refuses every mutating request 403: a serve bound to a
// non-loopback address without a password serves the watching page only
// (GOAL "How a person uses it"; M4b). No session can ever exist there, so
// the page renders its mutating controls locked too.
func watchOnlyWrap(h http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(rw, "watch-only: this serve has no admin password", http.StatusForbidden)
			return
		}
		if isPagePath(r) {
			serveOEPage(rw, r, oeLockAttrs)
			return
		}
		h.ServeHTTP(rw, r)
	})
}

// serveAddrDefault is serve's bind-address default: OPENEMERGENCE_ADDR when
// set (the Dockerfile sets 0.0.0.0 so the container stays reachable through
// `docker run -p` while CMD stays exactly ["serve"], pinned by checks/M8.sh),
// else loopback. An explicit --addr always wins.
func serveAddrDefault() string {
	if v := os.Getenv("OPENEMERGENCE_ADDR"); v != "" {
		return v
	}
	return "127.0.0.1"
}

// isLoopbackAddr reports whether addr binds loopback only (serve's default):
// empty and "localhost" count as loopback; an unparseable address counts as
// reachable from other machines, the safe side of the watch-only fallback.
func isLoopbackAddr(addr string) bool {
	if addr == "" || strings.EqualFold(addr, "localhost") {
		return true
	}
	ip := net.ParseIP(addr)
	return ip != nil && ip.IsLoopback()
}

// readAdminPassword is the password for serve: --admin-password-file FILE
// wins, else OPENEMERGENCE_ADMIN_PASSWORD (GOAL "How a person uses it").
// Trailing newlines are trimmed — secret files end with one.
func readAdminPassword(path string) (string, error) {
	if path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		return strings.TrimRight(string(b), "\r\n"), nil
	}
	return strings.TrimRight(os.Getenv("OPENEMERGENCE_ADMIN_PASSWORD"), "\r\n"), nil
}
