package main

import (
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"bridge/internal/web"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "stats" {
		os.Exit(web.RunStats(os.Args[2:], os.Stdout, os.Stderr, os.Getenv("DATA_DIR")))
	}

	logger := log.New(os.Stderr, "", log.LstdFlags)

	assets, err := fs.Sub(publicFS, "public")
	if err != nil {
		logger.Fatalf("assets: %v", err)
	}

	publicURL := os.Getenv("PUBLIC_URL")
	if publicURL == "" {
		publicURL = "https://puentedevida.lat"
	}

	cfg := web.Config{
		PublicURL:        publicURL,
		TrustFlyClientIP: os.Getenv("FLY_APP_NAME") != "",
		HSTS:             os.Getenv("HSTS") == "1",
		Logger:           logger,
		Visits:           openVisits(logger, os.Getenv("DATA_DIR")),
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

// openVisits returns the sink for accepted visit events: stdout, plus the visits
// file when dataDir is set. If the file cannot be opened, it logs loudly and
// keeps stdout recording.
func openVisits(logger *log.Logger, dataDir string) io.Writer {
	if dataDir == "" {
		return os.Stdout
	}
	path := filepath.Join(dataDir, web.VisitsFile)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		logger.Printf("ERROR: visits file not opened, recording to stdout only: %v", err)
		return os.Stdout
	}
	return io.MultiWriter(os.Stdout, f)
}
