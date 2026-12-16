package encap

import (
	"context"
	"fmt"
	"github.com/eyprz/d4s/api/internal/domain"
	"slices"
	"strings"
	"sync"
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

func (m *Manager) getClientsSnapshot() map[string]*Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	snapshot := make(map[string]*Client, len(m.clients))
	for k, v := range m.clients {
		snapshot[k] = v
	}
	return snapshot
}

func (m *Manager) UpdatePolicy(ctx context.Context, nodeIDs []string) error {
	streamSegmentLists := make(map[string][]string)
	_, bgpNodes, _ := m.state.GetRawSnapshot()
	passedSwitcher := false
	for _, nodeID := range nodeIDs {
		info, exists := bgpNodes[nodeID]
		if !exists || len(info.Prefixes) == 0 {
			return fmt.Errorf("node %s or its SID not found in BGP snapshot", nodeID)
		}
		for _, prefix := range info.Prefixes {
			parts := strings.Split(prefix, ":")
			if len(parts) >= 2 && len(parts[1]) >= 2 {
				streamType := string(parts[1][1])
				if streamType == "f" {
					streamSegmentLists["a"] = append(streamSegmentLists["a"], prefix)
					continue
				}
				if streamType == "a" || !passedSwitcher {
					streamSegmentLists[streamType] = append(streamSegmentLists[streamType], prefix)
				}
			}
		}
		if strings.Contains(strings.ToLower(nodeID), "switcher") {
			passedSwitcher = true
		}
	}
	clients := m.getClientsSnapshot()
	for encapID, client := range clients {
		actions, err := client.FetchSegmentList(ctx)
		if err != nil {
			return fmt.Errorf("failed to fetch segment list for encap %s: %w", encapID, err)
		}
		if len(actions) == 0 || len(actions[0].Segs) == 0 {
			continue
		}

		currentSegs := actions[0].Segs
		firstSID := currentSegs[0]
		parts := strings.Split(firstSID, ":")
		if len(parts) < 2 || len(parts[1]) < 2 {
			continue
		}
		currentStreamType := string(parts[1][1])
		targetSIDs, ok := streamSegmentLists[currentStreamType]
		if !ok || len(targetSIDs) == 0 {
			continue
		}
		var routes []EncapRoute
		for i, action := range actions {
			var newSegs []string
			for _, sid := range targetSIDs {
				sidParts := strings.Split(sid, "::")
				if len(sidParts) == 2 {
					newSegs = append(newSegs, fmt.Sprintf("%s::%d", sidParts[0], i+1))
				} else {
					newSegs = append(newSegs, sid)
				}
			}
			routes = append(routes, EncapRoute{
				Addr: action.Addr,
				Segs: newSegs,
			})
		}
		if err := client.PostRoutes(ctx, routes); err != nil {
			return fmt.Errorf("failed to post route for encap %s: %w", encapID, err)
		}
	}
	return nil
}

func (m *Manager) SyncState(ctx context.Context, encapID string) (bool, error) {
	m.mu.RLock()
	client, ok := m.clients[encapID]
	m.mu.RUnlock()

	if !ok {
		return false, fmt.Errorf("client for encap %s not found", encapID)
	}

	actions, err := client.FetchSegmentList(ctx)
	if err != nil {
		return false, fmt.Errorf("failed to fetch segment list for encap %s: %w", encapID, err)
	}

	// to handle the case where the same SID appears twice in a row (a known behavior in some sub-notes), we check for duplicates and remove them before saving the path.
	segs := actions[0].Segs
	if len(segs) >= 2 {
		n := 1
		for i := 1; i < len(segs); i++ {
			if segs[i] != segs[i-1] {
				segs[n] = segs[i]
				n++
			}
		}
		segs = segs[:n]
	}

	oldPath, exists := m.state.GetEncapPath(encapID)

	if !exists || !slices.Equal(oldPath.SegmentList, segs) {
		path := domain.EncapSFCPath{
			NodeID:      encapID,
			SegmentList: segs,
		}
		m.state.SaveEncapPath(path)
		return true, nil
	}
	return false, nil
}

