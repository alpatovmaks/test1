package handlers

import (
	"encoding/csv"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

)

// ExportHandler — GET /export
// Отдаёт CSV с тратами текущего пользователя с учётом фильтров
// (те же query-параметры, что и на главной: category, from, to).
func (h *Handler) ExportHandler(w http.ResponseWriter, r *http.Request) {
	user := UserFromCtx(r)
	q := r.URL.Query()

	filter, filterErr := parseFilter(q.Get("category"), q.Get("from"), q.Get("to"))
	if filterErr != "" {
		http.Error(w, filterErr, http.StatusBadRequest)
		return
	}

	expenses, err := h.repo.GetAll(user.ID, filter)
	if err != nil {
		log.Printf("Export GetAll error: %v", err)
		InternalError(w, r)
		return
	}

	filename := fmt.Sprintf("expenses_%s.csv", time.Now().Format("2006-01-02"))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)

	// BOM для корректного открытия кириллицы в Excel
	w.Write([]byte{0xEF, 0xBB, 0xBF})

	cw := csv.NewWriter(w)
	defer cw.Flush()

	// Заголовок
	_ = cw.Write([]string{"ID", "Дата", "Описание", "Категория", "Сумма"})

	var total float64
	for _, e := range expenses {
		cat := e.CategoryName
		if cat == "" {
			cat = "Без категории"
		}
		_ = cw.Write([]string{
			strconv.FormatInt(e.ID, 10),
			e.Date.Format("2006-01-02"),
			e.Description,
			cat,
			fmt.Sprintf("%.2f", e.Amount),
		})
		total += e.Amount
	}

	// Итоговая строка
	_ = cw.Write([]string{"", "", "", "Итого:", fmt.Sprintf("%.2f", total)})
}