package domain

import (
	"encoding/json"
	"fmt"
)

type NodeInterface interface {
	GetID() string
	GetType() string
}

type BaseNode struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Location string `json:"location"`
}

func (b BaseNode) GetID() string   { return b.ID }
func (b BaseNode) GetType() string { return b.Type }

type VideoSrcNode struct {
	BaseNode
	ImageURL    string `json:"image_url,omitempty"`
	EncapNodeID string `json:"encap_node_id"`
}

type Srv6Node struct {
	BaseNode
	Role     string   `json:"role"`
	SIDs     []string `json:"sids"`
	ImageURL string   `json:"image_url,omitempty"`
}

type VideoDestNode struct {
	BaseNode
	ImageURL    string `json:"image_url,omitempty"`
	DecapNodeID string `json:"decap_node_id"`
}

type Link struct {
	ID           string `json:"id"`
	Source       string `json:"source"`
	Target       string `json:"target"`
	ActiveStream int    `json:"active_streams"`
	Status       string `json:"status"`
	IsSelected   bool   `json:"is_selected"`
}

type Topology struct {
	Nodes []NodeInterface `json:"nodes"`
	Links []Link          `json:"links"`
}

func (t *Topology) UnmarshalJSON(data []byte) error {
	type Alias Topology
	aux := &struct {
		Nodes []json.RawMessage `json:"nodes"`
		*Alias
	}{
		Alias: (*Alias)(t),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	for _, rawNode := range aux.Nodes {
		var base BaseNode
		if err := json.Unmarshal(rawNode, &base); err != nil {
			return err
		}
		var actualNode NodeInterface
		switch base.Type {
		case "video_src":
			var n VideoSrcNode
			json.Unmarshal(rawNode, &n)
			actualNode = n
		case "srv6":
			var n Srv6Node
			json.Unmarshal(rawNode, &n)
			actualNode = n
		case "video_dest":
			var n VideoDestNode
			json.Unmarshal(rawNode, &n)
			actualNode = n
		default:
			return fmt.Errorf("unknown node type: %s", base.Type)
		}
		t.Nodes = append(t.Nodes, actualNode)
	}
	return nil
}
