package handler

import (
	"net/http"
	"sync"

	"github.com/eyprz/d4s/api/internal/config"
	"github.com/eyprz/d4s/api/internal/domain"
	"github.com/eyprz/d4s/api/internal/encap"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type AppHandler struct {
	cfg          *config.Config
	state        *domain.State
	encapManager *encap.Manager

	upgrader websocket.Upgrader
	clients  map[*websocket.Conn]bool
	mu       sync.Mutex
}

func NewAppHandler(cfg *config.Config, state *domain.State, encapManagr *encap.Manager) *AppHandler {
	return &AppHandler{
		cfg:          cfg,
		state:        state,
		encapManager: encapManagr,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
		clients: make(map[*websocket.Conn]bool),
	}
}

func SetupRoutes(e *echo.Echo, h *AppHandler) {
	e.Use(SlogMiddleware())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: h.cfg.Server.AllowedOrigins,
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
	}))

	v1 := e.Group("/api/v1")
	v1.GET("/ui/config", h.GetUIConfig)
	v1.GET("/topology", h.GetTopology)
	v1.GET("/srv6/nodes/:node_id", h.GetNodeDetails)
	v1.GET("/srv6/encap_segmentlist/:node_id", h.GetEncapSegmentList)
	v1.POST("/srv6/policies", h.PostSRv6Policy)
	v1.POST("/srv6/config/switcher_to_decap", h.PostSwitcherToDecapRoute)

	v1.GET("/ws/stream", h.HandleWebSocket)
}
