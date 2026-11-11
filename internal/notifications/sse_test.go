package notifications

import (
	"testing"
	"time"
)

func TestBroadcastReachesEveryUserStream(t *testing.T) {
	broker := NewClientBroker()
	firstStream, unsubscribeFirst := broker.Subscribe("user-1")
	secondStream, unsubscribeSecond := broker.Subscribe("user-1")
	defer unsubscribeFirst()
	defer unsubscribeSecond()

	broker.Broadcast("user-1", "order_updated", map[string]string{"id": "order-1"})
	for index, stream := range []<-chan SSEEvent{firstStream, secondStream} {
		select {
		case event := <-stream:
			if event.EventName != "order_updated" {
				t.Errorf("stream %d got event name %q", index, event.EventName)
			}
		case <-time.After(time.Second):
			t.Fatalf("stream %d did not receive broadcast", index)
		}
	}
}

func TestUnsubscribeOnlyClosesItsStream(t *testing.T) {
	broker := NewClientBroker()
	firstStream, unsubscribeFirst := broker.Subscribe("user-1")
	secondStream, unsubscribeSecond := broker.Subscribe("user-1")
	unsubscribeFirst()
	unsubscribeFirst()
	defer unsubscribeSecond()

	if _, open := <-firstStream; open {
		t.Fatal("unsubscribed stream should be closed")
	}
	broker.Broadcast("user-1", "notice", "still connected")
	select {
	case event, open := <-secondStream:
		if !open || event.Payload != "still connected" {
			t.Fatalf("second stream got event=%+v open=%t", event, open)
		}
	case <-time.After(time.Second):
		t.Fatal("unsubscribing first stream affected second stream")
	}
}

func TestBroadcastDropsInvalidEventNames(t *testing.T) {
	broker := NewClientBroker()
	stream, unsubscribe := broker.Subscribe("user-1")
	defer unsubscribe()

	broker.Broadcast("user-1", "notice\ndata: injected", "payload")
	select {
	case event := <-stream:
		t.Fatalf("invalid event name was broadcast: %+v", event)
	default:
	}
}
