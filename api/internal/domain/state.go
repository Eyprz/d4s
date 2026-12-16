package domain

import (
	"maps"
	"sync"
)

type State struct {
	mu sync.RWMutex

	staticNodes map[string]StaticNode
	bgpNodes    map[string]BGPNodeInfo
	encapPaths  map[string]EncapSFCPath

	swActiveStreams map[string]rune // map[switcher_node_id]'stream_id'
	prefixToNodeID  map[string]string
	topology        Topology
}

func NewState() *State {
	return &State{
		staticNodes:     make(map[string]StaticNode),
		bgpNodes:        make(map[string]BGPNodeInfo),
		encapPaths:      make(map[string]EncapSFCPath),
		swActiveStreams: make(map[string]rune),
		prefixToNodeID:  make(map[string]string),
		topology: Topology{
			Nodes: make([]NodeInterface, 0),
			Links: make([]Link, 0),
		},
	}
}

func (s *State) SaveStaticNode(node StaticNode) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.staticNodes[node.ID] = node
}

func (s *State) SaveBGPNode(info BGPNodeInfo) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.bgpNodes[info.NodeID] = info

	for _, p := range info.Prefixes {
		s.prefixToNodeID[p] = info.NodeID
	}
}

func (s *State) SaveEncapPath(path EncapSFCPath) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.encapPaths[path.NodeID] = path
}

func (s *State) SaveSwActiveStream(swNodeId string, stream_id rune) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.swActiveStreams[swNodeId] = stream_id
}

func (s *State) ResolveNodeID(prefix string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	nodeID, exists := s.prefixToNodeID[prefix]
	return nodeID, exists
}

func (s *State) GetRawSnapshot() (map[string]StaticNode, map[string]BGPNodeInfo, map[string]EncapSFCPath) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	staticCopy := maps.Clone(s.staticNodes)
	bgpCopy := maps.Clone(s.bgpNodes)
	encapCopy := maps.Clone(s.encapPaths)

	return staticCopy, bgpCopy, encapCopy
}

func (s *State) UpdateTopology(topology Topology) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.topology = topology
}

func (s *State) GetTopology() Topology {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.topology
}

func (s *State) GetNodes() []NodeInterface {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.topology.Nodes
}

func (s *State) GetNodeDetails(nodeID string) (NodeInterface, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, node := range s.topology.Nodes {
		if node.GetID() == nodeID {
			return node, true
		}
	}
	return nil, false
}

func (s *State) GetLinks() []Link {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.topology.Links
}

func (s *State) SyncStaticNodes(nodes []StaticNode) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.staticNodes = make(map[string]StaticNode)
	for _, n := range nodes {
		s.staticNodes[n.ID] = n
	}
}

func (s *State) GetEncapPath(nodeID string) (EncapSFCPath, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	path, exists := s.encapPaths[nodeID]
	return path, exists
}

func (s *State) GetActiveStream() map[string]rune {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.swActiveStreams
}
