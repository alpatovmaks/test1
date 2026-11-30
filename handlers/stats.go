package handlers

import (
	"encoding/json"
	"html/template"
	"net/http"
	"time"

	"expenses/repository"
)

var statsTmpl = template.Must(template.ParseFiles(
	"templates/layout.html",
	"templates/stats.html",
))

type StatsHandler struct {
	statsRepo *repository.StatsRepository
}

func NewStatsHandler(statsRepo *repository.StatsRepository) *StatsHandler {
	return &StatsHandler{statsRepo: statsRepo}
}

// StatsPageHandler — GET /stats
func (h *StatsHandler) StatsPageHandler(w http.ResponseWriter, r *http.Request) {
	user := UserFromCtx(r)
	render(w, statsTmpl, map[string]any{
		"Title":       "Статистика",
		"User":        user,
		"CurrentYear": time.Now().Year(), 
	})
}

// APICategoryHandler — GET /api/stats/by-category
func (h *StatsHandler) APICategoryHandler(w http.ResponseWriter, r *http.Request) {
	user := UserFromCtx(r)
	
	// Простой парсинг дат из query-параметров (опционально)
	q := r.URL.Query()
	var from, to time.Time
	if f := q.Get("from"); f != "" {
		from, _ = time.Parse("2006-01-02", f)
	}
	if t := q.Get("to"); t != "" {
		to, _ = time.Parse("2006-01-02", t)
	}

	stats, err := h.statsRepo.GetByCategory(user.ID, from, to)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(stats)
}

// APIMonthHandler — GET /api/stats/by-month
func (h *StatsHandler) APIMonthHandler(w http.ResponseWriter, r *http.Request) {
	user := UserFromCtx(r)
	
	stats, err := h.statsRepo.GetByMonth(user.ID, time.Now().Year())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(stats)
}