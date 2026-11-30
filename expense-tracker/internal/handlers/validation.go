package handlers

import (
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxAmount         = 10_000_000
	maxDescriptionLen = 200
	minDate           = "2000-01-01"
)

// Сумма: только цифры и не больше двух знаков после точки.
// Регулярное выражение заодно отсекает "NaN", "Inf", "1e5", "-5" и прочее,
// что strconv.ParseFloat принял бы как «число».
var amountRe = regexp.MustCompile(`^\d{1,9}(\.\d{1,2})?$`)

// fieldErrors — ошибки валидации: имя поля → сообщение.
type fieldErrors map[string]string

// add записывает только первую ошибку для поля.
func (e fieldErrors) add(field, msg string) {
	if _, exists := e[field]; !exists {
		e[field] = msg
	}
}

func (e fieldErrors) hasAny() bool { return len(e) > 0 }

// validateAmount проверяет строку суммы и возвращает число.
func validateAmount(raw string, errs fieldErrors) float64 {
	s := strings.ReplaceAll(strings.TrimSpace(raw), " ", "") // "1 250,50" → "1250,50"
	s = strings.Replace(s, ",", ".", 1)                      // "1250,50"  → "1250.50"

	switch {
	case s == "":
		errs.add("amount", "Укажите сумму.")
		return 0
	case strings.HasPrefix(s, "-"):
		errs.add("amount", "Сумма должна быть больше нуля.")
		return 0
	case !amountRe.MatchString(s):
		errs.add("amount", "Введите число, например 250 или 99,90 (не больше двух знаков после запятой).")
		return 0
	}

	v, err := strconv.ParseFloat(s, 64)
	switch {
	case err != nil:
		errs.add("amount", "Некорректная сумма.")
	case v <= 0:
		errs.add("amount", "Сумма должна быть больше нуля.")
	case v > maxAmount:
		errs.add("amount", "Сумма не может превышать 10 000 000 ₽.")
	}
	return v
}

func validateDescription(s string, errs fieldErrors) {
	switch n := utf8.RuneCountInString(s); {
	case n == 0:
		errs.add("description", "Введите описание.")
	case n > maxDescriptionLen:
		errs.add("description", "Описание не длиннее 200 символов (сейчас "+strconv.Itoa(n)+").")
	}
}

func validateDate(s string, errs fieldErrors) time.Time {
	if s == "" {
		errs.add("date", "Укажите дату.")
		return time.Time{}
	}
	d, err := time.Parse(dateLayout, s)
	if err != nil {
		errs.add("date", "Дата должна быть в формате ГГГГ-ММ-ДД.")
		return time.Time{}
	}
	switch {
	case s < minDate:
		errs.add("date", "Дата не может быть раньше 01.01.2000.")
	case s > time.Now().Format(dateLayout):
		errs.add("date", "Дата не может быть в будущем.")
	}
	return d
}
