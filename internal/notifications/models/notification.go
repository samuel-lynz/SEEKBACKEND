package models

type SSEEvent struct {
	EventName string      `json:"event_name"`
	Payload   interface{} `json:"payload"`
}
