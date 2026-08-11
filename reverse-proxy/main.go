package main

import (
	"crypto/tls"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

var (
	backends []*Backend // defined in health.go
	counter  uint64
)

func main() {
	// Read backend URLs from env: BACKENDS=http://host1:port,http://host2:port
	raw := os.Getenv("BACKENDS")
	if raw == "" {
		raw = "http://backend-a:9001,http://backend-b:9002,http://backend-c:9003"
	}

	for _, addr := range strings.Split(raw, ",") {
		u, err := url.Parse(strings.TrimSpace(addr))
		if err != nil {
			log.Fatalf("invalid backend URL %q: %v", addr, err)
		}
		backends = append(backends, &Backend{url: u, alive: true})
		log.Printf("[init] registered backend: %s", u.Host)
	}

	// Read health check interval from env: HEALTH_INTERVAL=5s
	interval := os.Getenv("HEALTH_INTERVAL")
	if interval == "" {
		interval = "5s"
	}
	checkInterval, err := time.ParseDuration(interval)
	if err != nil {
		log.Fatalf("invalid HEALTH_INTERVAL %q: %v", interval, err)
	}

	// Start background health checks (defined in health.go)
	startHealthChecks(backends, checkInterval)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Try each backend in round-robin order, skip dead ones
		for range backends {
			i := atomic.AddUint64(&counter, 1)
			b := backends[i%uint64(len(backends))]

			if !b.isAlive() {
				log.Printf("[lb] skipping %s (down)", b.url.Host)
				continue
			}

			log.Printf("[lb] forwarding to %s", b.url.Host)
			proxy := httputil.NewSingleHostReverseProxy(b.url)
			proxy.ServeHTTP(w, r)
			return
		}

		http.Error(w, "no backends available", http.StatusServiceUnavailable)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// TLS Termination: start HTTPS on :8443 using a self-signed cert (defined in tls.go)
	// Client speaks HTTPS → load balancer decrypts → forwards plain HTTP to backends
	go func() {
		cert, err := generateSelfSignedCert()
		if err != nil {
			log.Fatalf("failed to generate TLS cert: %v", err)
		}
		tlsServer := &http.Server{
			Addr:      ":8443",
			TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}},
		}
		log.Println("load balancer (HTTPS) listening on :8443")
		log.Fatal(tlsServer.ListenAndServeTLS("", "")) // cert already in TLSConfig
	}()

	log.Printf("load balancer (HTTP) listening on :%s", port)
	http.ListenAndServe(":"+port, nil)
}
