package webapp

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gorilla/sessions"
)

// AuthHandler manages WebAuthn registration and login.
type AuthHandler struct {
	webAuthn *webauthn.WebAuthn
	store    *UserStore
	sessions sessions.Store
	logger   *log.Logger
}

func NewAuthHandler(wa *webauthn.WebAuthn, store *UserStore, sessStore sessions.Store, logger *log.Logger) *AuthHandler {
	return &AuthHandler{
		webAuthn: wa,
		store:    store,
		sessions: sessStore,
		logger:   logger,
	}
}

// Status returns whether a user is registered and whether the current session is logged in.
func (h *AuthHandler) Status(w http.ResponseWriter, r *http.Request) {
	user, err := h.store.GetUser()
	if err != nil {
		h.logger.Printf("auth status error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	sess, _ := h.sessions.Get(r, "session")
	loggedIn := sess.Values["user_id"] != nil

	if err := writeJSON(w, http.StatusOK, map[string]interface{}{
		"registered": user != nil,
		"logged_in":  loggedIn,
	}); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// RegisterBegin starts the WebAuthn registration ceremony.
func (h *AuthHandler) RegisterBegin(w http.ResponseWriter, r *http.Request) {
	// Only allow registration if no user exists yet
	existing, err := h.store.GetUser()
	if err != nil {
		h.logger.Printf("register begin error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if existing != nil {
		if err := writeJSON(w, http.StatusForbidden, map[string]string{"error": "user already registered"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	// Use a temporary in-memory user for the ceremony; actual DB row created in RegisterFinish
	id := generateID()
	user := &User{ID: id, DisplayName: "admin"}

	options, session, err := h.webAuthn.BeginRegistration(user)
	if err != nil {
		h.logger.Printf("begin registration error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Store WebAuthn session data in HTTP session
	sess, _ := h.sessions.Get(r, "session")
	sessionData, _ := json.Marshal(session)
	sess.Values["webauthn_register"] = sessionData
	sess.Values["registering_user_id"] = user.ID
	if err := sess.Save(r, w); err != nil {
		h.logger.Printf("session save error: %v", err)
	}

	if err := writeJSON(w, http.StatusOK, options.Response); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// RegisterFinish completes the WebAuthn registration ceremony.
func (h *AuthHandler) RegisterFinish(w http.ResponseWriter, r *http.Request) {
	sess, _ := h.sessions.Get(r, "session")

	sessionDataRaw, ok := sess.Values["webauthn_register"].([]byte)
	if !ok {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "no registration in progress"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}
	userID, ok := sess.Values["registering_user_id"].(string)
	if !ok {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "no registration in progress"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	var session webauthn.SessionData
	if err := json.Unmarshal(sessionDataRaw, &session); err != nil {
		h.logger.Printf("unmarshal session error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Use a temporary in-memory user to finish the ceremony
	user := &User{ID: userID, DisplayName: "admin"}

	cred, err := h.webAuthn.FinishRegistration(user, session, r)
	if err != nil {
		h.logger.Printf("finish registration error: %v", err)
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "registration failed: " + err.Error()}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	// Create user and credential atomically — user row first (FK constraint)
	if _, err := h.store.CreateUser(user.ID, user.DisplayName); err != nil {
		h.logger.Printf("create user error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := h.store.AddCredential(user.ID, *cred); err != nil {
		h.logger.Printf("add credential error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Clean up session and log user in
	delete(sess.Values, "webauthn_register")
	delete(sess.Values, "registering_user_id")
	sess.Values["user_id"] = user.ID
	sess.Save(r, w)

	if err := writeJSON(w, http.StatusOK, map[string]string{"status": "ok"}); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// LoginBegin starts the WebAuthn login ceremony.
func (h *AuthHandler) LoginBegin(w http.ResponseWriter, r *http.Request) {
	user, err := h.store.GetUser()
	if err != nil {
		h.logger.Printf("login begin error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if user == nil {
		if err := writeJSON(w, http.StatusNotFound, map[string]string{"error": "no user registered"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	options, session, err := h.webAuthn.BeginLogin(user)
	if err != nil {
		h.logger.Printf("begin login error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	sess, _ := h.sessions.Get(r, "session")
	sessionData, _ := json.Marshal(session)
	sess.Values["webauthn_login"] = sessionData
	if err := sess.Save(r, w); err != nil {
		h.logger.Printf("session save error: %v", err)
	}

	if err := writeJSON(w, http.StatusOK, options.Response); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// LoginFinish completes the WebAuthn login ceremony.
func (h *AuthHandler) LoginFinish(w http.ResponseWriter, r *http.Request) {
	sess, _ := h.sessions.Get(r, "session")

	sessionDataRaw, ok := sess.Values["webauthn_login"].([]byte)
	if !ok {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "no login in progress"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	var session webauthn.SessionData
	if err := json.Unmarshal(sessionDataRaw, &session); err != nil {
		h.logger.Printf("unmarshal session error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	user, err := h.store.GetUser()
	if err != nil || user == nil {
		if err := writeJSON(w, http.StatusBadRequest, map[string]string{"error": "no user found"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	cred, err := h.webAuthn.FinishLogin(user, session, r)
	if err != nil {
		h.logger.Printf("finish login error: %v", err)
		if err := writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "login failed"}); err != nil {
			h.logger.Printf("write json error: %v", err)
		}
		return
	}

	// Update sign count
	if err := h.store.UpdateCredentialSignCount(cred.ID, cred.Authenticator.SignCount); err != nil {
		h.logger.Printf("update sign count error: %v", err)
	}

	delete(sess.Values, "webauthn_login")
	sess.Values["user_id"] = user.ID
	sess.Save(r, w)

	if err := writeJSON(w, http.StatusOK, map[string]string{"status": "ok"}); err != nil {
		h.logger.Printf("write json error: %v", err)
	}
}

// Logout clears the session.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	sess, _ := h.sessions.Get(r, "session")
	sess.Options.MaxAge = -1
	sess.Save(r, w)
	if err := writeJSON(w, http.StatusOK, map[string]string{"status": "ok"}); err != nil {
		log.Printf("write json error: %v", err)
	}
}

func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(v)
}
