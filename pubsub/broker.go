package pubsub

import (
	"sync"
)

// Event represents a message passed through the broker.
type Event struct {
	Topic   string
	Payload interface{}
}

// Broker manages subscriptions and broadcasts events.
type Broker struct {
	subscribers map[string][]chan Event
	mu          sync.RWMutex
}

// NewBroker initializes a new PubSub broker.
func NewBroker() *Broker {
	return &Broker{
		subscribers: make(map[string][]chan Event),
	}
}

// Subscribe returns a read-only channel to listen for events on a specific topic.
// bufferSize determines how many events the channel can hold before it drops/blocks.
func (b *Broker) Subscribe(topic string, bufferSize int) <-chan Event {
	ch := make(chan Event, bufferSize)

	b.mu.Lock()
	b.subscribers[topic] = append(b.subscribers[topic], ch)
	b.mu.Unlock()

	return ch
}

// Publish sends an event to all subscribers of the topic asynchronously.
func (b *Broker) Publish(topic string, payload interface{}) {
	b.mu.RLock()
	subs, found := b.subscribers[topic]
	b.mu.RUnlock()

	if !found {
		return
	}

	event := Event{
		Topic:   topic,
		Payload: payload,
	}

	for _, ch := range subs {
		go func(subscriber chan Event) {
			// Non-blocking send to prevent slow subscribers from stalling goroutines
			select {
			case subscriber <- event:
			default:
				// Buffer full; event dropped
			}
		}(ch)
	}
}
