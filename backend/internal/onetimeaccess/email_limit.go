package onetimeaccess

// Plora change (see CHANGES.md, "Per-email limit on login code emails"):
// a user may request at most emailLimitCount login code emails per email address in any emailLimitWindow.
// Upstream only limits these requests per client IP.

import (
	"strings"
	"sync"
	"time"

	"github.com/pocket-id/pocket-id/backend/internal/apperror"
	"github.com/pocket-id/pocket-id/backend/internal/common"
)

const (
	emailLimitCount  = 2
	emailLimitWindow = 10 * time.Minute
	// Past this many tracked addresses, expired entries are pruned on the next request
	emailLimitPruneAt = 10_000
)

// emailLimiter is a sliding-window limiter keyed by email address, kept in memory.
// It counts requests for every address, registered or not, so its answer doesn't reveal whether an address is registered.
type emailLimiter struct {
	mu      sync.Mutex
	sends   map[string][]time.Time
	now     func() time.Time
	enabled func() bool
}

func newEmailLimiter() *emailLimiter {
	return &emailLimiter{
		sends: map[string][]time.Time{},
		now:   time.Now,
		// Off where upstream turns its rate limits off: DISABLE_RATE_LIMITING, and test environments
		enabled: func() bool {
			return !common.EnvConfig.DisableRateLimiting && common.EnvConfig.AppEnv != common.AppEnvTest
		},
	}
}

// allow records a request for the address and returns nil, or, when the limit is reached, an error saying when the next request is allowed
func (l *emailLimiter) allow(email string) error {
	if !l.enabled() {
		return nil
	}

	key := strings.ToLower(strings.TrimSpace(email))
	now := l.now()

	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.sends) > emailLimitPruneAt {
		for k, times := range l.sends {
			if len(recent(times, now)) == 0 {
				delete(l.sends, k)
			}
		}
	}

	times := recent(l.sends[key], now)
	if len(times) >= emailLimitCount {
		l.sends[key] = times
		retryAfter := times[0].Add(emailLimitWindow).Sub(now)
		return apperror.LoginCodeEmailLimit(emailLimitCount, emailLimitWindow).WithRetryAfter(retryAfter)
	}

	l.sends[key] = append(times, now)
	return nil
}

// recent returns the times still inside the window, oldest first
func recent(times []time.Time, now time.Time) []time.Time {
	kept := times[:0]
	for _, t := range times {
		if now.Sub(t) < emailLimitWindow {
			kept = append(kept, t)
		}
	}
	return kept
}
