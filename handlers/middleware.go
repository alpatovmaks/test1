package handlers

import (
	"context"
	"database/sql"
	"net/http"

	"expenses/models"
	"expenses/repository"
)

type ctxKey string

const userCtxKey ctxKey = "user"

// AuthMiddleware проверяет cookie сессии и кладёт пользователя в контекст.
// Для неавторизованных — редирект на /login.
func AuthMiddleware(sessions *repository.SessionRepository, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := currentUser(r, sessions)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		ctx := context.WithValue(r.Context(), userCtxKey, user)
		next(w, r.WithContext(ctx))
	}
}

// OptionalAuth — для страниц /login и /register: если пользователь уже вошёл,
// редиректим на список трат.
func OptionalAuth(sessions *repository.SessionRepository, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := currentUser(r, sessions); ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func currentUser(r *http.Request, sessions *repository.SessionRepository) (models.User, bool) {
	c, err := r.Cookie("session_id")
	if err != nil || c.Value == "" {
		return models.User{}, false
	}
	u, err := sessions.GetUser(c.Value)
	if err != nil {
		if err != sql.ErrNoRows {
			// прочие ошибки БД — тоже считаем "не авторизован"
		}
		return models.User{}, false
	}
	return u, true
}

// UserFromCtx достаёт пользователя из контекста запроса.
// Гарантированно есть внутри AuthMiddleware.
func UserFromCtx(r *http.Request) models.User {
	u, _ := r.Context().Value(userCtxKey).(models.User)
	return u
}