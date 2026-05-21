package limiter

import (
	"log/slog"
	"sync"
	"time"

	"github.com/GunnamDeekshitha/flashcrowd-api-protector/internal/config"
)

// AdaptiveManager manages client rate limiters and adjusts limits based on global traffic.
type AdaptiveManager struct {
	mu            sync.RWMutex
	clients       map[string]*TokenBucket
	premiumClients    map[string]bool // Whitelisted clients with priority access
	metrics       *Metrics
	cfg           *config.Config
	
	globalRequestRate float64 // Moving average of total requests per second
	lastTick          time.Time
	requestsInTick    int
	tickMu            sync.Mutex
	
	currentLimit float64
}

// NewAdaptiveManager creates a new manager.
func NewAdaptiveManager(metrics *Metrics, cfg *config.Config) *AdaptiveManager {
	am := &AdaptiveManager{
		clients:      make(map[string]*TokenBucket),
		premiumClients:   map[string]bool{"vip-token-123": true},
		metrics:      metrics,
		cfg:          cfg,
		lastTick:     time.Now(),
		currentLimit: cfg.NormalRate,
	}
	
	am.metrics.SetActiveLimit(uint64(cfg.NormalRate))
	
	// Start the background monitoring routine
	go am.monitorTraffic()
	
	// Start background cleanup routine for stale clients
	go am.cleanupStaleClients()
	
	return am
}

// Allow checks if the client with the given ID is allowed to make a request.
func (am *AdaptiveManager) Allow(clientID string) bool {
	am.metrics.IncTotal()
	
	// Track global traffic for adaptive logic
	am.tickMu.Lock()
	am.requestsInTick++
	am.tickMu.Unlock()

	bucket := am.getClientBucket(clientID)
	
	if bucket.Allow() {
		am.metrics.IncAllowed()
		return true
	}
	
	am.metrics.IncBlocked()
	return false
}

// getClientBucket retrieves an existing bucket or creates a new one.
func (am *AdaptiveManager) getClientBucket(clientID string) *TokenBucket {
	am.mu.RLock()
	bucket, exists := am.clients[clientID]
	am.mu.RUnlock()

	if exists {
		return bucket
	}

	am.mu.Lock()
	defer am.mu.Unlock()
	// Double-check locking
	if bucket, exists := am.clients[clientID]; exists {
		return bucket
	}
	
	// Check if this is a premium client
	limit := am.currentLimit
	if am.premiumClients[clientID] {
		limit = am.cfg.NormalRate // Premium clients never get throttled below normal
	}
	
	// Initialize new bucket with the current active limit
	bucket = NewTokenBucket(limit, limit)
	am.clients[clientID] = bucket
	return bucket
}

// monitorTraffic periodically evaluates global traffic and adjusts limits.
func (am *AdaptiveManager) monitorTraffic() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		am.tickMu.Lock()
		reqs := am.requestsInTick
		am.requestsInTick = 0
		am.tickMu.Unlock()

		am.globalRequestRate = float64(reqs)

		// Adaptive Logic Thresholds
		if am.globalRequestRate > am.cfg.SpikeThreshold {
			if am.currentLimit != am.cfg.SpikeRate {
				slog.Warn("SPIKE DETECTED: Throttling clients", 
					"global_rate", am.globalRequestRate, 
					"new_limit", am.cfg.SpikeRate)
				am.adjustAllLimits(am.cfg.SpikeRate)
			}
		} else if am.globalRequestRate < am.cfg.RecoveryThreshold {
			if am.currentLimit != am.cfg.NormalRate {
				slog.Info("TRAFFIC NORMALIZED: Relaxing client limits", 
					"global_rate", am.globalRequestRate, 
					"new_limit", am.cfg.NormalRate)
				am.adjustAllLimits(am.cfg.NormalRate)
			}
		}
	}
}

// adjustAllLimits updates the capacity and refill rate for all active clients.
func (am *AdaptiveManager) adjustAllLimits(newLimit float64) {
	am.mu.Lock()
	am.currentLimit = newLimit
	am.metrics.SetActiveLimit(uint64(newLimit))
	
	for clientID, bucket := range am.clients {
		if am.premiumClients[clientID] {
			bucket.UpdateLimit(am.cfg.NormalRate, am.cfg.NormalRate) // Premium clients maintain high limits
		} else {
			bucket.UpdateLimit(newLimit, newLimit)
		}
	}
	am.mu.Unlock()
}

// cleanupStaleClients periodically removes clients that haven't made requests recently.
func (am *AdaptiveManager) cleanupStaleClients() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	staleThreshold := 5 * time.Minute

	for range ticker.C {
		now := time.Now()
		am.mu.Lock()
		for clientID, bucket := range am.clients {
			if now.Sub(bucket.LastAccess()) > staleThreshold {
				delete(am.clients, clientID)
			}
		}
		am.mu.Unlock()
	}
}
