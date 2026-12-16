package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"linxo-reader/internal/config"
	"linxo-reader/models"
)

// TransactionFetcher is the function signature used to retrieve transactions.
type TransactionFetcher func(ctx context.Context) ([]models.Transaction, error)

// Server is the HTTP API server.
type Server struct {
	cfg     *config.Config
	router  *gin.Engine
	fetcher TransactionFetcher
	cache   *responseCache

	mu       sync.Mutex // guards the three fields below
	inflight *fetchCall
	lastErr  error
	retryAt  time.Time
}

// fetchCall is one upstream fetch, shared by every request waiting for it.
type fetchCall struct {
	done chan struct{} // closed once data and err are set
	data []byte
	err  error
}

// fetchedAtHeader tells when the returned export was fetched. It gets older than
// the cache TTL while upstream fails.
const fetchedAtHeader = "X-Data-Fetched-At"

// How long upstream is left alone after a failed fetch. A rejected login waits
// longer so that the Linxo account does not get locked.
const (
	errorCooldown = time.Minute
	loginCooldown = 15 * time.Minute
)

var errCoolingDown = errors.New("previous fetch failed, retry later")

type cachedResponse struct {
	data      []byte
	createdAt time.Time
}

type responseCache struct {
	ttl     time.Duration
	mu      sync.RWMutex
	entries map[string]cachedResponse
}

func newResponseCache(ttl time.Duration) *responseCache {
	return &responseCache{ttl: ttl, entries: make(map[string]cachedResponse)}
}

func (c *responseCache) get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.entries[key]
	if !ok || time.Since(e.createdAt) > c.ttl {
		return nil, false
	}
	return e.data, true
}

// last returns an entry whatever its age.
func (c *responseCache) last(key string) (cachedResponse, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.entries[key]
	return e, ok
}

func (c *responseCache) set(key string, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = cachedResponse{data: data, createdAt: time.Now()}
}

// NewServer creates and configures the HTTP server.
func NewServer(cfg *config.Config, fetcher TransactionFetcher) *Server {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	// Trust no proxy header: the rate limiter must see the real peer address.
	_ = r.SetTrustedProxies(nil)
	r.Use(apiKeyAuth(cfg.APIKey, newAuthLimiter()))

	s := &Server{
		cfg:     cfg,
		router:  r,
		fetcher: fetcher,
		cache:   newResponseCache(10 * time.Minute),
	}
	s.registerRoutes()
	return s
}

func (s *Server) registerRoutes() {
	s.router.GET("/showbanks", s.handleShowBanks)
	s.router.GET("/health", s.handleHealth)
}

// ServeHTTP exposes the router as an http.Handler for testing.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}

// Run starts an HTTP server with sensible timeouts.
func (s *Server) Run(addr string) error {
	srv := &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 5*time.Minute + 30*time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Listening on %s", addr)
	return srv.ListenAndServe()
}

const cacheKeyTransactions = "transactions"

func (s *Server) handleShowBanks(c *gin.Context) {
	data, retryAfter, err := s.transactions(c.Request.Context())
	// The cache holds the latest successful export: the one just returned, or the
	// one to fall back on after a failure.
	if last, ok := s.cache.last(cacheKeyTransactions); ok {
		c.Header(fetchedAtHeader, last.createdAt.UTC().Format(time.RFC3339))
		data, err = last.data, nil
	}
	switch {
	case errors.Is(err, errCoolingDown):
		c.Header("Retry-After", strconv.Itoa(int(math.Ceil(retryAfter.Seconds()))))
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": publicError(err)})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": publicError(err)})
	default:
		log.Printf("Returning %d transactions", countTransactions(data))
		c.Data(http.StatusOK, "application/json", data)
	}
}

// publicError is what a client may learn about a failure. runFetch logs the rest.
func publicError(err error) string {
	msg := "fetch failed, see the server logs"
	if errors.Is(err, models.ErrLoginFailed) {
		msg = "linxo login failed, see the server logs"
	}
	if errors.Is(err, errCoolingDown) {
		msg += " (retry later)"
	}
	return msg
}

// transactions returns the cached payload, or waits for the shared fetch.
// ctx only bounds the wait: the fetch goes on if this caller gives up.
func (s *Server) transactions(ctx context.Context) ([]byte, time.Duration, error) {
	s.mu.Lock()
	if data, ok := s.cache.get(cacheKeyTransactions); ok {
		s.mu.Unlock()
		return data, 0, nil
	}
	if wait := time.Until(s.retryAt); wait > 0 {
		err := fmt.Errorf("%w: %w", errCoolingDown, s.lastErr)
		s.mu.Unlock()
		return nil, wait, err
	}
	call := s.inflight
	if call == nil {
		call = &fetchCall{done: make(chan struct{})}
		s.inflight = call
		go s.runFetch(context.WithoutCancel(ctx), call)
	}
	s.mu.Unlock()

	select {
	case <-call.done:
		return call.data, 0, call.err
	case <-ctx.Done():
		return nil, 0, ctx.Err()
	}
}

// runFetch performs the upstream fetch and publishes its outcome.
func (s *Server) runFetch(ctx context.Context, call *fetchCall) {
	defer func() {
		// This goroutine is outside gin.Recovery: a panic would stop the process.
		if r := recover(); r != nil {
			log.Printf("panic during fetch: %v\n%s", r, debug.Stack())
			call.data, call.err = nil, errors.New("internal error")
		}

		s.mu.Lock()
		defer s.mu.Unlock()
		if call.err != nil {
			cooldown := errorCooldown
			if errors.Is(call.err, models.ErrLoginFailed) {
				cooldown = loginCooldown
			}
			log.Printf("fetch failed, next attempt in %v: %v", cooldown, call.err)
			s.lastErr, s.retryAt = call.err, time.Now().Add(cooldown)
		} else {
			s.cache.set(cacheKeyTransactions, call.data)
		}
		s.inflight = nil
		close(call.done)
	}()

	items, err := s.fetcher(ctx)
	if err != nil {
		call.err = err
		return
	}
	call.data, call.err = json.Marshal(items)
}

func (s *Server) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func apiKeyAuth(validKey string, limiter *authLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/health" {
			c.Next()
			return
		}
		ip := c.ClientIP()
		if limiter.blocked(ip) {
			c.Header("Retry-After", strconv.Itoa(int(authFailureWindow.Seconds())))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "too many failed attempts"})
			return
		}
		key := c.GetHeader("X-Api-Key")
		if key == "" {
			auth := c.GetHeader("Authorization")
			if strings.HasPrefix(auth, "Bearer ") {
				key = strings.TrimPrefix(auth, "Bearer ")
			}
		}
		if subtle.ConstantTimeCompare([]byte(key), []byte(validKey)) != 1 {
			limiter.fail(ip)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Next()
	}
}

func countTransactions(data []byte) int {
	var items []models.Transaction
	if err := json.Unmarshal(data, &items); err != nil {
		return 0
	}
	return len(items)
}
