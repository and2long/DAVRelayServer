package main

import (
	"log"
	"net/http"
	"os"

	"davrelayserver/internal/config"
	webdavhttp "davrelayserver/internal/http"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	logger := log.New(os.Stdout, "", log.LstdFlags)
	handler := webdavhttp.NewRouter(cfg, logger)

	srv := &http.Server{
		Addr:         cfg.Listen,
		Handler:      handler,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	logger.Printf("listening on %s mount=%s root=%s", cfg.Listen, cfg.Mount, cfg.Root)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
