package handlers

import (
	"encoding/json"
	"log"
	"math"
	"net/http"
	"sort"
	"strconv"
	"time"
)

// ---------- JSON-помощники ----------

type apiError struct {
	Error string `json:"error"`
}

// writeJSON отдаёт данные как JSON с правильным Content-Type.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("ошибка кодирования JSON:", err)
	}
}

// RequireAuthAPI — то же, что RequireAuth, но для API: вместо redirect на HTML-страницу
// возвращает 401 и JSON, который JavaScript сможет обработать.
func (h *Handler) RequireAuthAPI(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := UserFromContext(r.Context()); !ok {
			writeJSON(w, http.StatusUnauthorized, apiError{"требуется вход"})
			return
		}
		next(w, r)
	})
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

// ---------- HTML-страница ----------

// GET /stats — сама страница; данные для графиков она подгрузит через fetch.
func (h *Handler) StatsPage(w http.ResponseWriter, r *http.Request) {
	years, err := h.expenses.Years(currentUserID(r))
	if err != nil {
		h.serverError(w, r, err)
		return
	}
	cur := time.Now().Year()
	hasCur := false
	for _, y := range years {
		if y == cur {
			hasCur = true
		}
	}
	if !hasCur {
		years = append(years, cur)
		sort.Sort(sort.Reverse(sort.IntSlice(years)))
	}
	h.render(w, r, http.StatusOK, "stats.html", map[string]any{
		"Title": "Статистика",
		"Years": years,
		"Year":  cur,
	})
}

// ---------- JSON API ----------

type categoryStatsResponse struct {
	From  string  `json:"from,omitempty"`
	To    string  `json:"to,omitempty"`
	Total float64 `json:"total"`
	Items any     `json:"items"`
}

// GET /api/stats/by-category?from=2025-01-01&to=2025-12-31
func (h *Handler) APIStatsByCategory(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	from, to := q.Get("from"), q.Get("to")

	for _, d := range []string{from, to} {
		if d == "" {
			continue
		}
		if _, err := time.Parse(dateLayout, d); err != nil {
			writeJSON(w, http.StatusBadRequest, apiError{"даты должны быть в формате ГГГГ-ММ-ДД"})
			return
		}
	}
	if from != "" && to != "" && from > to {
		writeJSON(w, http.StatusBadRequest, apiError{"дата «с» позже даты «по»"})
		return
	}

	items, err := h.expenses.SumByCategory(currentUserID(r), from, to)
	if err != nil {
		log.Println("статистика по категориям:", err)
		writeJSON(w, http.StatusInternalServerError, apiError{"внутренняя ошибка сервера"})
		return
	}

	// складываем уже агрегированные строки (их не больше числа категорий)
	var total float64
	for _, it := range items {
		total += it.Total
	}
	writeJSON(w, http.StatusOK, categoryStatsResponse{
		From: from, To: to, Total: round2(total), Items: items,
	})
}

type monthStatsResponse struct {
	Year  int     `json:"year"`
	Total float64 `json:"total"`
	Items any     `json:"items"`
}

// GET /api/stats/by-month?year=2025
func (h *Handler) APIStatsByMonth(w http.ResponseWriter, r *http.Request) {
	year := time.Now().Year()
	if s := r.URL.Query().Get("year"); s != "" {
		y, err := strconv.Atoi(s)
		if err != nil || y < 1900 || y > 2100 {
			writeJSON(w, http.StatusBadRequest, apiError{"некорректный год"})
			return
		}
		year = y
	}

	items, err := h.expenses.SumByMonth(currentUserID(r), year)
	if err != nil {
		log.Println("статистика по месяцам:", err)
		writeJSON(w, http.StatusInternalServerError, apiError{"внутренняя ошибка сервера"})
		return
	}

	var total float64
	for _, it := range items {
		total += it.Total
	}
	writeJSON(w, http.StatusOK, monthStatsResponse{Year: year, Total: round2(total), Items: items})
}
