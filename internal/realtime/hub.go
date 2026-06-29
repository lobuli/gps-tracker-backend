package realtime

import (
	"gps-tracker-backend/internal/models"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

type LocationEvent struct {
	Type     string              `json:"type"`
	DeviceID string              `json:"device_id"`
	Data     models.StoredUpdate `json:"data"`
}

type subscriber struct {
	id       uint64
	deviceID string
	ch       chan LocationEvent
}

type Hub struct {
	mu       sync.RWMutex
	subs     map[uint64]*subscriber
	nextID   atomic.Uint64
	upgrader websocket.Upgrader
}

func NewHub() *Hub {
	return &Hub{
		subs: make(map[uint64]*subscriber),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

func (h *Hub) Publish(update models.StoredUpdate) {
	event := LocationEvent{
		Type:     "location_update",
		DeviceID: update.DeviceID,
		Data:     update,
	}

	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, sub := range h.subs {
		if sub.deviceID != "" && sub.deviceID != update.DeviceID {
			continue
		}
		select {
		case sub.ch <- event:
		default:
		}
	}
}

func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	deviceID := strings.TrimSpace(r.URL.Query().Get("device_id"))
	sub := h.addSubscriber(deviceID)
	defer h.removeSubscriber(sub.id)

	done := make(chan struct{})
	go h.writeLoop(conn, sub, done)

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			close(done)
			return
		}
	}
}

func (h *Hub) addSubscriber(deviceID string) *subscriber {
	sub := &subscriber{
		id:       h.nextID.Add(1),
		deviceID: deviceID,
		ch:       make(chan LocationEvent, 64),
	}

	h.mu.Lock()
	h.subs[sub.id] = sub
	h.mu.Unlock()
	return sub
}

func (h *Hub) removeSubscriber(id uint64) {
	h.mu.Lock()
	sub, ok := h.subs[id]
	if ok {
		delete(h.subs, id)
	}
	h.mu.Unlock()

	if ok {
		close(sub.ch)
	}
}

func (h *Hub) writeLoop(conn *websocket.Conn, sub *subscriber, done <-chan struct{}) {
	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-done:
			return
		case event, ok := <-sub.ch:
			if !ok {
				return
			}
			_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteJSON(event); err != nil {
				return
			}
		case <-ticker.C:
			_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
