package models

type CategoryStat struct {
	CategoryName string  `json:"category_name"`
	Total        float64 `json:"total"`
}

type MonthStat struct {
	Month string  `json:"month"`
	Total float64 `json:"total"`
}