func (m *Manager) UpdateSwitcherToDecapRoute(ctx context.Context, nodeIDs []string, dryRun bool) error {
	_, bgpNodes, encapPaths := m.state.GetRawSnapshot()

	var mainEncapID string
	var currentSegs []string

	for encapID, pathInfo := range encapPaths {
		if len(pathInfo.SegmentList) == 0 {
			continue
		}
		lastSID := pathInfo.SegmentList[len(pathInfo.SegmentList)-1]
		nodeID, ok := m.state.ResolveNodeID(extractPrefixForEncap(lastSID))
		if ok && strings.Contains(strings.ToLower(nodeID), "decap") {
			mainEncapID = encapID
			currentSegs = pathInfo.SegmentList
			break
		}
	}
	if mainEncapID == "" {
		return fmt.Errorf("validation error: main stream encap node (ending with decap SID) not found in state")
	}
	splitIdx := -1
	for i := len(currentSegs) - 1; i >= 0; i-- {
		sid := currentSegs[i]
		nodeID, ok := m.state.ResolveNodeID(extractPrefixForEncap(sid))
		if ok && strings.Contains(strings.ToLower(nodeID), "switcher") {
			splitIdx = i
			break
		}
	}
	if splitIdx == -1 {
		return fmt.Errorf("validation error: no switcher found in the current segment list of encap '%s'", mainEncapID)
	}
	var newTailSIDs []string
	for _, nodeID := range nodeIDs {
		info, ok := bgpNodes[nodeID]
		if !ok || len(info.Prefixes) == 0 {
			return fmt.Errorf("validation error: node '%s' not found or has no SIDs in BGP state", nodeID)
		}
		selectedSID := info.Prefixes[0]
		for _, prefix := range info.Prefixes {
			parts := strings.Split(prefix, ":")
			if len(parts) >= 2 && len(parts[1]) >= 2 {
				streamType := parts[1][1]
				if streamType == 'a' || streamType == 'f' {
					selectedSID = prefix
					break
				}
			}
		}
		newTailSIDs = append(newTailSIDs, selectedSID)
	}
	keptSIDs := currentSegs[:splitIdx+1]
	var baseNewSegmentList []string
	baseNewSegmentList = append(baseNewSegmentList, keptSIDs...)
	baseNewSegmentList = append(baseNewSegmentList, newTailSIDs...)

	if dryRun {
		return nil
	}
	m.mu.RLock()
	mainClient, ok := m.clients[mainEncapID]
	m.mu.RUnlock()

	if !ok {
		return fmt.Errorf("api client not found for encaps '%s'", mainEncapID)
	}
	actions, err := mainClient.FetchSegmentList(ctx)
	if err != nil || len(actions) == 0 {
		return fmt.Errorf("failed to get current topology stats from encap '%s' : %w", mainEncapID, err)
	}

	var routes []EncapRoute
	for i, action := range actions {
		var newSegs []string
		for _, sid := range baseNewSegmentList {
			sidParts := strings.Split(sid, "::")
			if len(sidParts) == 2 {
				newSegs = append(newSegs, fmt.Sprintf("%s::%d", sidParts[0], i+1))
			} else {
				newSegs = append(newSegs, sid)
			}
		}
		routes = append(routes, EncapRoute{
			Addr: action.Addr,
			Segs: newSegs,
		})
	}
	if err := mainClient.PostRoutes(ctx, routes); err != nil {
		return fmt.Errorf("failed to apply new segment list to encap '%s': %w", mainEncapID, err)
	}
	return nil
}

func extractPrefixForEncap(sid string) string {
	parts := strings.Split(sid, ":")
	if len(parts) >= 2 {
		return parts[0] + ":" + parts[1] + "::"
	}
	return sid
}
