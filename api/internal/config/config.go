package config

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/fsnotify/fsnotify"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server      ServerConfig   `yaml:"server"`
	UI          UIConfig       `yaml:"ui"`
	GoBGP       GoBGPConfig    `yaml:"gobgp"`
	Encap       EncapConfig    `yaml:"encap"`
	Switcher    SwitcherConfig `yaml:"switcher"`
	StaticNodes []StaticNode   `yaml:"static_nodes"`
}

type ServerConfig struct {
	Port           int      `yaml:"port"`
	LogLevel       string   `yaml:"log_level"`
	AllowedOrigins []string `yaml:"allowed_origins"`
}

type UIConfig struct {
	DefaultTheme      string   `yaml:"default_theme"`
	RefreshIntervalMs int      `yaml:"refresh_interval_ms"`
	Features          []string `yaml:"features"`
}

type GoBGPConfig struct {
	Address        string `yaml:"address"`
	TimeoutSeconds int    `yaml:"timeout_seconds"`
}

type NodeEndpoint struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

type EncapConfig struct {
	EncapNodes     []NodeEndpoint `yaml:"encap_nodes"`
	TimeoutSeconds int            `yaml:"timeout_seconds"`
}

type SwitcherConfig struct {
	SwitcherNodes  []NodeEndpoint `yaml:"switcher_nodes"`
	TimeoutSeconds int            `yaml:"timeout_seconds"`
}

type StaticNode struct {
	ID           string `yaml:"id"`
	Name         string `yaml:"name"`
	Type         string `yaml:"type"`
	Role         string `yaml:"role,omitempty"`
	Location     string `yaml:"location"`
	ImageURL     string `yaml:"image_url,omitempty"`
	TargetNodeID string `yaml:"target_node_id,omitempty"`
}

type Manager struct {
	config atomic.Pointer[Config]
	path   string
}

func NewManager(path string) (*Manager, error) {
	cfg, err := Load(path)
	if err != nil {
		return nil, err
	}
	m := &Manager{path: path}
	m.config.Store(cfg)
	return m, nil
}

func (m *Manager) Get() *Config {
	return m.config.Load()
}

func (m *Manager) Watch(ctx context.Context, onChange func(newCfg *Config)) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("failed to create file watcher: %w", err)
	}
	configDir := filepath.Dir(m.path)
	if err := watcher.Add(configDir); err != nil {
		watcher.Close()
		return fmt.Errorf("failed to watch config directory: %w", err)
	}

	go func() {
		defer watcher.Close()
		for {
			select {
			case <-ctx.Done():
				slog.Info("Config watcher stopped")
				return
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				isTargetFile := filepath.Base(event.Name) == filepath.Base(m.path)
				isModifyEvent := event.Has(fsnotify.Write) || event.Has(fsnotify.Create)

				if isTargetFile && isModifyEvent {
					slog.Info("Config file change detected. Attempting to reload...", slog.String("event", event.Name))
					newCfg, err := Load(m.path)
					if err != nil {
						slog.Error("Failed to reload config", slog.String("error", err.Error()))
						continue
					}
					m.config.Store(newCfg)
					slog.Info("Config reloaded successfully")
					if onChange != nil {
						onChange(newCfg)
					}
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				slog.Error("File watcher error", slog.String("error", err.Error()))
			}
		}
	}()
	return nil
}

func Load(path string) (*Config, error) {
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		cfg, genErr := generateDefaultConfigFile(path)
		if genErr != nil {
			return nil, fmt.Errorf("failed to generate default config: %w", err)
		}
		return cfg, nil
	} else if err != nil {
		return nil, fmt.Errorf("failed to check config file status: %w", err)
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	var cfg Config
	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("failed to decode yaml: %w", err)
	}

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}
	if cfg.GoBGP.Address == "" {
		return nil, fmt.Errorf("invalid config: gobgp.address is required")
	}
	if len(cfg.Encap.EncapNodes) <= 1 || cfg.Encap.EncapNodes[0].URL == "" || cfg.Encap.EncapNodes[0].Name == "" {
		return nil, fmt.Errorf("invalid config: encap.main_stream_node.url is required")
	}

	return &cfg, nil
}

func generateDefaultConfigFile(path string) (*Config, error) {
	cfg := defaultConfig()

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}
	bytes, err := yaml.Marshal(&cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal default config struct: %w", err)
	}
	if err := os.WriteFile(path, bytes, 0644); err != nil {
		return nil, fmt.Errorf("failed to write default config file: %w", err)
	}
	fmt.Fprintf(os.Stderr, "Config file not found. Generated a default configuration file at: %s\n", path)
	return &cfg, nil
}

func defaultConfig() Config {
	return Config{
		Server: ServerConfig{
			Port:           8080,
			LogLevel:       "info",
			AllowedOrigins: []string{""},
		},
		UI: UIConfig{
			DefaultTheme:      "light",
			RefreshIntervalMs: 5000,
			Features: []string{
				"segmentlist-control",
				"segmentlist-monitoring",
				"topology-viewr",
			},
		},
		GoBGP: GoBGPConfig{
			Address:        "127.0.0.1:50051",
			TimeoutSeconds: 5,
		},
		Encap: EncapConfig{
			EncapNodes: []NodeEndpoint{
				{
					Name: "default main encap",
					URL:  "http://127.0.0.1:8080",
				},
				{
					Name: "default sub encap",
					URL:  "http://127.0.0.1:8080",
				},
			},
			TimeoutSeconds: 3,
		},
		Switcher: SwitcherConfig{
			SwitcherNodes: []NodeEndpoint{
				{
					Name: "switcher sagamihara",
					URL:  "http://127.0.0.1:8080",
				},
			},
			TimeoutSeconds: 3,
		},
		StaticNodes: []StaticNode{
			{
				ID:           "camera1",
				Name:         "Camera 1",
				Type:         "video_src",
				ImageURL:     "https://example.com/camera1.jpg",
				Location:     "Tokyo",
				TargetNodeID: "encap1",
			},
			{
				ID:       "encap1",
				Name:     "Encap Node 1",
				Type:     "srv6",
				Role:     "encap",
				Location: "Tokyo",
			},
			{
				ID:           "camera2",
				Name:         "Camera 2",
				Type:         "video_src",
				ImageURL:     "https://example.com/camera1.jpg",
				Location:     "Osaka",
				TargetNodeID: "encap2",
			},
			{
				ID:       "encap2",
				Name:     "Encap Node 2",
				Type:     "srv6",
				Role:     "encap",
				Location: "Osaka",
			},
		},
	}
}
