package main

import (
	_ "embed"
	"net/http"
)

//go:embed admin.html
var adminHTML []byte

// adminPage serves the admin panel. It calls the API on the same origin.
func adminPage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(adminHTML)
}
