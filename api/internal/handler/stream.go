package handler

import (
	"log/slog"

	"github.com/eyprz/d4s/api/internal/domain"
	"github.com/labstack/echo/v5"
)

func (h *AppHandler) HandleWebSocket(c *echo.Context) error {
	conn, err := h.upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		slog.Error("Failed to upgrade websocket", slog.String("error", err.Error()))
		return err
	}
	defer conn.Close()

	h.mu.Lock()
	h.clients[conn] = true
	h.mu.Unlock()

	slog.Info("WebSocket client connected", slog.String("remote_ip", c.RealIP()))

	initialTopology := h.state.GetTopology()
	if err := conn.WriteJSON(map[string]any{"type": "topology_update", "data": initialTopology}); err != nil {
		slog.Error("Failed to send initial topology", slog.String("error", err.Error()))
	}

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
	h.mu.Lock()
	delete(h.clients, conn)
	h.mu.Unlock()

	slog.Info("WebSocket client disconnected", slog.String("remote_ip", c.RealIP()))
	return nil
}

func (h *AppHandler) BroadcastTopology(topo domain.Topology) {
	h.mu.Lock()
	defer h.mu.Unlock()

	payload := map[string]any{
		"type": "topology_update",
		"data": topo,
	}
	for client := range h.clients {
		err := client.WriteJSON(payload)
		if err != nil {
			client.Close()
			delete(h.clients, client)
		}
	}
}
