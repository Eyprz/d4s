package domain

type StaticNode struct {
	ID           string
	Name         string
	Type         string
	Role         string
	Location     string
	TargetNodeID string
}

type BGPNodeInfo struct {
	NodeID   string
	Name     string
	Location string
	Prefixes []string
}

type EncapSFCPath struct {
	NodeID      string
	SegmentList []string
}

type RawEncapResponse struct {
	Threads []RawEncapThread `json:"threads"`
}

type RawEncapThread struct {
	Actions []RawEncapAction `json:"action"`
}

type RawEncapAction struct {
	Segs []string `json:"segs"`
}
