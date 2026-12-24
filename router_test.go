package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRouterPreservesRemoteAddr(test *testing.T) {
	const proxyAddr = "192.0.2.10:12345"
	const path = "/test-connection"
	router := newRouter(&gatewayService{})
	router.Get(path, func(writer http.ResponseWriter, request *http.Request) {
		if request.RemoteAddr != proxyAddr {
			test.Errorf("RemoteAddr = %q, want %q", request.RemoteAddr, proxyAddr)
		}
		writer.WriteHeader(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodGet, path, nil)
	request.RemoteAddr = proxyAddr
	request.Header.Set("X-Forwarded-For", "198.51.100.20")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent {
		test.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
}
