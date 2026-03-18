package webapp

import (
	"database/sql"

	"github.com/go-webauthn/webauthn/webauthn"
)

// User implements webauthn.User.
type User struct {
	ID          string
	DisplayName string
	Credentials []webauthn.Credential
}

func (u *User) WebAuthnID() []byte                         { return []byte(u.ID) }
func (u *User) WebAuthnName() string                       { return u.DisplayName }
func (u *User) WebAuthnDisplayName() string                { return u.DisplayName }
func (u *User) WebAuthnCredentials() []webauthn.Credential { return u.Credentials }

// UserStore manages users and WebAuthn credentials in PostgreSQL.
type UserStore struct {
	db *sql.DB
}

func NewUserStore(db *sql.DB) *UserStore {
	return &UserStore{db: db}
}

// GetUser returns the single user, or nil if none exists.
func (s *UserStore) GetUser() (*User, error) {
	row := s.db.QueryRow("SELECT id, display_name FROM users LIMIT 1")
	var u User
	if err := row.Scan(&u.ID, &u.DisplayName); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	creds, err := s.getCredentials(u.ID)
	if err != nil {
		return nil, err
	}
	u.Credentials = creds
	return &u, nil
}

// CreateUser creates the initial user.
func (s *UserStore) CreateUser(id, displayName string) (*User, error) {
	_, err := s.db.Exec("INSERT INTO users (id, display_name) VALUES ($1, $2)", id, displayName)
	if err != nil {
		return nil, err
	}
	return &User{ID: id, DisplayName: displayName}, nil
}

// AddCredential stores a WebAuthn credential for a user.
func (s *UserStore) AddCredential(userID string, cred webauthn.Credential) error {
	_, err := s.db.Exec(
		`INSERT INTO webauthn_credentials (id, user_id, public_key, sign_count)
		VALUES ($1, $2, $3, $4)`,
		cred.ID, userID, cred.PublicKey, cred.Authenticator.SignCount,
	)
	return err
}

// UpdateCredentialSignCount updates the sign count after a successful login.
func (s *UserStore) UpdateCredentialSignCount(credID []byte, signCount uint32) error {
	_, err := s.db.Exec("UPDATE webauthn_credentials SET sign_count = $1 WHERE id = $2", signCount, credID)
	return err
}

func (s *UserStore) getCredentials(userID string) ([]webauthn.Credential, error) {
	rows, err := s.db.Query(
		`SELECT id, public_key, sign_count
		 FROM webauthn_credentials WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var creds []webauthn.Credential
	for rows.Next() {
		var c webauthn.Credential
		if err := rows.Scan(&c.ID, &c.PublicKey, &c.Authenticator.SignCount); err != nil {
			return nil, err
		}
		creds = append(creds, c)
	}
	return creds, rows.Err()
}


