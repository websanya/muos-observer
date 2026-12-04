package engine

import (
	"context"

	"github.com/websanya/muos-observer/internal/model"
)

// Sink receives normalized fleet snapshots and structured events.
type Sink interface {
	Name() string
	PublishSnapshot(ctx context.Context, snap model.FleetSnapshot) error
	PublishEvents(ctx context.Context, events []model.Event) error
	Close() error
}
