package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/auth"
	"github.com/samuel-lynz/SEEKBACKEND/internal/notifications/services"
)

type NotificationHandler struct {
	broker *services.ClientBroker
}

func NewNotificationHandler(broker *services.ClientBroker) *NotificationHandler {
	return &NotificationHandler{broker: broker}
}

// HandleSSEStream handles GET /events/stream (Persistent connection for live frontend notifications)
func (h *NotificationHandler) HandleSSEStream() http.HandlerFunc {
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
		eventChan, unsubscribe := h.broker.Subscribe(sessionUser.UserID)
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
