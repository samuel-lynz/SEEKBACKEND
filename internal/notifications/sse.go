package notifications

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sync"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/auth"
)

type SSEEvent struct {
	EventName string      `json:"event_name"`
	Payload   interface{} `json:"payload"`
}

type ClientBroker struct {
	clients map[string]map[uint64]chan SSEEvent
	nextID  uint64
	mu      sync.Mutex
}

var sseEventNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// NewClientBroker initializes a broadcast broker for real-time user streams
func NewClientBroker() *ClientBroker {
	return &ClientBroker{
		clients: make(map[string]map[uint64]chan SSEEvent),
	}
}

// Subscribe registers an independent client stream for a user.
func (b *ClientBroker) Subscribe(userID string) (<-chan SSEEvent, func()) {
	b.mu.Lock()
	ch := make(chan SSEEvent, 10)
	b.nextID++
	clientID := b.nextID
	if b.clients[userID] == nil {
		b.clients[userID] = make(map[uint64]chan SSEEvent)
	}
	b.clients[userID][clientID] = ch
	b.mu.Unlock()

	var unsubscribeOnce sync.Once
	unsubscribe := func() {
		unsubscribeOnce.Do(func() {
			b.mu.Lock()
			defer b.mu.Unlock()
			userClients := b.clients[userID]
			if client, exists := userClients[clientID]; exists {
				delete(userClients, clientID)
				close(client)
				if len(userClients) == 0 {
					delete(b.clients, userID)
				}
			}
		})
	}
	return ch, unsubscribe
}

// Broadcast sends an event to every open stream for a specific user.
func (b *ClientBroker) Broadcast(userID string, eventName string, payload interface{}) {
	if !sseEventNamePattern.MatchString(eventName) {
		return
	}
	event := SSEEvent{EventName: eventName, Payload: payload}
	b.mu.Lock()
	defer b.mu.Unlock()

	for _, ch := range b.clients[userID] {
		select {
		case ch <- event:
		default:
			// A slow subscriber must not block delivery to other subscribers.
		}
	}
}

// HandleSSEStream handles GET /events/stream (Persistent connection for live frontend notifications)
func (b *ClientBroker) HandleSSEStream() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		// Set required headers for Server-Sent Events
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache, no-transform")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")

		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
			return
		}

		// Register client channel
		eventChan, unsubscribe := b.Subscribe(sessionUser.UserID)
		defer unsubscribe()

		if _, err := fmt.Fprint(w, "event: connected\ndata: {\"status\":\"stream_established\"}\n\n"); err != nil {
			return
		}
		flusher.Flush()

		heartbeat := time.NewTicker(15 * time.Second)
		defer heartbeat.Stop()

		for {
			select {
			case <-r.Context().Done():
				return
			case <-heartbeat.C:
				if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
					return
				}
				flusher.Flush()
			case event, open := <-eventChan:
				if !open {
					return
				}
				data, err := json.Marshal(event.Payload)
				if err != nil {
					continue
				}
				if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.EventName, string(data)); err != nil {
					return
				}
				flusher.Flush()
			}
		}
	}
}
