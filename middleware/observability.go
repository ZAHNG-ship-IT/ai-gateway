package middleware

import (
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type ttftResponseWriter struct {
	http.ResponseWriter
	statusCode  int
	startTime   time.Time
	firstByteAt time.Time
	wroteHeader bool
}

func (w *ttftResponseWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.statusCode = code
		w.wroteHeader = true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *ttftResponseWriter) Write(b []byte) (int, error) {
	if w.firstByteAt.IsZero() && len(b) > 0 {
		w.firstByteAt = time.Now()
	}
	return w.ResponseWriter.Write(b)
}

func (w *ttftResponseWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (w *ttftResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func MaskKey(key string) string {
	if len(key) <= 8 {
		return "***"
	}
	return key[:4] + "..." + key[len(key)-4:]
}

func Observability(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		tw := &ttftResponseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
			startTime:      start,
		}

		next(tw, r)

		totalMs := time.Since(start).Milliseconds()
		var ttftMs int64 = -1
		if !tw.firstByteAt.IsZero() {
			ttftMs = tw.firstByteAt.Sub(start).Milliseconds()
		}

		apiKey := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		slog.Info("proxy request completed",
			"method", r.Method,
			"path", r.URL.Path,
			"status", tw.statusCode,
			"api_key", MaskKey(apiKey),
			"ttft_ms", ttftMs,
			"total_ms", totalMs,
		)
	}
}
