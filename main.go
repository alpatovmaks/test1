package main

import (
	"log"
	"net/http"

	"expenses/handlers"
	"expenses/repository"
	"expenses/storage"
)

func main() {
	db, err := storage.Open("expenses.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := repository.NewExpenseRepository(db)
	catRepo := repository.NewCategoryRepository(db)
	userRepo := repository.NewUserRepository(db)
	sessRepo := repository.NewSessionRepository(db)
	statsRepo := repository.NewStatsRepository(db)

	h := handlers.New(repo, catRepo)
	auth := handlers.NewAuthHandler(userRepo, sessRepo)
	statsHandler := handlers.NewStatsHandler(statsRepo)

	// Хелперы для оборачивания middleware
	protected := func(fn http.HandlerFunc) http.HandlerFunc {
		return handlers.RecoverMiddleware(
			handlers.LoggingMiddleware(
				handlers.AuthMiddleware(sessRepo, fn),
			),
		)
	}
	public := func(fn http.HandlerFunc) http.HandlerFunc {
		return handlers.RecoverMiddleware(handlers.LoggingMiddleware(fn))
	}

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Публичные (но с редиректом, если уже вошёл)
	http.HandleFunc("/login", public(handlers.OptionalAuth(sessRepo, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			auth.Login(w, r)
			return
		}
		auth.LoginForm(w, r)
	})))
	http.HandleFunc("/register", public(handlers.OptionalAuth(sessRepo, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			auth.Register(w, r)
			return
		}
		auth.RegisterForm(w, r)
	})))
	http.HandleFunc("/logout", public(auth.Logout))

	// Защищённые
	http.HandleFunc("/stats", protected(statsHandler.StatsPageHandler))
	http.HandleFunc("/api/stats/by-category", protected(statsHandler.APICategoryHandler))
	http.HandleFunc("/api/stats/by-month", protected(statsHandler.APIMonthHandler))
	http.HandleFunc("/", protected(h.ListHandler))
	http.HandleFunc("/add", protected(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			h.AddHandler(w, r)
			return
		}
		h.AddFormHandler(w, r)
	}))
	http.HandleFunc("/edit", protected(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			h.EditHandler(w, r)
			return
		}
		h.EditFormHandler(w, r)
	}))
	http.HandleFunc("/delete", protected(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			h.DeleteHandler(w, r)
			return
		}
		h.DeleteConfirmHandler(w, r)
	}))

	log.Println("Сервер запущен: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}