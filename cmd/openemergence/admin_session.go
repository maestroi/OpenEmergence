package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"sync"
)

// goal-5 M4a (GOAL outcome 2 "Watchers can't touch it"): with an admin
// password set (--admin-password-file FILE or OPENEMERGENCE_ADMIN_PASSWORD),
// every mutating request — pause, speed, rain, save and the whole /api/admin
// surface — is refused 401 without a session; POST /api/admin/login trades
// the right password for a session cookie (HttpOnly: scripts can't read it;
// SameSite: other sites can't use it). Watching (GET) stays open to anyone
// with the address. Without a password the gate is nil and nothing changes.
// M4b adds the wrong-password slowdown (429) on top of this gate.

// adminAuth is the login gate; a nil *adminAuth passes every request
// through, so a serve without a password stays fully usable.
type adminAuth struct {
	password string
	mu       sync.Mutex
	sessions map[string]bool // issued session tokens
}

// newAdminAuth returns the gate for password ("" → nil: no login needed).
func newAdminAuth(password string) *adminAuth {
	if password == "" {
		return nil
	}
	return &adminAuth{password: password, sessions: map[string]bool{}}
}

const adminSessionCookie = "oe_session"

// wrap fronts h with the gate: the login endpoint answers only there, and
// every mutating method outside it needs a valid session cookie.
func (a *adminAuth) wrap(h http.Handler) http.Handler {
	if a == nil {
		return h
	}
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/admin/login" {
			a.login(rw, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !a.valid(r) {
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
// refused 401 (the M4b slowdown counts these).
func (a *adminAuth) login(rw http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(rw, "POST only", http.StatusMethodNotAllowed)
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
		http.Error(rw, "wrong password", http.StatusUnauthorized)
		return
	}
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
