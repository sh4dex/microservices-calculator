package service

import (
	"context"
	"log/slog"
	"time"
)

// remembered is how long a counted id is kept. A calculation delivered again
// later than this would be counted twice; the stream is far shorter lived.
const remembered = 7 * 24 * time.Hour

// KeepPruning drops old ids now and then every interval, until ctx is cancelled.
func (a *Analytics) KeepPruning(ctx context.Context, interval time.Duration, logger *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for ctx.Err() == nil {
		if removed, err := a.store.Prune(ctx, remembered); err != nil {
			logger.Error("prune counted ids", "error", err.Error())
		} else if removed > 0 {
			logger.Info("pruned counted ids", "removed", removed)
		}
		select {
		case <-ctx.Done():
		case <-ticker.C:
		}
	}
}
