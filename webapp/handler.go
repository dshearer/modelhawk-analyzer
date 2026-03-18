package webapp

import (
	"crypto/rand"
	"database/sql"
	"embed"
	"encoding/hex"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gorilla/sessions"
)

//go:embed frontend/dist/*
var frontendFS embed.FS

// Handler returns an http.Handler that serves the webapp (API + SPA).
func Handler(db *sql.DB, logger *log.Logger) http.Handler {
	mux := http.NewServeMux()

	// Configure WebAuthn
	rpID := getEnvDefault("WEBAUTHN_RP_ID", "localhost")
	rpOrigin := getEnvDefault("WEBAUTHN_RP_ORIGIN", "http://localhost:8080")

	wa, err := webauthn.New(&webauthn.Config{
		RPDisplayName: "ModelHawk",
		RPID:          rpID,
		RPOrigins:     []string{rpOrigin},
	})
	if err != nil {
		logger.Fatalf("webauthn init error: %v", err)
	}

	// Session store
	sessionSecret := os.Getenv("SESSION_SECRET")
	if sessionSecret == "" {
		// Generate a random secret for development
		b := make([]byte, 32)
		rand.Read(b)
		sessionSecret = hex.EncodeToString(b)
		logger.Println("Warning: SESSION_SECRET not set, using random secret (sessions won't survive restarts)")
	}
	sessStore := sessions.NewCookieStore(
		[]byte(sessionSecret), // authentication key
		[]byte(sessionSecret), // encryption key (first 32 bytes used)
	)
	sessStore.Options = &sessions.Options{
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400 * 30, // 30 days
	}
	// Set Secure flag when behind TLS
	if strings.HasPrefix(rpOrigin, "https://") {
		sessStore.Options.Secure = true
	}

	userStore := NewUserStore(db)
	auth := NewAuthHandler(wa, userStore, sessStore, logger)
	data := NewDataHandler(db, logger)

	// Auth routes (no session required)
	mux.HandleFunc("GET /api/auth/status", auth.Status)
	mux.HandleFunc("POST /api/auth/register/begin", auth.RegisterBegin)
	mux.HandleFunc("POST /api/auth/register/finish", auth.RegisterFinish)
	mux.HandleFunc("POST /api/auth/login/begin", auth.LoginBegin)
	mux.HandleFunc("POST /api/auth/login/finish", auth.LoginFinish)
	mux.HandleFunc("POST /api/auth/logout", auth.Logout)

	// Data routes (session required)
	sessionMw := sessionRequired(sessStore)
	mux.HandleFunc("GET /api/responses", sessionMw(data.ListResponses))
	mux.HandleFunc("GET /api/responses/{id}", sessionMw(data.GetResponse))
	mux.HandleFunc("GET /api/tool-calls", sessionMw(data.ListToolCalls))
	mux.HandleFunc("GET /api/tool-calls/{id}", sessionMw(data.GetToolCall))
	mux.HandleFunc("GET /api/apps", sessionMw(data.ListApps))
	mux.HandleFunc("GET /api/tool-names", sessionMw(data.ListToolNames))
	mux.HandleFunc("GET /api/stats", sessionMw(data.Stats))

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

// sessionRequired middleware checks for a valid session.
func sessionRequired(store sessions.Store) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			sess, err := store.Get(r, "session")
			if err != nil || sess.Values["user_id"] == nil {
				if err := writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"}); err != nil {
					log.Printf("write json error: %v", err)
				}
				return
			}
			next(w, r)
		}
	}
}

func getEnvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
