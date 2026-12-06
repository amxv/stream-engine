package handler

import (
	"github.com/amxv/stream-engine/pkg/server"
	"net/http"
)

// Handler is the single stateless Vercel Go Function.
func Handler(w http.ResponseWriter, r *http.Request) {
	h, err := server.FromEnv(true)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(503)
		_, _ = w.Write([]byte(`{"error":"INVALID_SERVER_CONFIG"}`))
		return
	}
	h.ServeHTTP(w, r)
}
