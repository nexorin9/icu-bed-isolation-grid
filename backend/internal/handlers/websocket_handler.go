package handlers

import (
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// WebSocket 消息类型
const (
	MsgTypeBedUpdate      = "bed_update"
	MsgTypePatientUpdate  = "patient_update"
	MsgTypeConflictUpdate = "conflict_update"
	MsgTypeAlertUpdate    = "alert_update"
	MsgTypeGridUpdate     = "grid_update"
	MsgTypeSimulationUpdate = "simulation_update"
)

// WebSocketMessage 表示 WebSocket 消息
type WebSocketMessage struct {
	Type      string      `json:"type"`
	Timestamp int64       `json:"timestamp"`
	Data      interface{} `json:"data"`
}

// WebSocketHandler 处理 WebSocket 连接
type WebSocketHandler struct {
	clients    map[*websocket.Conn]bool
	broadcast  chan WebSocketMessage
	register   chan *websocket.Conn
	unregister chan *websocket.Conn
	mu         sync.RWMutex
	upgrader   websocket.Upgrader
}

// NewWebSocketHandler 创建 WebSocket 处理器
func NewWebSocketHandler() *WebSocketHandler {
	h := &WebSocketHandler{
		clients:    make(map[*websocket.Conn]bool),
		broadcast:  make(chan WebSocketMessage, 256),
		register:   make(chan *websocket.Conn),
		unregister: make(chan *websocket.Conn),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				// 允许所有来源（生产环境应限制）
				return true
			},
		},
	}

	// 启动消息处理循环
	go h.run()

	return h
}

// run 处理 WebSocket 连接和消息分发
func (h *WebSocketHandler) run() {
	ticker := time.NewTicker(30 * time.Second) // 心跳间隔
	defer ticker.Stop()

	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Printf("WebSocket client connected. Total clients: %d", len(h.clients))

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				client.Close()
			}
			h.mu.Unlock()
			log.Printf("WebSocket client disconnected. Total clients: %d", len(h.clients))

		case message := <-h.broadcast:
			h.mu.RLock()
			clients := make([]*websocket.Conn, 0, len(h.clients))
			for client := range h.clients {
				clients = append(clients, client)
			}
			h.mu.RUnlock()

			// 向所有客户端发送消息
			for _, client := range clients {
				err := client.WriteJSON(message)
				if err != nil {
					log.Printf("WebSocket write error: %v", err)
					h.mu.Lock()
					delete(h.clients, client)
					client.Close()
					h.mu.Unlock()
				}
			}

		case <-ticker.C:
			// 发送心跳消息
			h.BroadcastMessage(WebSocketMessage{
				Type:      "heartbeat",
				Timestamp: time.Now().Unix(),
				Data:      gin.H{"status": "alive"},
			})
		}
	}
}

// HandleWebSocket 处理 WebSocket 连接请求
func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	// 注册新客户端
	h.register <- conn

	// 设置连接参数
	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	// 读取客户端消息（主要是保持连接）
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket read error: %v", err)
			}
			h.unregister <- conn
			break
		}
	}
}

// BroadcastMessage 广播消息到所有客户端
func (h *WebSocketHandler) BroadcastMessage(message WebSocketMessage) {
	select {
	case h.broadcast <- message:
	default:
		log.Printf("WebSocket broadcast channel full, message dropped")
	}
}

// BroadcastBedUpdate 广播床位更新
func (h *WebSocketHandler) BroadcastBedUpdate(bedID string, action string, data interface{}) {
	h.BroadcastMessage(WebSocketMessage{
		Type:      MsgTypeBedUpdate,
		Timestamp: time.Now().Unix(),
		Data: gin.H{
			"bed_id": bedID,
			"action": action,
			"detail": data,
		},
	})
}

// BroadcastPatientUpdate 广播患者更新
func (h *WebSocketHandler) BroadcastPatientUpdate(patientID string, action string, data interface{}) {
	h.BroadcastMessage(WebSocketMessage{
		Type:      MsgTypePatientUpdate,
		Timestamp: time.Now().Unix(),
		Data: gin.H{
			"patient_id": patientID,
			"action":     action,
			"detail":     data,
		},
	})
}

// BroadcastConflictUpdate 广播冲突更新
func (h *WebSocketHandler) BroadcastConflictUpdate(conflicts interface{}) {
	h.BroadcastMessage(WebSocketMessage{
		Type:      MsgTypeConflictUpdate,
		Timestamp: time.Now().Unix(),
		Data:      conflicts,
	})
}

// BroadcastAlertUpdate 广播预警更新
func (h *WebSocketHandler) BroadcastAlertUpdate(alerts interface{}) {
	h.BroadcastMessage(WebSocketMessage{
		Type:      MsgTypeAlertUpdate,
		Timestamp: time.Now().Unix(),
		Data:      alerts,
	})
}

// BroadcastGridUpdate 广播网格更新
func (h *WebSocketHandler) BroadcastGridUpdate(action string, data interface{}) {
	h.BroadcastMessage(WebSocketMessage{
		Type:      MsgTypeGridUpdate,
		Timestamp: time.Now().Unix(),
		Data: gin.H{
			"action": action,
			"detail": data,
		},
	})
}

// BroadcastSimulationUpdate 广播模拟更新
func (h *WebSocketHandler) BroadcastSimulationUpdate(action string, data interface{}) {
	h.BroadcastMessage(WebSocketMessage{
		Type:      MsgTypeSimulationUpdate,
		Timestamp: time.Now().Unix(),
		Data: gin.H{
			"action": action,
			"detail": data,
		},
	})
}

// GetClientCount 获取当前连接的客户端数量
func (h *WebSocketHandler) GetClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// Close 关闭所有 WebSocket 连接
func (h *WebSocketHandler) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients {
		client.Close()
	}
	h.clients = make(map[*websocket.Conn]bool)
}
