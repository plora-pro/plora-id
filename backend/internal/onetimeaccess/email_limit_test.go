//go:build unit

package onetimeaccess

// Plora change, see CHANGES.md ("Per-email limit on login code emails")

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/pocket-id/pocket-id/backend/internal/apperror"
)

func newTestEmailLimiter(now *time.Time) *emailLimiter {
	l := newEmailLimiter()
	l.now = func() time.Time { return *now }
	l.enabled = func() bool { return true }
	return l
}

func TestEmailLimiterAllowsTwoPerTenMinutes(t *testing.T) {
	now := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
	l := newTestEmailLimiter(&now)

	require.NoError(t, l.allow("asha@example.com"))
	now = now.Add(time.Minute)
	require.NoError(t, l.allow("asha@example.com"))

	now = now.Add(time.Minute)
	err := l.allow("asha@example.com")
	require.Error(t, err)
	var appErr *apperror.Error
	require.True(t, errors.As(err, &appErr))
	require.Equal(t, apperror.CodeLoginCodeEmailLimit, appErr.Code())
	// The first request was at 10:00, so the next one is allowed at 10:10, 8 minutes from now
	require.Equal(t, 8*time.Minute, appErr.RetryAfter())

	// A refused request doesn't count: the next one is allowed once the first is 10 minutes old
	now = time.Date(2026, 11, 26, 10, 10, 0, 0, time.UTC)
	require.NoError(t, l.allow("asha@example.com"))
	require.Error(t, l.allow("asha@example.com"))
}

func TestEmailLimiterIsPerAddressIgnoringCaseAndSpaces(t *testing.T) {
	now := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
	l := newTestEmailLimiter(&now)

	require.NoError(t, l.allow("asha@example.com"))
	require.NoError(t, l.allow(" Asha@Example.com "))
	require.Error(t, l.allow("ASHA@example.com"))

	require.NoError(t, l.allow("ravi@example.com"))
}

func TestEmailLimiterDisabled(t *testing.T) {
	now := time.Now()
	l := newTestEmailLimiter(&now)
	l.enabled = func() bool { return false }
	for range 5 {
		require.NoError(t, l.allow("asha@example.com"))
	}
}
