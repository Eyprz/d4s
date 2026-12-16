package switcher

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/eyprz/d4s/api/internal/domain"
)

type Manager struct {
	mu      sync.RWMutex
	state   *domain.State
	clients map[string]*Client
}

func NewManager(state *domain.State, clients map[string]*Client) *Manager {
	return &Manager{
		state:   state,
		clients: clients,
	}
}

func (m *Manager) SyncClients(newClients map[string]*Client) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.clients = newClients
}

func (m *Manager) SyncSwitcherState(ctx context.Context, nodeId string) (bool, error) {
	m.mu.RLock()
	client, ok := m.clients[nodeId]
	m.mu.RUnlock()

	if !ok {
		return false, fmt.Errorf("client for switcher %s not found", nodeId)
	}

	timeoutDuration := 3 * time.Second
	ctxTimeout, cancel := context.WithTimeout(ctx, timeoutDuration)
	defer cancel()

	swapThreads, err := client.FetchStreamSwap(ctxTimeout)
	if err != nil {
		return false, fmt.Errorf("Failed to fetch switcher state for %s: %v", nodeId, err)
	}
	if len(swapThreads) < 1 {
		return false, fmt.Errorf("StreamSwap is empty. Failed to identify the active stream. switcher: %s", nodeId)
	}
	activeStreamId, err := m.determineActiveStreamId(ctxTimeout, client, nodeId, swapThreads)
	if err != nil {
		return false, err
	}

	oldActiveStreams := m.state.GetActiveStream()
	if oldStreamId, ok := oldActiveStreams[nodeId]; !ok || oldStreamId != activeStreamId {
		m.state.SaveSwActiveStream(nodeId, activeStreamId)
		return true, nil
	}
	return false, nil
}

func (m *Manager) determineActiveStreamId(ctx context.Context, client *Client, nodeId string, swapThreads []SwitcherSwapThread) (rune, error) {
	if swapThreads[0].Enable == false {
		return 'a', nil
	}

	threads, err := client.FetchStreamSwitch(ctx)
	if err != nil {
		return 0, fmt.Errorf("Invalid switcher stream response from %s", nodeId)
	}
	if len(threads) == 0 {
		return 'b', nil
	}
	for _, t := range threads {
		if t.IsActive {
			parts := strings.Split(t.Src, "_")
			if len(parts) < 2 || len(parts[1]) == 0 {
				return 0, fmt.Errorf("Invalid switcher 'src': %s", t.Src)
			}
			streamIdRuneArray := []rune(parts[1])
			activeStreamId := streamIdRuneArray[0]
			if activeStreamId < 'a' || activeStreamId > 'z' {
				return 0, fmt.Errorf("Invalid switcher src index: %c", activeStreamId)
			}
			activeStreamId = activeStreamId + 1
			return activeStreamId, nil
		}
	}
	return 0, fmt.Errorf("No active stream found for %s", nodeId)
}
