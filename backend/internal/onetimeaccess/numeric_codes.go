package onetimeaccess

// Plora change (see CHANGES.md, "Numeric login codes"):
// a login code emailed to a user who asked for it is 6 digits, bound to the browser that asked.
// - Upstream stores a code under the code itself. With only a million 6-digit codes, two users signing in at the
//   same time could get the same one, so a 6-digit code is stored under the code and its device token together.
// - A browser may enter at most codeAttemptsMax wrong codes, then has to request a new code. With at most 2 code
//   emails per address every 10 minutes (email_limit.go), guessing a code is hopeless.

import (
	"sync"
	"time"

	"github.com/pocket-id/pocket-id/backend/internal/apperror"
)

// ploraAdminLoginCodeEmailsDisabled stops admins and API clients from emailing users login codes
const ploraAdminLoginCodeEmailsDisabled = true

const (
	codeAttemptsMax = 5
	// Matches the lifetime of a code a user requests
	codeAttemptsWindow  = 15 * time.Minute
	codeAttemptsPruneAt = 10_000
)

// tokenActorID is the key a code is stored under: the code, plus its device token when it is bound to a browser
func tokenActorID(token string, deviceToken *string) string {
	if deviceToken == nil {
		return token
	}
	return token + *deviceToken
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// codeAttempts counts wrong 6-digit codes per device token, in memory
type codeAttempts struct {
	mu       sync.Mutex
	failures map[string][]time.Time
	now      func() time.Time
}

func newCodeAttempts() *codeAttempts {
	return &codeAttempts{failures: map[string][]time.Time{}, now: time.Now}
}

// check returns an error once the device token has used up its wrong attempts
func (a *codeAttempts) check(deviceToken string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.recentLocked(deviceToken)) >= codeAttemptsMax {
		return apperror.LoginCodeTooManyAttempts()
	}
	return nil
}

// fail records a wrong code entered with the device token
func (a *codeAttempts) fail(deviceToken string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if len(a.failures) > codeAttemptsPruneAt {
		for k := range a.failures {
			if len(a.recentLocked(k)) == 0 {
				delete(a.failures, k)
			}
		}
	}

	a.failures[deviceToken] = append(a.recentLocked(deviceToken), a.now())
}

func (a *codeAttempts) recentLocked(deviceToken string) []time.Time {
	now := a.now()
	kept := a.failures[deviceToken][:0]
	for _, t := range a.failures[deviceToken] {
		if now.Sub(t) < codeAttemptsWindow {
			kept = append(kept, t)
		}
	}
	a.failures[deviceToken] = kept
	if len(kept) == 0 {
		delete(a.failures, deviceToken)
	}
	return kept
}
