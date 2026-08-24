package app

import (
	"context"
	"fmt"
	"time"

	"github.com/lacsar712/gaslique/internal/model"
)

// CalibrateProbe allows acceptance tests to inject feed calibration faults.
var CalibrateProbe func(ctx context.Context) error

const feedTempLimitC = 55.0

func (a *App) CalibrateFeed(ctx context.Context, tower model.TowerID, holder string) error {
	if err := a.feedLeases.Require(tower, holder, 30*time.Second); err != nil {
		return err
	}
	// The lease must be released on every exit path, including a probe
	// fault. Returning here without releasing left the tower's feed lease
	// held, so the next shift's attempt to open the reliquefaction main
	// valve saw "busy" until the whole station was reset.
	defer a.feedLeases.ReleaseHolder(tower, holder)
	if CalibrateProbe != nil {
		if err := CalibrateProbe(ctx); err != nil {
			return fmt.Errorf("calibrate: %w", err)
		}
	}
	return nil
}
