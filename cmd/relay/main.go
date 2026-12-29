// The relay binds to loopback behind a TLS-terminating reverse proxy.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/adityaaa2306/ShareLocal/internal/tunnel"
)

func main() {
	domain := os.Getenv("SHARELOCAL_DOMAIN")
	if domain == "" {
		domain = "sharelocal.dev"
	}
	s := &http.Server{
		Addr: "127.0.0.1:8080",
		Handler: tunnel.NewRelay(domain, os.Getenv("SHARELOCAL_TOKEN")),
		ReadHeaderTimeout: 5*time.Second,
		IdleTimeout: 60*time.Second,
		MaxHeaderBytes: 64 << 10,
	}
	log.Printf("Serving *.%s on %s behind HTTPS", domain, s.Addr)
	log.Fatal(s.ListenAndServe())
}
