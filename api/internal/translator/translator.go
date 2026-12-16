package translator

import (
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"github.com/eyprz/d4s/api/internal/domain"
)

type streamPath struct {
	StreamType string
	Nodes      []string
}

func Translate(state *domain.State) domain.Topology {
	staticNodes, bgpNodes, encapPaths := state.GetRawSnapshot()

	nodes := buildNodes(staticNodes, bgpNodes)
	links := buildLinks(state, encapPaths)
	sfcPaths := buildAbstractPaths(state, encapPaths)
	_ = sfcPaths

	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].GetID() < nodes[j].GetID()
	})
	sort.Slice(links, func(i, j int) bool {
		return links[i].ID < links[j].ID
	})

	newTopo := domain.Topology{
		Nodes: nodes,
		Links: links,
	}
	state.UpdateTopology(newTopo)
	return newTopo
}

func buildNodes(static map[string]domain.StaticNode, bgp map[string]domain.BGPNodeInfo) []domain.NodeInterface {
	slog.Debug("Building nodes from static and BGP data", slog.Int("staticNodes", len(static)), slog.Any("values", static), slog.Int("bgpNodes", len(bgp)), slog.Any("values", bgp))
	var nodes []domain.NodeInterface
	for _, n := range static {
		base := domain.BaseNode{
			ID:       n.ID,
			Name:     n.Name,
			Type:     n.Type,
			Location: n.Location,
		}
		switch n.Type {
		case "video_src":
			nodes = append(nodes, domain.VideoSrcNode{
				BaseNode:    base,
				EncapNodeID: n.TargetNodeID,
			})
		case "video_dest":
			nodes = append(nodes, domain.VideoDestNode{
				BaseNode:    base,
				DecapNodeID: n.TargetNodeID,
			})
		case "srv6":
			nodes = append(nodes, domain.Srv6Node{
				BaseNode: base,
				Role:     n.Role,
			})
		}
	}

	for nodeID, info := range bgp {
		var name string
		if info.Name != "" {
			name = info.Name
		} else if strings.Count(info.NodeID, "-") < 3 {
			name = strings.Split(info.NodeID, "-")[2]
		} else {
			name = strings.Split(info.NodeID, "-")[2] + "\n" + strings.Split(info.NodeID, "-")[3]
		}
		node := domain.Srv6Node{
			BaseNode: domain.BaseNode{
				ID:       nodeID,
				Name:     name,
				Type:     "srv6",
				Location: info.Location,
			},
			Role: inferNodeRole(nodeID),
			SIDs: info.Prefixes,
		}
		nodes = append(nodes, node)
	}
	return nodes
}

func buildLinks(state *domain.State, encapPaths map[string]domain.EncapSFCPath) []domain.Link {
	activeLinks := computeActiveLinks(state, encapPaths)
	var links []domain.Link
	for sourceEncapID, pathInfo := range encapPaths {
		if len(pathInfo.SegmentList) == 0 {
			continue
		}
		streamType := extractStreamType(pathInfo.SegmentList[0])
		prevNodeID := sourceEncapID

		for _, sid := range pathInfo.SegmentList {
			currentNodeID, exists := state.ResolveNodeID(extractPrefix(sid))
			if !exists {
				slog.Warn("NodeID not found for SID", slog.String("sid", sid))
				continue
			}

			linkID := fmt.Sprintf("link-%s-to-%s-%s", prevNodeID, currentNodeID, streamType)
			links = append(links, domain.Link{
				ID:           linkID,
				Source:       prevNodeID,
				Target:       currentNodeID,
				ActiveStream: 8,
				Status:       "healthy",
				IsSelected:   activeLinks[linkID],
			})
			prevNodeID = currentNodeID
		}
	}
	return links
}

