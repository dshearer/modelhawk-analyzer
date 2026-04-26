package webapp

import (
	"database/sql"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"strings"

	"github.com/riverqueue/river"
)

//go:embed frontend/dist/*
var frontendFS embed.FS

// Handler returns an http.Handler that serves the webapp (API + SPA).
func Handler(db *sql.DB, logger *log.Logger, riverClient *river.Client[*sql.Tx]) http.Handler {
	mux := http.NewServeMux()
	data, err := NewDataHandler(db, logger, riverClient)
	if err != nil {
		logger.Fatalf("failed to create data handler: %v", err)
	}

	// Data routes (public)
	mux.HandleFunc("GET /api/responses", data.ListResponses)
	mux.HandleFunc("GET /api/responses/{id}", data.GetResponse)
	mux.HandleFunc("GET /api/tool-calls", data.ListToolCalls)
	mux.HandleFunc("GET /api/tool-calls/{id}", data.GetToolCall)
	mux.HandleFunc("GET /api/conversations", data.ListConversations)
	mux.HandleFunc("GET /api/conversations/{app}", data.GetConversation)
	mux.HandleFunc("GET /api/apps", data.ListApps)
	mux.HandleFunc("GET /api/tool-names", data.ListToolNames)
	mux.HandleFunc("GET /api/stats", data.Stats)
	mux.HandleFunc("GET /api/policies", data.ListPolicies)
	mux.HandleFunc("GET /api/policies/{id}", data.GetPolicy)
	mux.HandleFunc("POST /api/policies", data.CreatePolicy)
	mux.HandleFunc("PUT /api/policies/{id}", data.UpdatePolicy)
	mux.HandleFunc("DELETE /api/policies/{id}", data.DeletePolicy)
	mux.HandleFunc("POST /api/policies/{id}/backfill", data.EnqueueBackfill)
	mux.HandleFunc("GET /api/violations", data.ListViolations)
	mux.HandleFunc("DELETE /api/violations", data.DeleteViolations)
	mux.HandleFunc("GET /api/violation-policy-names", data.ListViolationPolicyNames)

	// Serve embedded SPA frontend
	distFS, err := fs.Sub(frontendFS, "frontend/dist")
	if err != nil {
		logger.Fatalf("frontend embed error: %v", err)
	}
	fileServer := http.FileServer(http.FS(distFS))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Try to serve the file directly
		path := r.URL.Path
		if path == "/" {
			path = "/index.html"
		}
		// Check if file exists in the embedded FS
		f, err := distFS.Open(strings.TrimPrefix(path, "/"))
		if err == nil {
			f.Close()
			fileServer.ServeHTTP(w, r)
			return
		}
		// SPA fallback: serve index.html for client-side routing
		r.URL.Path = "/"
		fileServer.ServeHTTP(w, r)
	})

	return mux
}
