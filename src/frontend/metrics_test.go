package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHomeRequestMetric(t *testing.T) {
	metrics := &frontendMetrics{}
	handlerCalled := 0

	homeHandler := metrics.countHome(func(w http.ResponseWriter, req *http.Request) {
		handlerCalled++
		w.WriteHeader(http.StatusOK)
	})

	for _, method := range []string{http.MethodGet, http.MethodHead} {
		request := httptest.NewRequest(method, "/", nil)
		response := httptest.NewRecorder()

		homeHandler.ServeHTTP(response, request)

		if response.Code != http.StatusOK {
			t.Fatalf("%s request returned status %d", method, response.Code)
		}
	}

	if handlerCalled != 2 {
		t.Fatalf("home handler called %d times; want 2", handlerCalled)
	}

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	metrics.serveMetrics(response, request)

	if !strings.Contains(response.Body.String(), "frontend_home_requests_total 2\n") {
		t.Fatalf("unexpected metrics output: %s", response.Body.String())
	}
}
