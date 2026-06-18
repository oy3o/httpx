package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type dummyResponseWriter struct {
	header http.Header
}

func newDummyResponseWriter() *dummyResponseWriter {
	return &dummyResponseWriter{header: make(http.Header)}
}

func (w *dummyResponseWriter) Header() http.Header {
	return w.header
}

func (w *dummyResponseWriter) Write([]byte) (int, error) {
	return 0, nil
}

func (w *dummyResponseWriter) WriteHeader(statusCode int) {}

func BenchmarkCORSOptions(b *testing.B) {
	mw := CORS(CORSOptions{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders: []string{"Content-Type", "Authorization", "X-Requested-With"},
		AllowCredentials: false,
		MaxAge:           86400,
	})
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	req := httptest.NewRequest("OPTIONS", "/", nil)
	req.Header.Set("Origin", "http://example.com")

	w := newDummyResponseWriter()

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		w.header = make(http.Header)
		handler.ServeHTTP(w, req)
	}
}
