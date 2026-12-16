package worker

import (
	"context"
	"log/slog"
	"time"

	"github.com/eyprz/d4s/api/internal/domain"
)

type TopologyTranslator func(*domain.State) domain.Topology

type Broadcaster struct {
	state        *domain.State
	translatorFn TopologyTranslator
	broadcastFn  func(domain.Topology)
	interval     time.Duration
	triggerChan  chan struct{}
}

func NewBroadcaster(
	state *domain.State,
	transFn TopologyTranslator,
	broadFn func(domain.Topology),
	intervalMs int,
) *Broadcaster {
	return &Broadcaster{
		state:        state,
		translatorFn: transFn,
		broadcastFn:  broadFn,
		interval:     time.Duration(intervalMs) * time.Millisecond,
		triggerChan:  make(chan struct{}, 1),
	}
}

func (b *Broadcaster) Start(ctx context.Context) {
	slog.Info("Starting UI broadcaster worker...", slog.Duration("interval", b.interval))
	ticker := time.NewTicker(b.interval)
	defer ticker.Stop()

	b.pushToUI()

	for {
		select {
		case <-ctx.Done():
			slog.Info("Stopping UI broadcaster worker...")
			return
		case <-ticker.C:
			b.pushToUI()
		case <-b.triggerChan:
			b.pushToUI()
			ticker.Reset(b.interval)
		}
	}
}

func (b *Broadcaster) TriggerNow() {
	select {
	case b.triggerChan <- struct{}{}:
	default:
	}
}

func (b *Broadcaster) pushToUI() {
	topology := b.translatorFn(b.state)
	b.broadcastFn(topology)
}
