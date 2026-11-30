package models

// CategoryStat — сумма трат по одной категории.
type CategoryStat struct {
	Category string  `json:"category"`
	Total    float64 `json:"total"`
	Count    int     `json:"count"`
}

// MonthStat — сумма трат за один месяц.
type MonthStat struct {
	Month int     `json:"month"` // 1..12
	Label string  `json:"label"` // "Янв", "Фев", ...
	Total float64 `json:"total"`
	Count int     `json:"count"`
}