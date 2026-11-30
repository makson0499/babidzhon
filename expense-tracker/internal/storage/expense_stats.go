package storage

import (
	"fmt"
	"strings"

	"expense-tracker/internal/models"
)

var monthLabels = [12]string{"Янв", "Фев", "Мар", "Апр", "Май", "Июн",
	"Июл", "Авг", "Сен", "Окт", "Ноя", "Дек"}

// SumByCategory — сумма и количество трат пользователя по категориям за период.
// from/to — "YYYY-MM-DD" или "" (без ограничения).
func (r *ExpenseRepository) SumByCategory(userID int, from, to string) ([]models.CategoryStat, error) {
	conds := []string{"e.user_id = ?"}
	args := []any{userID}
	if from != "" {
		conds = append(conds, "e.date >= ?")
		args = append(args, from)
	}
	if to != "" {
		conds = append(conds, "e.date <= ?")
		args = append(args, to)
	}

	query := `
		SELECT COALESCE(c.name, 'Без категории') AS category,
		       ROUND(SUM(e.amount), 2)           AS total,
		       COUNT(*)                          AS cnt
		FROM expenses e
		LEFT JOIN categories c ON c.id = e.category_id
		WHERE ` + strings.Join(conds, " AND ") + `
		GROUP BY e.category_id, c.name
		ORDER BY total DESC`

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.CategoryStat{} // не nil: в JSON будет [], а не null
	for rows.Next() {
		var s models.CategoryStat
		if err := rows.Scan(&s.Category, &s.Total, &s.Count); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

// SumByMonth — суммы трат пользователя по месяцам выбранного года.
// Всегда возвращает 12 элементов: месяцы без трат получают 0.
func (r *ExpenseRepository) SumByMonth(userID, year int) ([]models.MonthStat, error) {
	rows, err := r.db.Query(`
		SELECT CAST(strftime('%m', date) AS INTEGER) AS month,
		       ROUND(SUM(amount), 2)                 AS total,
		       COUNT(*)                              AS cnt
		FROM expenses
		WHERE user_id = ? AND date >= ? AND date <= ?
		GROUP BY month
		ORDER BY month`,
		userID, fmt.Sprintf("%04d-01-01", year), fmt.Sprintf("%04d-12-31", year),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]models.MonthStat, 12)
	for i := range result {
		result[i] = models.MonthStat{Month: i + 1, Label: monthLabels[i]}
	}
	for rows.Next() {
		var m, cnt int
		var total float64
		if err := rows.Scan(&m, &total, &cnt); err != nil {
			return nil, err
		}
		if m >= 1 && m <= 12 {
			result[m-1].Total = total
			result[m-1].Count = cnt
		}
	}
	return result, rows.Err()
}

// Years — годы, за которые у пользователя есть траты (для выпадающего списка).
func (r *ExpenseRepository) Years(userID int) ([]int, error) {
	rows, err := r.db.Query(`
		SELECT DISTINCT CAST(substr(date, 1, 4) AS INTEGER) AS y
		FROM expenses WHERE user_id = ?
		ORDER BY y DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var years []int
	for rows.Next() {
		var y int
		if err := rows.Scan(&y); err != nil {
			return nil, err
		}
		years = append(years, y)
	}
	return years, rows.Err()
}