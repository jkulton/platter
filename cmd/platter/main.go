package main

import (
	"github.com/jkulton/platter/internal/auth"
	"github.com/jkulton/platter/internal/files"
	"github.com/jkulton/platter/internal/options"
	"log"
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
		Addr:    options.Address + ":" + options.Port,
		Handler: auth.AuthMiddleware(http.FileServer(root), options.Auth),
		// Bound how long a client may take to send headers and how long idle
		// connections stay open, so slow clients can't tie up the server. There
		// is no write timeout because it would cut off large downloads.
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	log.Printf("Serving files from %s at http://%s:%s\n", options.Directory, options.Address, options.Port)
	log.Fatal(server.ListenAndServe())
}
