package router

import (
	"log"
	"net/http"
	"time"
)

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := newCaptureWriter(w)

		log.Printf("Started %s %s", r.Method, r.URL.Path)

		next.ServeHTTP(rw, r)

		if rw.status == 0 {
			rw.status = http.StatusOK
		}

		for k, vv := range rw.header {
			for _, v := range vv {
				rw.orig.Header().Add(k, v)
			}
		}

		rw.orig.WriteHeader(rw.status)
		_, _ = rw.orig.Write(rw.buf.Bytes())

		duration := time.Since(start)
		log.Printf("Completed %s %s [%d] in %v", r.Method, r.URL.Path, rw.status, duration)
	})
}
