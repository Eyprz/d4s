package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/eyprz/d4s/api/internal/config"
	"github.com/eyprz/d4s/api/internal/domain"
	"github.com/eyprz/d4s/api/internal/encap"
	"github.com/eyprz/d4s/api/internal/handler"
	"github.com/eyprz/d4s/api/internal/logger"
	"github.com/eyprz/d4s/api/internal/switcher"
	"github.com/eyprz/d4s/api/internal/translator"
	"github.com/eyprz/d4s/api/internal/worker"

	"github.com/labstack/echo/v5"
)

func main() {
	// Parse command-line flags
	isAllDummy := flag.Bool("all-dummy", false, "Inject dummy data into the application state")
	isNodeDummy := flag.Bool("node-dummy", false, "Inject dummy node data into the application state")
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Load configuration
	cfgManager, err := config.NewManager("config/config.yaml")
	if err != nil {
		panic("Error initializing config manager: " + err.Error())
	}
	initialConfig := cfgManager.Get()

	state := domain.NewState()

	// Initialize logger
	logger.Init(initialConfig.Server.LogLevel)
	slog.Info("Starting DASH-4-SFC...")
	slog.Debug("Config loaded successfully: ",
		slog.Any("appConfig", initialConfig),
	)

	// Initialize application state
	applyStaticNodes(state, initialConfig.StaticNodes)

	// Initialize encap manager with mock clients
	encapManager := encap.NewManager(state, make(map[string]*encap.Client))
	applyEncapClients(encapManager, initialConfig.Encap.EncapNodes)

	switcherManager := switcher.NewManager(state, make(map[string]*switcher.Client))
	applySwitcherClients(switcherManager, initialConfig.Switcher.SwitcherNodes)

	/*
		Inject Dummy Data
	*/
	if *isNodeDummy || *isAllDummy {
		injectNodeDummyData(state)
	}
	if *isAllDummy {
		injectLinkDummyData(state)
		injectSwitcherDummyData(state)
	}

	// Initialize appHandler
	appHandler := handler.NewAppHandler(initialConfig, state, encapManager)

	uiBroadcaster := worker.NewBroadcaster(
		state,
		translator.Translate,
		appHandler.BroadcastTopology,
		initialConfig.UI.RefreshIntervalMs,
	)

	// Initialize config watcher
	err = cfgManager.Watch(ctx, func(newCfg *config.Config) {
		logger.Init(newCfg.Server.LogLevel)
		applyStaticNodes(state, newCfg.StaticNodes)
		applyEncapClients(encapManager, newCfg.Encap.EncapNodes)
		applySwitcherClients(switcherManager, newCfg.Switcher.SwitcherNodes)
		uiBroadcaster.TriggerNow()
		slog.Info("Configuration reloaded and state update dynamically")
	})
	if err != nil {
		slog.Error("Failed to start config watcher", slog.String("error", err.Error()))
	}

	go uiBroadcaster.Start(ctx)

	if !*isAllDummy {
		poller := worker.NewPoller(encapManager, switcherManager, cfgManager, uiBroadcaster.TriggerNow)
		go poller.Start(ctx)
	} else {
		uiBroadcaster.TriggerNow()
		slog.Info("Triggerd initial broadcast for dummy data")
	}

	e := echo.New()
	handler.SetupRoutes(e, appHandler)

	go func() {
		addr := fmt.Sprintf(":%d", initialConfig.Server.Port)
		slog.Info("Starting server on ", "address", addr)
		if err := e.Start(addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Shutting down the server", slog.String("error", err.Error()))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Gracefully shutting down...")
	cancel()
}

func applyStaticNodes(state *domain.State, cfgNodes []config.StaticNode) {
	var domainNodes []domain.StaticNode
	for _, cfgNode := range cfgNodes {
		domainNodes = append(domainNodes, domain.StaticNode{
			ID:           cfgNode.ID,
			Name:         cfgNode.Name,
			Type:         cfgNode.Type,
			Role:         cfgNode.Role,
			Location:     cfgNode.Location,
			TargetNodeID: cfgNode.TargetNodeID,
		})
	}
	state.SyncStaticNodes(domainNodes)
	slog.Debug("Static nodes synchronized from config", slog.Int("count", len(domainNodes)))
}

func applyEncapClients(manager *encap.Manager, encapNodes []config.NodeEndpoint) {
	newClients := make(map[string]*encap.Client)
	for _, node := range encapNodes {
		newClients[node.Name] = &encap.Client{
			BaseURL:    node.URL,
			HTTPClient: &http.Client{},
		}
	}
	manager.SyncClients(newClients)
	slog.Debug("Encap clients synced from config", slog.Int("count", len(newClients)))
}

func applySwitcherClients(manager *switcher.Manager, switcherNodes []config.NodeEndpoint) {
	newClients := make(map[string]*switcher.Client)
	for _, node := range switcherNodes {
		newClients[node.Name] = &switcher.Client{
			BaseURL:    node.URL,
			HTTPClient: &http.Client{},
		}
	}
	manager.SyncClients(newClients)
	slog.Debug("Switcher clients synced from config", slog.Int("count", len(newClients)))
}

func injectNodeDummyData(state *domain.State) {
	state.SaveBGPNode(domain.BGPNodeInfo{
		NodeID:   "100G-8KDG-Switcher-Sagami",
		Name:     "Switcher",
		Location: "相模原(神奈川)",
		Prefixes: []string{"fd77:aa::", "fd77:ab::", "fd77:ac::", "fd77:ad::"},
	})
	state.SaveBGPNode(domain.BGPNodeInfo{
		NodeID:   "100G-8KDG-Switcher-Sapporo",
		Name:     "Switcher",
		Location: "札幌(北海道)",
		Prefixes: []string{"fd77:da::", "fd77:db::", "fd77:dc::", "fd77:dd::"},
	})

	state.SaveBGPNode(domain.BGPNodeInfo{
		NodeID:   "100G-8KDG-Converter",
		Location: "相模原(神奈川)",
		Prefixes: []string{"fd77:ca::"},
	})
	state.SaveBGPNode(domain.BGPNodeInfo{
		NodeID:   "100G-8KDG-Caption",
		Name:     "Caption\n最短経路",
		Location: "相模原(神奈川)",
		Prefixes: []string{"fd77:ba::"},
	})
	state.SaveBGPNode(domain.BGPNodeInfo{
		NodeID:   "100G-8KDG-Caption-longpath",
		Name:     "Caption\n世界一周",
		Location: "相模原(神奈川)",
		Prefixes: []string{"fd77:bb::"},
	})

	// Decapノード
	state.SaveBGPNode(domain.BGPNodeInfo{
		NodeID:   "100G-8KDG-Decap",
		Location: "幕張(千葉)",
		Prefixes: []string{"fd77:ff::"},
	})
}

func injectLinkDummyData(state *domain.State) {
	state.SaveEncapPath(domain.EncapSFCPath{
		NodeID:      "ginoza-encap",
		SegmentList: []string{"fd77:aa::1", "fd77:ba::1", "fd77:ca::1", "fd77:ff::1"},
	})
	state.SaveEncapPath(domain.EncapSFCPath{
		NodeID:      "kait-encap",
		SegmentList: []string{"fd77:db::1", "fd77:ab::1"},
	})
	state.SaveEncapPath(domain.EncapSFCPath{
		NodeID:      "makuhari-encap",
		SegmentList: []string{"fc77:ec::1", "fd77:ac::1"},
	})
	state.SaveEncapPath(domain.EncapSFCPath{
		NodeID:      "starbed-encap",
		SegmentList: []string{"fd77:db::1"},
	})
	slog.Info("Dummy data injected successfully")
}

func injectSwitcherDummyData(state *domain.State) {
	state.SaveSwActiveStream("100G-8KDG-Switcher-Sagami", 'c')
	state.SaveSwActiveStream("100G-8KDG-Switcher-Sapporo", 'a')
}
