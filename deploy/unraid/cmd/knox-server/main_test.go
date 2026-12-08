package main

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestLANBoundary(t *testing.T) {
	allowed := []netip.Prefix{netip.MustParsePrefix("192.168.1.0/24"), netip.MustParsePrefix("127.0.0.1/32")}
	handler := lanAccess(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }), allowed)
	cases := []struct {
		name, remote, origin, forwarded string
		status                          int
	}{
		{"LAN without login", "192.168.1.42:12000", "", "", 204},
		{"health loopback", "127.0.0.1:12000", "", "", 204},
		{"external address", "203.0.113.9:12000", "", "", 403},
		{"spoofed forwarded address", "203.0.113.9:12000", "", "192.168.1.42", 403},
		{"external browser origin", "192.168.1.42:12000", "https://untrusted.example", "", 403},
		{"same origin", "192.168.1.42:12000", "https://192.168.1.176:9443", "", 204},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "https://192.168.1.176:9443/v0/keys/", nil)
			r.RemoteAddr = c.remote
			r.Header.Set("Origin", c.origin)
			r.Header.Set("X-Forwarded-For", c.forwarded)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != c.status {
				t.Fatalf("got %d, want %d", w.Code, c.status)
			}
		})
	}
}
