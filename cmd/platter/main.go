package main

import (
	"crypto/tls"
	"github.com/jkulton/platter/internal/auth"
	"github.com/jkulton/platter/internal/files"
	"github.com/jkulton/platter/internal/options"
	"log"
	"net"
	"net/http"
	"time"
)

func main() {
	options := options.ParseOptions()

	var root http.FileSystem = http.Dir(options.Directory)
	if !options.Hidden {
		root = files.HideDotfiles(root)
	}

	server := &http.Server{
		// JoinHostPort adds the brackets IPv6 addresses need, e.g. [::1]:8000.
		Addr:    net.JoinHostPort(options.Address, options.Port),
		Handler: auth.AuthMiddleware(http.FileServer(root), options.Auth),
		// Bound how long a client may take to send headers and how long idle
		// connections stay open, so slow clients can't tie up the server. There
		// is no write timeout because it would cut off large downloads.
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	scheme := "http"
	if options.TLS() {
		// Load the certificate up front so a bad path or key fails before we
		// announce that we're serving.
		cert, err := tls.LoadX509KeyPair(options.CertFile, options.KeyFile)
		if err != nil {
			log.Fatalf("loading TLS certificate: %v", err)
		}
		server.TLSConfig = &tls.Config{Certificates: []tls.Certificate{cert}}
		scheme = "https"
	}

	log.Printf("Serving files from %s at %s://%s\n", options.Directory, scheme, server.Addr)

	if options.TLS() {
		// The certificate is already in server.TLSConfig, so no paths are needed here.
		log.Fatal(server.ListenAndServeTLS("", ""))
	}
	log.Fatal(server.ListenAndServe())
}
