package main

import (
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"bridge/internal/web"
)

func main() {
	logger := log.New(os.Stderr, "", log.LstdFlags)

	assets, err := fs.Sub(publicFS, "public")
	if err != nil {
		logger.Fatalf("assets: %v", err)
	}

	publicURL := os.Getenv("PUBLIC_URL")
	if publicURL == "" {
		publicURL = "https://puentedevida.lat"
	}

	// DATA_DIR is read and ignored in T0. No visits file is opened.
	_ = os.Getenv("DATA_DIR")

	cfg := web.Config{
		PublicURL:        publicURL,
		TrustFlyClientIP: os.Getenv("FLY_APP_NAME") != "",
		HSTS:             os.Getenv("HSTS") == "1",
		Logger:           logger,
	}

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           web.NewHandler(cfg, assets),
		ReadHeaderTimeout: 10 * time.Second,
	}

	logger.Printf("listening on %s", addr)
	logger.Fatal(srv.ListenAndServe())
}
