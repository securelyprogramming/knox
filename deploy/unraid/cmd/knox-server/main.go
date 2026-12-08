package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	gorillacontext "github.com/gorilla/context"
	_ "github.com/lib/pq"
	"github.com/pinterest/knox"
	knoxlog "github.com/pinterest/knox/log"
	"github.com/pinterest/knox/server"
	"github.com/pinterest/knox/server/auth"
	"github.com/pinterest/knox/server/keydb"
)

// The LAN-only deployment intentionally has no per-client Knox authentication.
// Never trust forwarded headers when applying the network boundary.
func lanAccess(next http.Handler, prefixes []netip.Prefix) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			http.Error(w, "Forbidden", 403)
			return
		}
		addr, err := netip.ParseAddr(host)
		allowed := false
		if err == nil {
			for _, p := range prefixes {
				if p.Contains(addr.Unmap()) {
					allowed = true
					break
				}
			}
		}
		if !allowed {
			http.Error(w, "Forbidden", 403)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && origin != "https://"+r.Host {
			http.Error(w, "Cross-origin requests are disabled", 403)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}
func lanPrincipal(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		server.SetPrincipal(r, auth.NewUser("lan-admin", nil))
		next(w, r)
	}
}
func required(path string) []byte {
	b, e := os.ReadFile(path)
	if e != nil {
		log.Fatalf("Cannot read required file %s", path)
	}
	return b
}
func main() {
	base := os.Getenv("KNOX_SECRETS_DIR")
	if base == "" {
		base = "/run/knox"
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(required(base + "/ca.crt")) {
		log.Fatal("Invalid CA certificate")
	}
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		c := &http.Client{Timeout: 4 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS13}}}
		r, e := c.Get("https://127.0.0.1:9443/healthz")
		if e != nil {
			os.Exit(1)
		}
		defer r.Body.Close()
		if r.StatusCode != 200 {
			os.Exit(1)
		}
		return
	}
	key := required(base + "/encryption.key")
	if len(key) != 32 {
		log.Fatal("Encryption key must contain exactly 32 bytes")
	}
	password := strings.TrimSpace(string(required(base + "/postgres-password")))
	dsn := url.URL{Scheme: "postgres", User: url.UserPassword("knox", password), Host: "db:5432", Path: "/knox", RawQuery: "sslmode=disable"}
	db, e := sql.Open("postgres", dsn.String())
	if e != nil {
		log.Fatal("Database configuration failed")
	}
	defer db.Close()
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(5 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if db.PingContext(ctx) != nil {
		log.Fatal("Database unavailable")
	}
	store, e := keydb.NewPostgreSQLDB(db)
	if e != nil {
		log.Fatal("Database initialization failed")
	}
	logger := knoxlog.New(os.Stdout, "", 0)
	logger.SetService("knox-unraid")
	if os.Getenv("KNOX_ALLOW_UNAUTHENTICATED_LAN") != "true" {
		log.Fatal("This deployment requires explicit KNOX_ALLOW_UNAUTHENTICATED_LAN=true")
	}
	var prefixes []netip.Prefix
	for _, cidr := range strings.Split(os.Getenv("KNOX_ALLOWED_CIDRS"), ",") {
		p, e := netip.ParsePrefix(strings.TrimSpace(cidr))
		if e != nil {
			log.Fatal("Invalid or missing allowed network")
		}
		prefixes = append(prefixes, p)
	}
	server.AddDefaultAccess(&knox.Access{Type: knox.User, ID: "lan-admin", AccessType: knox.Admin})
	decorators := []func(http.HandlerFunc) http.HandlerFunc{server.Logger(logger), server.AddHeader("Content-Type", "application/json"), server.AddHeader("X-Content-Type-Options", "nosniff"), lanPrincipal}

	router, e := server.GetRouter(keydb.NewAESGCMCryptor(1, key), store, decorators, nil)
	if e != nil {
		log.Fatal("Router initialization failed")
	}
	mux := http.NewServeMux()
	mux.Handle("/v0/", router)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, "Knox LAN secret service\n\nNo Knox login is required. Every permitted LAN client has administrator access.\nAPI: /v0/keys/\nHealth: /healthz\nCLI instructions: see the local secrets folder README.\n")
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if db.PingContext(ctx) != nil {
			http.Error(w, "unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"status":"ok"}`)
	})
	bounded := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 16<<20)
		mux.ServeHTTP(w, r)
	})
	srv := &http.Server{Addr: ":9443", Handler: gorillacontext.ClearHandler(lanAccess(bounded, prefixes)), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384, TLSConfig: &tls.Config{MinVersion: tls.VersionTLS13, ClientAuth: tls.NoClientCert}}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()
	log.Print("Knox listening on TLS port 9443; permitted LAN clients have unauthenticated administrator access")
	if e = srv.ListenAndServeTLS(base+"/server.crt", base+"/server.key"); e != nil && e != http.ErrServerClosed {
		log.Fatal("TLS server stopped unexpectedly")
	}
}
