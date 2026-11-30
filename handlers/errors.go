package handlers

import (
	"html/template"
	"log"
	"net/http"
)

var errorTmpl = template.Must(template.ParseFiles(
	"templates/layout.html",
	"templates/error.html",
))

// RenderError — рендерит кастомную страницу ошибки с нужным статусом
func RenderError(w http.ResponseWriter, status int, title, message string) {
	w.WriteHeader(status)
	if err := errorTmpl.ExecuteTemplate(w, "layout", map[string]any{
		"Title":   title,
		"Message": message,
	}); err != nil {
		log.Printf("RenderError template error: %v", err)
		// НЕ вызываем http.Error повторно — статус уже отправлен
	}
}

// NotFound — кастомная 404
func NotFound(w http.ResponseWriter, r *http.Request) {
	RenderError(w, http.StatusNotFound, "404 — Страница не найдена",
		"Такой страницы не существует. Возможно, вы ошиблись в адресе.")
}

// InternalError — кастомная 500
func InternalError(w http.ResponseWriter, r *http.Request) {
	RenderError(w, http.StatusInternalServerError, "500 — Внутренняя ошибка",
		"Что-то пошло не так на сервере. Мы уже разбираемся.")
}
