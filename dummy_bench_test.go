package httpx

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func BenchmarkErrorPoolZeroingAfterFix(b *testing.B) {
	err := errors.New("a very long and dynamic error message that allocates memory on the heap")

	req := httptest.NewRequest("GET", "/", nil)
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		w := &DummyResponseWriter{h: make(http.Header)}
		Error(w, req, err)
	}
}
