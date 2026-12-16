package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
)

type PolicyUpdateRequest struct {
	NodeIDs []string `json:"node_ids"`
}

type SegmentListUpdateRequest struct {
	NodeIDs []string `json:"node_ids"`
	DryRun  bool     `json:"dry_run"`
}

func (h *AppHandler) GetUIConfig(c *echo.Context) error {
	return c.JSON(http.StatusOK, h.cfg.UI)
}

func (h *AppHandler) GetTopology(c *echo.Context) error {
	topology := h.state.GetTopology()
	return c.JSON(http.StatusOK, topology)
}

func (h *AppHandler) GetNodeDetails(c *echo.Context) error {
	nodeID := c.Param("node_id")
	nodeDetails, found := h.state.GetNodeDetails(nodeID)
	if !found {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Node details not found"})
	}
	return c.JSON(http.StatusOK, nodeDetails)
}

func (h *AppHandler) GetEncapSegmentList(c *echo.Context) error {
	nodeID := c.Param("node_id")
	segmentList, found := h.state.GetEncapPath(nodeID)
	if !found {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Segment list not found"})
	}
	return c.JSON(http.StatusOK, segmentList)
}

func (h *AppHandler) PostSRv6Policy(c *echo.Context) error {
	var req PolicyUpdateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body format",
		})
	}
	if len(req.NodeIDs) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "NodeIDs cannot be empty",
		})
	}
	ctx := c.Request().Context()
	if err := h.encapManager.UpdatePolicy(ctx, req.NodeIDs); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}
	return c.JSON(http.StatusCreated, map[string]string{"status": "applied"})
}

func (h *AppHandler) PostSwitcherToDecapRoute(c *echo.Context) error {
	var req SegmentListUpdateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body format",
		})
	}
	ctx := c.Request().Context()
	if len(req.NodeIDs) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "validation error: node_ids array cannot be empty",
		})
	}

	lastNode := req.NodeIDs[len(req.NodeIDs)-1]
	if !strings.Contains(strings.ToLower(lastNode), "decap") {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "validation error: the last node in the route must be a decap node",
		})
	}
	if len(req.NodeIDs) < 2 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "validation error: route must contain at least a converter and a decap node",
		})
	}
	secondLastNode := req.NodeIDs[len(req.NodeIDs)-2]
	if !strings.Contains(strings.ToLower(secondLastNode), "converter") {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "validation error: a converter node must immediately precede the decap node",
		})
	}
	seenNodes := make(map[string]bool)
	for _, nodeID := range req.NodeIDs {
		if seenNodes[nodeID] {
			errorMessage := fmt.Sprintf("validation error: dupulicate node '%s' is not allowed (loop detected)", nodeID)
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": errorMessage,
			})
		}
		seenNodes[nodeID] = true
	}
	if err := h.encapManager.UpdateSwitcherToDecapRoute(ctx, req.NodeIDs, req.DryRun); err != nil {
		if isValidationError(err) {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]any{
		"message":    "Successfully processed route change request for main encap node",
		"is_dry_run": req.DryRun,
	})
}

func isValidationError(err error) bool {
	return err != nil && len(err.Error()) >= 16 && err.Error()[:16] == "validation error"
}
