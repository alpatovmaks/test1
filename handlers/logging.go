package handlers

import (
	"log"
	"net/http"
	"time"
)

// statusRecorder — обёртка над ResponseWriter, чтобы перехватить статус-код
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// LoggingMiddleware логирует метод, путь, статус и время выполнения
func LoggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next(rec, r)
		log.Printf("%s %s → %d (%v)",
			r.Method, r.URL.Path, rec.status, time.Since(start))
	}
}

// RecoverMiddleware перехватывает паники в обработчиках и возвращает 500
func RecoverMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("PANIC в %s %s: %v", r.Method, r.URL.Path, err)
				RenderError(w, http.StatusInternalServerError,
					"500 — Внутренняя ошибка",
					"Что-то пошло не так на сервере.")
			}
		}()
		next(w, r)
	}
}