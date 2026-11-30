package repository

import (
	"database/sql"
	"strings"
	"time"

	"expenses/models"
)

type ExpenseRepository struct {
	db *sql.DB
}

func NewExpenseRepository(db *sql.DB) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

type Filter struct {
	CategoryID int64
	DateFrom   time.Time
	DateTo     time.Time
}

func (r *ExpenseRepository) Create(userID int64, e models.Expense) (int64, error) {
	res, err := r.db.Exec(
		`INSERT INTO expenses (amount, description, date, category_id, user_id)
		 VALUES (?, ?, ?, ?, ?)`,
		e.Amount, e.Description, e.Date.Format("2006-01-02"),
		nullableID(e.CategoryID), userID,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *ExpenseRepository) GetAll(userID int64, f Filter) ([]models.Expense, error) {
	query := `
		SELECT e.id, e.amount, e.description, e.date,
		       COALESCE(e.category_id, 0),
		       COALESCE(c.name, '')
		FROM expenses e
		LEFT JOIN categories c ON c.id = e.category_id
		WHERE e.user_id = ?
	`
	args := []any{userID}

	if f.CategoryID > 0 {
		query += " AND e.category_id = ?"
		args = append(args, f.CategoryID)
	}
	if !f.DateFrom.IsZero() {
		query += " AND e.date >= ?"
		args = append(args, f.DateFrom.Format("2006-01-02"))
	}
	if !f.DateTo.IsZero() {
		query += " AND e.date <= ?"
		args = append(args, f.DateTo.Format("2006-01-02"))
	}
	query += " ORDER BY e.date DESC, e.id DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Expense
	for rows.Next() {
		var (
			e    models.Expense
			date string
		)
		if err := rows.Scan(&e.ID, &e.Amount, &e.Description, &date,
			&e.CategoryID, &e.CategoryName); err != nil {
			return nil, err
		}
		e.Date, err = time.Parse("2006-01-02", date)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

func (r *ExpenseRepository) GetByID(userID, id int64) (models.Expense, error) {
	var (
		e    models.Expense
		date string
	)
	err := r.db.QueryRow(`
		SELECT e.id, e.amount, e.description, e.date,
		       COALESCE(e.category_id, 0),
		       COALESCE(c.name, '')
		FROM expenses e
		LEFT JOIN categories c ON c.id = e.category_id
		WHERE e.id = ? AND e.user_id = ?`, id, userID,
	).Scan(&e.ID, &e.Amount, &e.Description, &date, &e.CategoryID, &e.CategoryName)
	if err != nil {
		return models.Expense{}, err
	}
	e.Date, err = time.Parse("2006-01-02", date)
	return e, err
}

func (r *ExpenseRepository) Update(userID int64, e models.Expense) error {
	_, err := r.db.Exec(
		`UPDATE expenses SET amount = ?, description = ?, date = ?, category_id = ?
		 WHERE id = ? AND user_id = ?`,
		e.Amount, e.Description, e.Date.Format("2006-01-02"),
		nullableID(e.CategoryID), e.ID, userID,
	)
	return err
}

func (r *ExpenseRepository) Delete(userID, id int64) error {
	_, err := r.db.Exec(
		`DELETE FROM expenses WHERE id = ? AND user_id = ?`, id, userID,
	)
	return err
}

func nullableID(id int64) any {
	if id <= 0 {
		return nil
	}
	return id
}

var _ = strings.Contains