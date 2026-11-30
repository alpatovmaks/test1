package repository

import (
	"database/sql"
	"time"

	"expenses/models"
)

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(sessionID string, userID int64, ttl time.Duration) error {
	expiresAt := time.Now().Add(ttl).UTC().Format(time.RFC3339)
	_, err := r.db.Exec(
		`INSERT INTO sessions (session_id, user_id, expires_at) VALUES (?, ?, ?)`,
		sessionID, userID, expiresAt,
	)
	return err
}

// GetUser — возвращает пользователя по session_id, если сессия валидна
func (r *SessionRepository) GetUser(sessionID string) (models.User, error) {
	var (
		u         models.User
		expiresAt string
	)
	err := r.db.QueryRow(`
		SELECT u.id, u.email, u.password_hash, s.expires_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.session_id = ?`, sessionID,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &expiresAt)
	if err != nil {
		return models.User{}, err
	}

	exp, err := time.Parse(time.RFC3339, expiresAt)
	if err != nil {
		return models.User{}, err
	}
	if time.Now().UTC().After(exp) {
		// истекла — удаляем и возвращаем ErrNoRows
		_ = r.Delete(sessionID)
		return models.User{}, sql.ErrNoRows
	}
	return u, nil
}

func (r *SessionRepository) Delete(sessionID string) error {
	_, err := r.db.Exec(`DELETE FROM sessions WHERE session_id = ?`, sessionID)
	return err
}

// Cleanup — удаляет истёкшие сессии (можно вызывать периодически)
func (r *SessionRepository) Cleanup() error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := r.db.Exec(`DELETE FROM sessions WHERE expires_at < ?`, now)
	return err
}