package clock

import (
	"time"

	"github.com/lacsar712/gaslique/internal/model"
)

type ChillWindow struct {
	clk      Clock
	duration time.Duration
}

func NewChillWindow(clk Clock, duration time.Duration) *ChillWindow {
	if duration <= 0 {
		duration = 2 * time.Minute
	}
	return &ChillWindow{clk: clk, duration: duration}
}

func (w *ChillWindow) Active(anchor time.Time) bool {
	return WindowElapsed(w.clk, anchor, w.duration)
}

func (w *ChillWindow) Require(anchor time.Time) error {
	if w.Active(anchor) {
		return nil
	}
	return model.ErrLiqueHold
}
