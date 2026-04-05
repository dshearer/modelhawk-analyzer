package webapp

import (
	"database/sql"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"strings"
)

//go:embed frontend/dist/*
var frontendFS embed.FS

// Handler returns an http.Handler that serves the webapp (API + SPA).
func Handler(db *sql.DB, logger *log.Logger) http.Handler {
	mux := http.NewServeMux()
	data := NewDataHandler(db, logger)

	// Data routes (public)
	mux.HandleFunc("GET /api/responses", data.ListResponses)
	mux.HandleFunc("GET /api/responses/{id}", data.GetResponse)
	mux.HandleFunc("GET /api/tool-calls", data.ListToolCalls)
	mux.HandleFunc("GET /api/tool-calls/{id}", data.GetToolCall)
	mux.HandleFunc("GET /api/conversations", data.ListConversations)
	mux.HandleFunc("GET /api/conversations/{id}", data.GetConversation)
	mux.HandleFunc("GET /api/apps", data.ListApps)
	mux.HandleFunc("GET /api/tool-names", data.ListToolNames)
	mux.HandleFunc("GET /api/stats", data.Stats)

	// Policy routes
	mux.HandleFunc("GET /api/policies/messages", data.ListMessagePolicies)
	mux.HandleFunc("GET /api/policies/messages/{id}", data.GetMessagePolicy)
	mux.HandleFunc("POST /api/policies/messages", data.CreateMessagePolicy)
	mux.HandleFunc("PUT /api/policies/messages/{id}", data.UpdateMessagePolicy)
	mux.HandleFunc("DELETE /api/policies/messages/{id}", data.DeleteMessagePolicy)
	mux.HandleFunc("GET /api/policies/conversations", data.ListConversationPolicies)
	mux.HandleFunc("GET /api/policies/conversations/{id}", data.GetConversationPolicy)
	mux.HandleFunc("POST /api/policies/conversations", data.CreateConversationPolicy)
	mux.HandleFunc("PUT /api/policies/conversations/{id}", data.UpdateConversationPolicy)
	mux.HandleFunc("DELETE /api/policies/conversations/{id}", data.DeleteConversationPolicy)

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
