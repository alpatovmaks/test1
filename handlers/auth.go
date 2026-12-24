package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"html/template"
	"net/http"
	"strings"
	"time"

	"expenses/repository"

	"golang.org/x/crypto/bcrypt"
)

var loginTmpl = template.Must(template.ParseFiles(
	"templates/layout.html",
	"templates/login.html",
))

var registerTmpl = template.Must(template.ParseFiles(
	"templates/layout.html",
	"templates/register.html",
))


type AuthHandler struct {
	users      *repository.UserRepository
	sessions   *repository.SessionRepository
	sessionTTL time.Duration

}

func NewAuthHandler(users *repository.UserRepository, sessions *repository.SessionRepository, ttl time.Duration) *AuthHandler {
	return &AuthHandler{users: users, sessions: sessions, sessionTTL: ttl}
}

// LoginForm — GET /login
func (h *AuthHandler) LoginForm(w http.ResponseWriter, r *http.Request) {
	render(w, loginTmpl, map[string]any{
		"Title": "Вход",
	})
}

// Login — POST /login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	if email == "" || password == "" {
		render(w, loginTmpl, map[string]any{
			"Title": "Вход",
			"Error": "Заполните email и пароль",
			"Email": email,
		})
		return
	}

	u, err := h.users.GetByEmail(email)
	if err != nil {
		// не разглашаем, что именно неверно
		render(w, loginTmpl, map[string]any{
			"Title": "Вход",
			"Error": "Неверный email или пароль",
			"Email": email,
		})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		render(w, loginTmpl, map[string]any{
			"Title": "Вход",
			"Error": "Неверный email или пароль",
			"Email": email,
		})
		return
	}

	sid := newSessionID()
	if err := h.sessions.Create(sid, u.ID, h.sessionTTL); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sid,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires: time.Now().Add(h.sessionTTL),
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// RegisterForm — GET /register
func (h *AuthHandler) RegisterForm(w http.ResponseWriter, r *http.Request) {
	render(w, registerTmpl, map[string]any{
		"Title": "Регистрация",
	})
}

// Register — POST /register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")
	password2 := r.FormValue("password2")

	showErr := func(msg string) {
		render(w, registerTmpl, map[string]any{
			"Title": "Регистрация",
			"Error": msg,
			"Email": email,
		})
	}

	if email == "" || !strings.Contains(email, "@") {
		showErr("Некорректный email")
		return
	}
	if len(password) < 6 {
		showErr("Пароль должен быть не короче 6 символов")
		return
	}
	if password != password2 {
		showErr("Пароли не совпадают")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	userID, err := h.users.Create(email, string(hash))
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			showErr("Пользователь с таким email уже существует")
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// сразу логиним
	sid := newSessionID()
	if err := h.sessions.Create(sid, userID, h.sessionTTL); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sid,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires: time.Now().Add(h.sessionTTL),
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Logout — POST /logout (можно и GET — для простоты)
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("session_id"); err == nil {
		_ = h.sessions.Delete(c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func newSessionID() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		// fallback — крайне маловероятно
		return "fallback-" + time.Now().Format(time.RFC3339Nano)
	}
	return hex.EncodeToString(b)
}