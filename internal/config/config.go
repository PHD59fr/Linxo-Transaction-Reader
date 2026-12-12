package config

import (
	"flag"
	"log"
	"os"
	"strings"
	"time"
)

// Config holds all runtime configuration.
type Config struct {
	Host           string
	Port           string
	APIKey         string
	Debug          bool
	Headless       bool
	LinxoEmail     string
	LinxoPass      string
	ChromeBin      string
	BrowserTimeout time.Duration
}

// Load reads configuration from environment variables and CLI flags.
func Load() *Config {
	return load(os.Args[1:])
}

func load(args []string) *Config {
	// ExitOnError: an unknown flag stops the program, and -h prints the usage.
	fs := flag.NewFlagSet("linxo-reader", flag.ExitOnError)
	debug := fs.Bool("debug", false, "Launch browser visibly (non-headless)")
	port := fs.String("port", "8080", "HTTP listen port")
	host := fs.String("host", envOr("LISTEN_HOST", "127.0.0.1"), "HTTP listen address")
	_ = fs.Parse(args) // never returns an error with ExitOnError
	if fs.NArg() > 0 {
		log.Fatalf("unexpected arguments: %q", fs.Args())
	}

	apiKey := envOr("API_KEY", "")
	if apiKey == "" {
		log.Fatal("API_KEY env var is required")
	}

	linxoEmail := envOr("LINXO_EMAIL", "")
	if linxoEmail == "" {
		log.Fatal("LINXO_EMAIL env var is required")
	}

	// Not trimmed: leading or trailing spaces may be part of the password.
	linxoPass := os.Getenv("LINXO_PASSWORD")
	if linxoPass == "" {
		log.Fatal("LINXO_PASSWORD env var is required")
	}

	return &Config{
		Host:           *host,
		Port:           *port,
		APIKey:         apiKey,
		Debug:          *debug,
		Headless:       !*debug,
		LinxoEmail:     linxoEmail,
		LinxoPass:      linxoPass,
		ChromeBin:      envOr("CHROME_BIN", ""),
		BrowserTimeout: envOrDuration("BROWSER_TIMEOUT", 3*time.Minute),
	}
}

func envOr(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}

func envOrDuration(key string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		log.Printf("warning: invalid duration for %s=%q, using default %v: %v", key, v, fallback, err)
		return fallback
	}
	return d
}
