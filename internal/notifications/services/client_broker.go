package services

import (
	"regexp"
	"sync"

	"github.com/samuel-lynz/SEEKBACKEND/internal/notifications/models"
)

type ClientBroker struct {
	clients map[string]map[uint64]chan models.SSEEvent
	nextID  uint64
	mu      sync.Mutex
}

var sseEventNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// NewClientBroker initializes a broadcast broker for real-time user streams
func NewClientBroker() *ClientBroker {
	return &ClientBroker{
		clients: make(map[string]map[uint64]chan models.SSEEvent),
	}
}

// Subscribe registers an independent client stream for a user.
func (b *ClientBroker) Subscribe(userID string) (<-chan models.SSEEvent, func()) {
	b.mu.Lock()
	ch := make(chan models.SSEEvent, 10)
	b.nextID++
	clientID := b.nextID
	if b.clients[userID] == nil {
		b.clients[userID] = make(map[uint64]chan models.SSEEvent)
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
	event := models.SSEEvent{EventName: eventName, Payload: payload}
	b.mu.Lock()
	defer b.mu.Unlock()

	for _, ch := range b.clients[userID] {
		select {
		case ch <- event:
		default:
			// Slow subscribers do not block others
		}
	}
}
