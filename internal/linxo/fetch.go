package linxo

import (
	"context"
	"fmt"
	"log"

	"linxo-reader/internal/config"
	"linxo-reader/models"
)

const linxoURL = "https://wwws.linxo.com"

// FetchTransactions logs in, downloads the CSV export and parses it.
func FetchTransactions(ctx context.Context, cfg *config.Config) ([]models.Transaction, error) {
	ctx, cancel := context.WithTimeout(ctx, cfg.FetchTimeout)
	defer cancel()

	return fetch(ctx, linxoURL, cfg.LinxoEmail, cfg.LinxoPass)
}

func fetch(ctx context.Context, baseURL, email, password string) ([]models.Transaction, error) {
	s, err := newSession(baseURL)
	if err != nil {
		return nil, err
	}
	if err := s.login(ctx, email, password); err != nil {
		return nil, fmt.Errorf("login: %w", err)
	}
	csvData, err := s.downloadCSV(ctx)
	if err != nil {
		return nil, fmt.Errorf("download CSV: %w", err)
	}
	log.Printf("Downloaded CSV: %d bytes", len(csvData))

	return ParseTransactions(csvData)
}
