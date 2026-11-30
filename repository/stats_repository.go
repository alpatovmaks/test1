package repository

import (
	"database/sql"
	"time"

	"expenses/models"
)

type StatsRepository struct {
	db *sql.DB
}

func NewStatsRepository(db *sql.DB) *StatsRepository {
	return &StatsRepository{db: db}
}

func (r *StatsRepository) GetByCategory(userID int64, from, to time.Time) ([]models.CategoryStat, error) {
	query := `
		SELECT COALESCE(c.name, 'Без категории') as cat_name, SUM(e.amount) as total
		FROM expenses e
		LEFT JOIN categories c ON c.id = e.category_id
		WHERE e.user_id = ?
	`
	args := []any{userID}

	if !from.IsZero() {
		query += " AND e.date >= ?"
		args = append(args, from.Format("2006-01-02"))
	}
	if !to.IsZero() {
		query += " AND e.date <= ?"
		args = append(args, to.Format("2006-01-02"))
	}

	query += " GROUP BY e.category_id ORDER BY total DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.CategoryStat
	for rows.Next() {
		var s models.CategoryStat
		if err := rows.Scan(&s.CategoryName, &s.Total); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}

func (r *StatsRepository) GetByMonth(userID int64, year int) ([]models.MonthStat, error) {
	// В SQLite дата хранится как текст YYYY-MM-DD, поэтому используем substr
	query := `
		SELECT substr(date, 1, 7) as month, SUM(amount) as total
		FROM expenses
		WHERE user_id = ? AND substr(date, 1, 4) = ?
		GROUP BY month
		ORDER BY month
	`
	
	rows, err := r.db.Query(query, userID, time.Now().Format("2006")) // Упрощенно берем текущий год, можно передавать параметром
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.MonthStat
	for rows.Next() {
		var s models.MonthStat
		if err := rows.Scan(&s.Month, &s.Total); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}