package handlers

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"expenses/models"
	"expenses/repository"
)

var listTmpl = template.Must(template.ParseFiles(
	"templates/layout.html",
	"templates/list.html",
))

var formTmpl = template.Must(template.ParseFiles(
	"templates/layout.html",
	"templates/form.html",
))

var deleteTmpl = template.Must(template.ParseFiles(
	"templates/layout.html",
	"templates/delete.html",
))

type Handler struct {
	repo         *repository.ExpenseRepository
	categoryRepo *repository.CategoryRepository
}

func New(repo *repository.ExpenseRepository, categoryRepo *repository.CategoryRepository) *Handler {
	return &Handler{repo: repo, categoryRepo: categoryRepo}
}

func (h *Handler) ListHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		NotFound(w, r)
		return
	}
	user := UserFromCtx(r)
	q := r.URL.Query()

	filter, filterErr := parseFilter(q.Get("category"), q.Get("from"), q.Get("to"))

	expenses, err := h.repo.GetAll(user.ID, filter)
	if err != nil {
		log.Printf("GetAll error: %v", err)
		InternalError(w, r)
		return
	}
	var total float64
	for _, e := range expenses {
		total += e.Amount
	}
	categories, err := h.categoryRepo.GetAll()
	if err != nil {
		log.Printf("GetAll categories error: %v", err)
		InternalError(w, r)
		return
	}

	render(w, listTmpl, map[string]any{
		"Title":          "Список трат",
		"Expenses":       expenses,
		"Total":          total,
		"Categories":     categories,
		"FilterCategory": q.Get("category"),
		"FilterFrom":     q.Get("from"),
		"FilterTo":       q.Get("to"),
		"FilterErr":      filterErr,
		"User":           user,
	})
}

func parseFilter(categoryStr, fromStr, toStr string) (repository.Filter, string) {
	var (
		f   repository.Filter
		msg string
	)
	if categoryStr != "" {
		id, err := strconv.ParseInt(categoryStr, 10, 64)
		if err != nil || id <= 0 {
			msg = "Некорректная категория в фильтре"
		} else {
			f.CategoryID = id
		}
	}
	if fromStr != "" {
		t, err := time.Parse("2006-01-02", fromStr)
		if err != nil {
			msg = "Некорректная дата «от»"
		} else {
			f.DateFrom = t
		}
	}
	if toStr != "" {
		t, err := time.Parse("2006-01-02", toStr)
		if err != nil {
			msg = "Некорректная дата «до»"
		} else {
			f.DateTo = t
		}
	}
	return f, msg
}

func (h *Handler) AddFormHandler(w http.ResponseWriter, r *http.Request) {
	cats, err := h.categoryRepo.GetAll()
	if err != nil {
		log.Printf("AddForm categories error: %v", err)
		InternalError(w, r)
		return
	}
	render(w, formTmpl, map[string]any{
		"Title":      "Добавить трату",
		"Categories": cats,
	})
}

