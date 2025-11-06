package router

import (
	"bytes"
	"encoding/json"
	"events-service/internal/handlers"
	"net/http"
)

func NewRouter(server *handlers.Server) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1", server.GetEventsHandler)
	mux.HandleFunc("/v1/start", server.StartEventHandler)
	mux.HandleFunc("/v1/finish", server.FinishEventHandler)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cw := newCaptureWriter(w)
		mux.ServeHTTP(cw, r)
		if cw.status == 0 {
			cw.status = http.StatusOK
		}
		if cw.status == http.StatusNotFound {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{"message": "Not found"})
			return
		}
		for k, vv := range cw.header {
			for _, v := range vv {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(cw.status)
		_, _ = w.Write(cw.buf.Bytes())
	})

	return LoggingMiddleware(handler)
}

type captureWriter struct {
	orig   http.ResponseWriter
	status int
	header http.Header
	buf    bytes.Buffer
}

func newCaptureWriter(w http.ResponseWriter) *captureWriter {
	return &captureWriter{orig: w, header: make(http.Header)}
}

func (c *captureWriter) Header() http.Header         { return c.header }
func (c *captureWriter) WriteHeader(status int)      { c.status = status }
func (c *captureWriter) Write(p []byte) (int, error) { return c.buf.Write(p) }
