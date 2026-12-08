package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"github.com/pinterest/knox"
	"github.com/pinterest/knox/client"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type config struct {
	Host     string `json:"host"`
	Identity string `json:"identity"`
	CA       string `json:"ca"`
	Cert     string `json:"cert"`
	Key      string `json:"key"`
}

func main() {
	home, e := os.UserHomeDir()
	if e != nil {
		log.Fatal("Cannot resolve home directory")
	}
	dir := filepath.Join(home, ".config", "knox")
	path := os.Getenv("KNOX_CONFIG")
	if path == "" {
		path = filepath.Join(dir, "config.json")
	}
	b, e := os.ReadFile(path)
	if e != nil {
		log.Fatal("Cannot read Knox configuration")
	}
	var cfg config
	if json.Unmarshal(b, &cfg) != nil || cfg.Host == "" {
		log.Fatal("Invalid Knox configuration")
	}
	ca, e := os.ReadFile(cfg.CA)
	if e != nil {
		log.Fatal("Cannot read CA certificate")
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(ca) {
		log.Fatal("Invalid CA certificate")
	}
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS13}}
	h := &http.Client{Transport: transport, Timeout: 30 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	cache := filepath.Join(dir, "keys")
	if os.MkdirAll(cache, 0700) != nil {
		log.Fatal("Cannot create private cache")
	}
	cli := knox.NewClient(cfg.Host, h, []knox.AuthHandler{func() (string, string, knox.HTTP) { return "0llan", "lan", nil }}, cache, "unraid-local1")
	login := &client.Command{UsageLine: "login", Short: "show LAN access mode", Run: func(_ *client.Command, _ []string) *client.ErrorStatus {
		fmt.Fprintln(os.Stderr, "No Knox login is required. All permitted LAN clients have administrator access.")
		return nil
	}}
	client.Run(cli, &client.VisibilityParams{Logf: log.Printf, Errorf: log.Printf}, login)
}
