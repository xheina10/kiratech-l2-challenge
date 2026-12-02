package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type frontendMetrics struct {
	homeRequests atomic.Uint64
}

func (m *frontendMetrics) countHome(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		m.homeRequests.Add(1)
		next(w, req)
	}
}

func (m *frontendMetrics) serveMetrics(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	fmt.Fprintln(w, "# HELP frontend_home_requests_total Total home page GET and HEAD requests.")
	fmt.Fprintln(w, "# TYPE frontend_home_requests_total counter")
	fmt.Fprintf(w, "frontend_home_requests_total %d\n", m.homeRequests.Load())
}
