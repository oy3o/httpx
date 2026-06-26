package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// dummyResponseWriter avoids httptest.NewRecorder allocations in benchmarks
type dummyResponseWriter struct {
	header http.Header
}

func (d *dummyResponseWriter) Header() http.Header {
	if d.header == nil {
		d.header = make(http.Header)
	}
	return d.header
}

func (d *dummyResponseWriter) Write([]byte) (int, error) {
	return 0, nil
}

func (d *dummyResponseWriter) WriteHeader(statusCode int) {}

func BenchmarkClientIPNoProxies(b *testing.B) {
	mw := NewClientIPMiddleware(nil)
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.168.1.100:12345"

	w := &dummyResponseWriter{}

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		handler.ServeHTTP(w, req)
	}
}

func BenchmarkClientIPWithProxies(b *testing.B) {
	mw := NewClientIPMiddleware([]string{"192.168.1.0/24"})
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.168.1.100:12345"
	req.Header.Set("X-Forwarded-For", "10.0.0.1, 192.168.1.1")

	w := &dummyResponseWriter{}

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		handler.ServeHTTP(w, req)
	}
}