func computeActiveLinks(state *domain.State, encapPaths map[string]domain.EncapSFCPath) map[string]bool {
	type Edge struct {
		Source     string
		Target     string
		StreamType string
		LinkID     string
	}
	var edges []Edge
	outDegree := make(map[string]int)

	for encapID, pathInfo := range encapPaths {
		if len(pathInfo.SegmentList) == 0 {
			continue
		}
		stType := extractStreamType(pathInfo.SegmentList[0])
		if stType == "" {
			continue
		}
		nodes := []string{encapID}
		for _, sid := range pathInfo.SegmentList {
			if nID, ok := state.ResolveNodeID(extractPrefix(sid)); ok {
				nodes = append(nodes, nID)
			}
		}
		for i := 0; i < len(nodes)-1; i++ {
			prev := nodes[i]
			curr := nodes[i+1]
			linkID := fmt.Sprintf("link-%s-to-%s-%s", prev, curr, stType)
			edges = append(edges, Edge{
				Source:     prev,
				Target:     curr,
				StreamType: stType,
				LinkID:     linkID,
			})
			outDegree[prev]++
			if _, exists := outDegree[curr]; !exists {
				outDegree[curr] = 0
			}
		}
	}
	switcherInputs := make(map[string]map[string][]string)
	for _, e := range edges {
		if inferNodeRole(e.Target) == "switcher" {
			if switcherInputs[e.Target] == nil {
				switcherInputs[e.Target] = make(map[string][]string)
			}
			exists := false
			for _, st := range switcherInputs[e.Target][e.Source] {
				if st == e.StreamType {
					exists = true
					break
				}
			}
			if !exists {
				switcherInputs[e.Target][e.Source] = append(switcherInputs[e.Target][e.Source], e.StreamType)
			}
		}
	}
	switcherPortMapping := make(map[string]map[string]rune)
	for swID, inputs := range switcherInputs {
		type rep struct {
			PrevNodeID string
			RepStream  string
		}
		var reps []rep
		for prev, stTypes := range inputs {
			sort.Strings(stTypes)
			reps = append(reps, rep{PrevNodeID: prev, RepStream: stTypes[0]})
		}
		sort.Slice(reps, func(i, j int) bool {
			roleI := inferNodeRole(reps[i].PrevNodeID)
			roleJ := inferNodeRole(reps[j].PrevNodeID)

			isSwitcherI := roleI == "switcher"
			isSwitcherJ := roleJ == "switcher"

			if !isSwitcherI && isSwitcherJ {
				return true
			}
			if isSwitcherI && !isSwitcherJ {
				return false
			}
			if reps[i].RepStream == reps[j].RepStream {
				return reps[i].PrevNodeID < reps[j].PrevNodeID
			}
			return reps[i].RepStream < reps[j].RepStream
		})
		switcherPortMapping[swID] = make(map[string]rune)
		for i, r := range reps {
			switcherPortMapping[swID][r.PrevNodeID] = rune('a' + i)
		}
	}
	activePorts := state.GetActiveStream()

	var queue []string
	for nID, deg := range outDegree {
		if deg == 0 {
			queue = append(queue, nID)
		}
	}
	sort.Strings(queue)

	activeLinks := make(map[string]bool)
	visitedNodes := make(map[string]bool)
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		if visitedNodes[curr] {
			continue
		}
		visitedNodes[curr] = true
		for _, edge := range edges {
			if edge.Target == curr {
				if inferNodeRole(curr) == "switcher" {
					assignedPort := switcherPortMapping[curr][edge.Source]
					activePort, ok := activePorts[curr]

					if !ok || activePort != assignedPort {
						continue
					}
				}
				activeLinks[edge.LinkID] = true
				if !visitedNodes[edge.Source] {
					queue = append(queue, edge.Source)
				}
			}
		}
	}
	return activeLinks
}

func buildAbstractPaths(state *domain.State, encapPaths map[string]domain.EncapSFCPath) map[string][]string {
	paths := make(map[string][]string)

	for encapID, pathInfo := range encapPaths {
		if len(pathInfo.SegmentList) == 0 {
			continue
		}
		streamType := extractStreamType(pathInfo.SegmentList[0])
		if streamType == "a" {
			var abstractPath []string
			abstractPath = append(abstractPath, encapID)
			for _, sid := range pathInfo.SegmentList {
				if nodeID, ok := state.ResolveNodeID(extractPrefix(sid)); ok {
					abstractPath = append(abstractPath, nodeID)
				}
			}
			paths[encapID] = abstractPath
		}
	}
	return paths
}

func isActiveLink(sourceRole, linkStreamType, activeStreamType string) bool {
	if sourceRole == "encap" {
		return linkStreamType == activeStreamType
	}
	return linkStreamType == "a" && activeStreamType != ""
}

func inferNodeRole(nodeID string) string {
	if strings.Contains(strings.ToLower(nodeID), "encap") {
		return "encap"
	} else if strings.Contains(strings.ToLower(nodeID), "decap") {
		return "decap"
	} else if strings.Contains(strings.ToLower(nodeID), "switcher") {
		return "switcher"
	} else if strings.Contains(strings.ToLower(nodeID), "converter") {
		return "final_function"
	}
	return "video_function"
}

func extractStreamType(sid string) string {
	parts := strings.Split(sid, ":")
	if len(parts) >= 2 && len(parts[1]) >= 2 {
		return string(parts[1][1])
	}
	return ""
}

func extractPrefix(sid string) string {
	parts := strings.Split(sid, ":")
	if len(parts) >= 2 {
		return parts[0] + ":" + parts[1] + "::"
	}
	return sid
}
