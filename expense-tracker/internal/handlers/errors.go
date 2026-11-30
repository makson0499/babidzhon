package handlers

import (
	"bytes"
	"log"
	"net/http"
	"strings"
)

// renderError рисует страницу ошибки. Намеренно не использует h.render,
// чтобы ошибка в шаблоне не вызвала serverError → renderError → ... по кругу.
func (h *Handler) renderError(w http.ResponseWriter, r *http.Request, status int) {
	page, title := "404.html", "Страница не найдена"
	if status >= 500 {
		page, title = "500.html", "Ошибка сервера"
	}
	data := map[string]any{"Title": title}
	if u, ok := UserFromContext(r.Context()); ok {
		data["User"] = u
	}

	var buf bytes.Buffer
	t, ok := h.templates[page]
	if !ok || t.ExecuteTemplate(&buf, "layout", data) != nil {
		http.Error(w, http.StatusText(status), status) // запасной вариант — простой текст
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

func (h *Handler) notFound(w http.ResponseWriter, r *http.Request) {
	h.renderError(w, r, http.StatusNotFound)
}

// serverError пишет подробности в лог, а пользователю показывает только общую страницу.
func (h *Handler) serverError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("ОШИБКА %s %s: %v", r.Method, r.URL.Path, err)
	h.renderError(w, r, http.StatusInternalServerError)
}

// ---------- перехват стандартного 404 от ServeMux / FileServer ----------

type notFoundInterceptor struct {
	http.ResponseWriter
	h           *Handler
	r           *http.Request
	intercepted bool
}

func (i *notFoundInterceptor) WriteHeader(code int) {
	// http.Error ставит text/plain. Наши шаблоны ставят text/html, их не трогаем.
	if code == http.StatusNotFound && strings.HasPrefix(i.Header().Get("Content-Type"), "text/plain") {
		i.intercepted = true
		i.Header().Del("X-Content-Type-Options")
		i.h.renderError(i.ResponseWriter, i.r, http.StatusNotFound)
		return
	}
	i.ResponseWriter.WriteHeader(code)
}

func (i *notFoundInterceptor) Write(b []byte) (int, error) {
	if i.intercepted {
		return len(b), nil // текст "404 page not found" выбрасываем: страница уже отправлена
	}
	return i.ResponseWriter.Write(b)
}

func (i *notFoundInterceptor) Unwrap() http.ResponseWriter { return i.ResponseWriter }

// NotFoundPages заменяет стандартный текст "404 page not found" HTML-страницей.
func (h *Handler) NotFoundPages(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(&notFoundInterceptor{ResponseWriter: w, h: h, r: r}, r)
	})
}
