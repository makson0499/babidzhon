package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"runtime/debug"
	"time"

	"expense-tracker/internal/models"
	"expense-tracker/internal/storage"
)

const sessionCookie = "session_id"

// ---------- контекст пользователя (этап 5) ----------

type contextKey struct{}

var userKey = contextKey{}

func withUser(ctx context.Context, u models.User) context.Context {
	return context.WithValue(ctx, userKey, u)
}

func UserFromContext(ctx context.Context) (models.User, bool) {
	u, ok := ctx.Value(userKey).(models.User)
	return u, ok
}

func currentUserID(r *http.Request) int {
	u, _ := UserFromContext(r.Context())
	return u.ID
}

func (h *Handler) LoadUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err == nil && c.Value != "" {
			u, err := h.sessions.GetUser(c.Value)
			switch {
			case err == nil:
				r = r.WithContext(withUser(r.Context(), u))
			case errors.Is(err, storage.ErrNotFound):
				clearSessionCookie(w)
			default:
				log.Println("ошибка проверки сессии:", err)
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) RequireAuth(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := UserFromContext(r.Context()); !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	})
}

// ---------- логирование (этап 7) ----------

// statusRecorder запоминает код ответа и размер тела.
// Сам http.ResponseWriter не позволяет узнать, какой статус уже отправлен.
type statusRecorder struct {
	http.ResponseWriter
	status      int
	bytes       int
	wroteHeader bool
}

func (rec *statusRecorder) WriteHeader(code int) {
	if !rec.wroteHeader {
		rec.status = code
		rec.wroteHeader = true
	}
	rec.ResponseWriter.WriteHeader(code)
}

func (rec *statusRecorder) Write(b []byte) (int, error) {
	if !rec.wroteHeader {
		rec.WriteHeader(http.StatusOK) // Write без WriteHeader означает 200
	}
	n, err := rec.ResponseWriter.Write(b)
	rec.bytes += n
	return n, err
}

func (rec *statusRecorder) Unwrap() http.ResponseWriter { return rec.ResponseWriter }

// Logging пишет в консоль метод, путь, статус, время выполнения и размер ответа.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r) // весь остальной путь запроса выполняется здесь

		log.Printf("%-6s %-40s %d %10s %7dB",
			r.Method, r.URL.RequestURI(), rec.status,
			time.Since(start).Round(time.Microsecond), rec.bytes)
	})
}

// ---------- восстановление после паники (этап 7) ----------

// Recover перехватывает панику в любом обработчике ниже по цепочке
// и превращает её в страницу 500 вместо оборванного соединения.
func (h *Handler) Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			if v == http.ErrAbortHandler { // особая «паника», которой net/http прерывает ответ
				panic(v)
			}
			log.Printf("ПАНИКА %s %s: %v\n%s", r.Method, r.URL.Path, v, debug.Stack())
			w.Header().Set("Connection", "close")
			h.renderError(w, r, http.StatusInternalServerError)
		}()
		next.ServeHTTP(w, r)
	})
}
