package main

import (
	"net/http/httptest"
	"testing"
)

func TestPublicBoundary(t *testing.T) {
	h := handler(map[string][]byte{"/ca.crt": []byte("public"), "/setup-macos.sh": []byte("setup")})
	cases := []struct {
		path, peer, method string
		status             int
	}{
		{"/ca.crt", "192.168.1.20:1234", "GET", 200}, {"/setup-macos.sh", "192.168.1.21:1234", "HEAD", 200},
		{"/ca.crt", "10.0.0.2:1234", "GET", 403}, {"/ca.crt", "192.168.2.5:1234", "GET", 403},
		{"/ca.key", "192.168.1.20:1234", "GET", 404}, {"/../secrets/encryption.key", "192.168.1.20:1234", "GET", 404},
		{"/%63a.crt", "192.168.1.20:1234", "GET", 404}, {"/ca.crt", "192.168.1.20:1234", "POST", 405},
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, c.path, nil)
		r.RemoteAddr = c.peer
		r.Header.Set("X-Forwarded-For", "192.168.1.1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.status {
			t.Errorf("%s %s: got %d want %d", c.peer, c.path, w.Code, c.status)
		}
		if w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatal("unexpected CORS")
		}
	}
}
func TestRejectNonPublicCA(t *testing.T) {
	for _, b := range [][]byte{nil, []byte("private key"), []byte("-----BEGIN PRIVATE KEY-----\naA==\n-----END PRIVATE KEY-----")} {
		if validateCA(b) == nil {
			t.Fatal("accepted non-certificate")
		}
	}
}
