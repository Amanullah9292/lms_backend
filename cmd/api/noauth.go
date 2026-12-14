package main

import (
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
)

// noAuth is for local demos only. A request without a token is given one for
// the seeded mock Super Admin, so the normal guard still runs.
func noAuth(router http.Handler) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			needsToken := strings.HasPrefix(r.URL.Path, "/api/v1/") &&
				!strings.HasPrefix(r.URL.Path, "/api/v1/auth/") &&
				r.Header.Get("Authorization") == ""

			if needsToken {
				if token := demoToken(router, r.Host); token != "" {
					r.Header.Set("Authorization", "Bearer "+token)
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

// demoToken logs in through the normal login route, inside the process.
func demoToken(router http.Handler, host string) string {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		strings.NewReader(`{"email":"super@lms.local","password":"super_pass"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Host = host

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var body struct {
		AccessToken string `json:"accessToken"`
	}
	if rec.Code != http.StatusOK || json.NewDecoder(rec.Body).Decode(&body) != nil {
		log.Printf("AUTH_DISABLED: demo login failed (status %d)", rec.Code)
		return ""
	}
	return body.AccessToken
}
