package models

import "time"

type Expense struct {
	ID          int64
	Amount      float64
	Description string
	Date        time.Time
	CategoryID  int64  // 0 = не выбрана
	CategoryName string // заполняется через JOIN
}

type Category struct {
	ID   int64
	Name string
}