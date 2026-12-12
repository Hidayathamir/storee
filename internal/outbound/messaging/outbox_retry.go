package messaging

import (
	"time"

	"github.com/Hidayathamir/storee/internal/config"
)

// RetryPlan decides what happens to a row after one more failed produce:
// attempts is the failure count including this one. Once the count reaches
// the configured maximum the row is dead and no next attempt is scheduled;
// before that the next attempt is now plus an exponential delay (base doubled
// per attempt, capped at the configured maximum).
func RetryPlan(attempts int, now time.Time, cfg *config.Config) (next time.Time, dead bool) {
	if attempts >= cfg.GetOutboxMaxAttempts() {
		return time.Time{}, true
	}

	base := cfg.GetOutboxRetryBaseSeconds()
	maxSecs := cfg.GetOutboxRetryMaxSeconds()
	if maxSecs < base {
		maxSecs = base
	}

	delay := base
	for i := 1; i < attempts && delay < maxSecs; i++ {
		delay *= 2
	}
	if delay > maxSecs {
		delay = maxSecs
	}

	return now.Add(time.Duration(delay) * time.Second), false
}

// truncateLastError bounds the stored error text so a verbose broker error
// cannot bloat the row.
func truncateLastError(msg string) string {
	const maxLastErrorLen = 1000
	if len(msg) > maxLastErrorLen {
		return msg[:maxLastErrorLen]
	}
	return msg
}