func (h *Handler) AddHandler(w http.ResponseWriter, r *http.Request) {
	user := UserFromCtx(r)
	if err := r.ParseForm(); err != nil {
		h.renderFormError(w, nil, false, 0, "Не удалось разобрать форму")
		return
	}
	e, msg := parseExpenseForm(r)
	if msg != "" {
		h.renderFormError(w, e, false, 0, msg)
		return
	}
	if _, err := h.repo.Create(user.ID, *e); err != nil {
		log.Printf("Create error: %v", err)
		InternalError(w, r)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) EditFormHandler(w http.ResponseWriter, r *http.Request) {
	user := UserFromCtx(r)
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil {
		NotFound(w, r)
		return
	}
	e, err := h.repo.GetByID(user.ID, id)
	if err == sql.ErrNoRows {
		NotFound(w, r)
		return
	}
	if err != nil {
		log.Printf("GetByID error: %v", err)
		InternalError(w, r)
		return
	}
	cats, err := h.categoryRepo.GetAll()
	if err != nil {
		log.Printf("EditForm categories error: %v", err)
		InternalError(w, r)
		return
	}
	render(w, formTmpl, map[string]any{
		"Title":      "Редактировать трату",
		"Expense":    e,
		"Edit":       true,
		"Categories": cats,
	})
}

func (h *Handler) EditHandler(w http.ResponseWriter, r *http.Request) {
	user := UserFromCtx(r)
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil {
		NotFound(w, r)
		return
	}
	e, msg := parseExpenseForm(r)
	if msg != "" {
		h.renderFormError(w, e, true, id, msg)
		return
	}
	e.ID = id
	if err := h.repo.Update(user.ID, *e); err != nil {
		log.Printf("Update error: %v", err)
		InternalError(w, r)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) DeleteConfirmHandler(w http.ResponseWriter, r *http.Request) {
	user := UserFromCtx(r)
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil {
		NotFound(w, r)
		return
	}
	e, err := h.repo.GetByID(user.ID, id)
	if err == sql.ErrNoRows {
		NotFound(w, r)
		return
	}
	if err != nil {
		log.Printf("DeleteConfirm GetByID error: %v", err)
		InternalError(w, r)
		return
	}
	render(w, deleteTmpl, map[string]any{
		"Title":   "Удалить трату",
		"Expense": e,
	})
}

func (h *Handler) DeleteHandler(w http.ResponseWriter, r *http.Request) {
	user := UserFromCtx(r)
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil {
		NotFound(w, r)
		return
	}
	if err := h.repo.Delete(user.ID, id); err != nil {
		log.Printf("Delete error: %v", err)
		InternalError(w, r)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// --- helpers ---

func parseExpenseForm(r *http.Request) (*models.Expense, string) {
	e := &models.Expense{
		Description: strings.TrimSpace(r.FormValue("description")),
	}

	// Сумма
	amountStr := strings.TrimSpace(r.FormValue("amount"))
	if amountStr == "" {
		return e, "Сумма обязательна для заполнения"
	}
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		return e, "Сумма должна быть числом"
	}
	if amount <= 0 {
		return e, "Сумма должна быть больше нуля"
	}
	if amount > 1_000_000_000 {
		return e, "Сумма слишком большая"
	}
	e.Amount = amount

	// Описание
	if e.Description == "" {
		return e, "Описание не может быть пустым"
	}
	if len([]rune(e.Description)) > 200 {
		return e, "Описание не должно превышать 200 символов"
	}

	// Дата
	dateStr := strings.TrimSpace(r.FormValue("date"))
	if dateStr == "" {
		return e, "Дата обязательна для заполнения"
	}
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return e, "Некорректная дата: ожидается формат ГГГГ-ММ-ДД"
	}
	if date.Year() < 1900 || date.Year() > 2100 {
		return e, "Дата должна быть в разумных пределах (1900–2100)"
	}
	e.Date = date

	// Категория
	if cidStr := strings.TrimSpace(r.FormValue("category_id")); cidStr != "" {
		cid, err := strconv.ParseInt(cidStr, 10, 64)
		if err != nil || cid <= 0 {
			return e, "Некорректная категория"
		}
		e.CategoryID = cid
	}
	return e, ""
}

func (h *Handler) renderFormError(w http.ResponseWriter, e *models.Expense, edit bool, id int64, msg string) {
	data := map[string]any{
		"Title": "Добавить трату",
		"Error": msg,
	}
	if edit {
		data["Title"] = "Редактировать трату"
		data["Edit"] = true
		if e != nil {
			e.ID = id
		}
	}
	if e != nil {
		data["Expense"] = e
	}
	if cats, err := h.categoryRepo.GetAll(); err == nil {
		data["Categories"] = cats
	}
	render(w, formTmpl, data)
}

func render(w http.ResponseWriter, tmpl *template.Template, data any) {
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}