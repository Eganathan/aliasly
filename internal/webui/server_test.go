package webui

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLocalOnly(t *testing.T) {
	handler := localOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	cases := []struct {
		method, host, origin string
		want                 int
	}{
		{"GET", "127.0.0.1:5000", "", 200},
		{"POST", "127.0.0.1:5000", "http://127.0.0.1:5000", 200},
		{"POST", "127.0.0.1:5000", "https://example.com", 403},
		{"POST", "127.0.0.1:5000", "null", 403},
		{"GET", "example.com:5000", "", 403},
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, "/api/aliases", nil)
		r.Host = c.host
		if c.origin != "" {
			r.Header.Set("Origin", c.origin)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s host=%s origin=%s: got %d, want %d", c.method, c.host, c.origin, w.Code, c.want)
		}
	}
}
