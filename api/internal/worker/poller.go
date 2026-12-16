package worker

import (
	"context"
	"log/slog"
	"time"

	"github.com/eyprz/d4s/api/internal/config"
	"github.com/eyprz/d4s/api/internal/encap"
	"github.com/eyprz/d4s/api/internal/switcher"
)

type Poller struct {
	encapManager    *encap.Manager
	switcherManager *switcher.Manager
	cfgManager      *config.Manager
	onStateChange   func()
}

func NewPoller(em *encap.Manager, sm *switcher.Manager, cfgManager *config.Manager, onStateChange func()) *Poller {
	return &Poller{
		encapManager:    em,
		switcherManager: sm,
		cfgManager:      cfgManager,
		onStateChange:   onStateChange,
	}
}

func (p *Poller) Start(ctx context.Context) {
	initialEncapCfg := p.cfgManager.Get().Encap
	slog.Info("Starting background encap polling workers...",
		slog.Int("target_encaps", len(initialEncapCfg.EncapNodes)))
	go p.pollEncap(ctx)
	initialSwitcherCfg := p.cfgManager.Get().Switcher
	slog.Info("Starting background switcher polling workers...",
		slog.Int("target_switcher", len(initialSwitcherCfg.SwitcherNodes)))
	go p.pollSwitcher(ctx)
}

func (p *Poller) pollEncap(ctx context.Context) {
	currentCfg := p.cfgManager.Get().Encap
	intervalSeconds := currentCfg.TimeoutSeconds
	if intervalSeconds <= 0 {
		intervalSeconds = 3
	}
	currentInterval := time.Duration(intervalSeconds) * time.Second
	ticker := time.NewTicker(currentInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("Encap poller stopping...")
			return
		case <-ticker.C:
			latestCfg := p.cfgManager.Get().Encap
			hasAnyChange := false
			for _, encapNode := range latestCfg.EncapNodes {
				encapID := encapNode.Name
				changed, err := p.encapManager.SyncState(ctx, encapID)
				if err != nil {
					slog.Error("Failed to sync encap state.",
						slog.String("encap_id", encapID),
						slog.String("url", encapNode.URL),
						slog.String("error", err.Error()),
					)
					continue
				}
				if changed {
					hasAnyChange = true
				}
			}

			if hasAnyChange && p.onStateChange != nil {
				slog.Debug("Encap state changed, triggering UI broadcast instantly")
				p.onStateChange()
			}

			newInterval := time.Duration(latestCfg.TimeoutSeconds) * time.Second
			if newInterval <= 0 {
				newInterval = 3 * time.Second
			}
			if newInterval != currentInterval {
				slog.Info("Poller interval changed",
					slog.Duration("old", currentInterval),
					slog.Duration("new", newInterval),
				)
				currentInterval = newInterval
				ticker.Reset(currentInterval)
			}
		}
	}
}

func (p *Poller) pollSwitcher(ctx context.Context) {
	currentCfg := p.cfgManager.Get().Switcher
	intervalSeconds := currentCfg.TimeoutSeconds
	if intervalSeconds <= 0 {
		intervalSeconds = 3
	}
	currentInterval := time.Duration(intervalSeconds) * time.Second
	ticker := time.NewTicker(currentInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("Switcher poller stopping...")
			return
		case <-ticker.C:
			latestCfg := p.cfgManager.Get().Switcher
			hasAnyChange := false
			for _, switcherNode := range latestCfg.SwitcherNodes {
				switcherId := switcherNode.Name
				changed, err := p.switcherManager.SyncSwitcherState(ctx, switcherId)
				if err != nil {
					slog.Error("Failed to sync switcher state.",
						slog.String("switcher_id", switcherId),
						slog.String("url", switcherNode.URL),
						slog.String("error", err.Error()),
					)
					continue
				}
				if changed {
					hasAnyChange = true
				}
			}
			if hasAnyChange && p.onStateChange != nil {
				slog.Debug("Switcher state changed, triggering UI broadcast instantly")
				p.onStateChange()
			}

			newInterval := time.Duration(latestCfg.TimeoutSeconds) * time.Second
			if newInterval <= 0 {
				newInterval = 3 * time.Second
			}
			if newInterval != currentInterval {
				slog.Info("Poller interval changed",
					slog.Duration("old", currentInterval),
					slog.Duration("new", newInterval),
				)
				currentInterval = newInterval
				ticker.Reset(currentInterval)
			}
		}
	}
}
