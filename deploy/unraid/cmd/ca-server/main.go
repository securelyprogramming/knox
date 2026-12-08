// The bootstrap service serves only an explicit public-file allowlist.
package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const caHash = "f8dd696654900011928039fe0335b7b00db1d1e2c2808ea9886af16d40c38cf5"

func validateCA(data []byte) error {
	block, rest := pem.Decode(data)
	if block == nil || block.Type != "CERTIFICATE" || len(bytes.TrimSpace(rest)) != 0 || !bytes.HasPrefix(data, []byte("-----BEGIN CERTIFICATE-----")) {
		return fmt.Errorf("expected exactly one public certificate")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil || !cert.IsCA {
		return fmt.Errorf("invalid CA certificate")
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != caHash {
		return fmt.Errorf("CA does not match pinned deployment fingerprint")
	}
	return nil
}

func allowedPeer(remote string) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	_, lan, _ := net.ParseCIDR("192.168.1.0/24")
	return ip != nil && (ip.IsLoopback() || lan.Contains(ip))
}

func handler(files map[string][]byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
		if !allowedPeer(r.RemoteAddr) {
			http.Error(w, "LAN access only", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "read only", http.StatusMethodNotAllowed)
			return
		}
		if r.URL.RawPath != "" || strings.Contains(r.URL.Path, "..") {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/healthz" {
			w.Header().Set("Content-Type", "text/plain")
			if r.Method == http.MethodGet {
				fmt.Fprintln(w, "ok")
			}
			return
		}
		data, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		contentType := "application/octet-stream"
		if r.URL.Path == "/" {
			contentType = "text/html; charset=utf-8"
		} else if strings.HasSuffix(r.URL.Path, ".sh") || strings.HasSuffix(r.URL.Path, ".ps1") || strings.HasSuffix(r.URL.Path, ".txt") {
			contentType = "text/plain; charset=utf-8"
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Content-Length", fmt.Sprint(len(data)))
		if r.Method == http.MethodGet {
			_, _ = w.Write(data)
		}
	})
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		client := &http.Client{Timeout: 3 * time.Second}
		resp, err := client.Get("http://127.0.0.1:9080/healthz")
		if err != nil {
			os.Exit(1)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		return
	}
	ca, err := os.ReadFile("/public/ca.crt")
	if err != nil || validateCA(ca) != nil {
		log.Fatal("Cannot load pinned public CA")
	}
	files := map[string][]byte{"/ca.crt": ca}
	names := []string{"index.html", "setup-macos.sh", "setup-ubuntu.sh", "setup-windows.ps1", "SHA256SUMS.txt", "knox-darwin-amd64", "knox-darwin-arm64", "knox-linux-amd64", "knox-linux-arm64", "knox-windows-amd64.exe", "knox-windows-arm64.exe"}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join("/assets", name))
		if err != nil {
			log.Fatalf("Missing public asset %s", name)
		}
		path := "/" + name
		if name == "index.html" {
			path = "/"
		}
		files[path] = data
	}
	server := &http.Server{Addr: ":9080", Handler: handler(files), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	log.Print("Public Knox bootstrap service listening on :9080")
	log.Fatal(server.ListenAndServe())
}
