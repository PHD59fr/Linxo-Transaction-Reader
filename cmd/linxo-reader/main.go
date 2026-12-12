package main

import (
	"context"
	"log"
	"net"

	"linxo-reader/internal/api"
	"linxo-reader/internal/config"
	"linxo-reader/internal/linxo"
	"linxo-reader/models"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	cfg := config.Load()

	addr := net.JoinHostPort(cfg.Host, cfg.Port)
	log.Printf("Starting bank API on %s (debug=%v)", addr, cfg.Debug)

	fetcher := func(ctx context.Context) ([]models.Transaction, error) {
		return linxo.FetchTransactions(ctx, cfg)
	}

	srv := api.NewServer(cfg, fetcher)
	if err := srv.Run(addr); err != nil {
		log.Fatal(err)
	}
}
