package httpx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

type DummyResponse struct {
	Foo string `json:"foo"`
}

func BenchmarkHandlerPoolLeak(b *testing.B) {
	handler := NewHandler(func(ctx context.Context, req *struct{}) (DummyResponse, error) {
		// Provide a string that will be allocated on the heap
		return DummyResponse{Foo: "dynamic string allocation"}, nil
	})

	req := httptest.NewRequest("GET", "/", nil)
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		w := &DummyResponseWriter{h: make(http.Header)}
		handler(w, req)
	}
}
