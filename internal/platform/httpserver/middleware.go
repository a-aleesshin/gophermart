package httpserver

import (
	"compress/gzip"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Middleware — стандартная сигнатура HTTP-middleware.
type Middleware func(http.Handler) http.Handler

// writeJSONError — сокращение для случаев, когда сообщения нет и наружу уходит
// только текст статуса (паника, битое тело запроса).
func writeJSONError(w http.ResponseWriter, status int) {
	WriteJSONError(w, status, http.StatusText(status))
}

// Chain оборачивает handler в middleware; первый в списке — внешний.
func Chain(handler http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}

	return handler
}

// Recover ловит панику обработчика, логирует её и отвечает 500. В цепочке
// стоит дважды: снаружи (страховка для middleware) и внутри Gzip — чтобы 500
// ушёл клиенту корректным gzip-потоком, а не 200 с битым телом.
func Recover(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if recovered := recover(); recovered != nil {
					log.Error("паника в обработчике",
						"panic", recovered,
						"method", r.Method,
						"path", r.URL.Path,
					)
					writeJSONError(w, http.StatusInternalServerError)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

// RequestLogger логирует метод, путь, статус, размер и длительность запроса.
func RequestLogger(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(recorder, r)

			log.Info("запрос",
				"method", r.Method,
				"path", r.URL.Path,
				"status", recorder.status,
				"size", recorder.size,
				"duration", time.Since(start).String(),
			)
		})
	}
}

// Gzip распаковывает тело запроса с Content-Encoding: gzip (битое тело — 400)
// и сжимает ответ, если клиент прислал Accept-Encoding: gzip.
func Gzip(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.Header.Get("Content-Encoding"), "gzip") {
			reader, err := gzip.NewReader(r.Body)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest)

				return
			}
			defer reader.Close()

			r.Body = reader
		}

		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)

			return
		}

		writer := gzip.NewWriter(w)
		defer writer.Close()

		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Del("Content-Length")

		next.ServeHTTP(gzipResponseWriter{ResponseWriter: w, writer: writer}, r)
	})
}

type gzipResponseWriter struct {
	http.ResponseWriter
	writer *gzip.Writer
}

func (w gzipResponseWriter) Write(b []byte) (int, error) {
	return w.writer.Write(b)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	size   int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	size, err := r.ResponseWriter.Write(b)
	r.size += size

	return size, err
}
