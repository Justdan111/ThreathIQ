// Package retention deletes the sensitive parts of old reports. What isn't kept
// can't leak.
package retention

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

// Days is promised to people on the report form (threat-iq/src/lib/labels.ts),
// so change both together.
const Days = 90

// Run cleans up now and then every hour until ctx ends.
func Run(ctx context.Context, st *store.Store, uploads string) {
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for {
		n, err := Clean(ctx, st, uploads)
		if err != nil && ctx.Err() == nil {
			slog.Error("retention", "err", err)
		}
		if n > 0 {
			slog.Info("removed sensitive details from old reports", "reports", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// Clean deletes files before their records, so a failure part way through leaves
// a record to retry from rather than a forgotten photo.
func Clean(ctx context.Context, st *store.Store, uploads string) (int, error) {
	photos, err := st.OldPhotos(ctx, Days)
	if err != nil {
		return 0, err
	}
	var errs []error
	var gone []string
	for _, id := range photos {
		if err := os.Remove(filepath.Join(uploads, id+".jpg")); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
			continue
		}
		gone = append(gone, id)
	}
	n, err := st.Redact(ctx, Days, gone)
	return n, errors.Join(append(errs, err)...)
}
