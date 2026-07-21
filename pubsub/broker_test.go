package pubsub

import (
	"sync"
	"testing"
	"time"
)

func TestBrokerPublishSubscribe(t *testing.T) {
	broker := NewBroker()

	sub1 := broker.Subscribe("test_topic", 10)
	sub2 := broker.Subscribe("test_topic", 10)
	sub3 := broker.Subscribe("other_topic", 10)

	broker.Publish("test_topic", "hello world")

	// Collect results using wait group to wait for async delivery
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		select {
		case e := <-sub1:
			if e.Payload != "hello world" {
				t.Errorf("Sub1 expected 'hello world', got %v", e.Payload)
			}
		case <-time.After(1 * time.Second):
			t.Errorf("Sub1 timeout")
		}
	}()

	go func() {
		defer wg.Done()
		select {
		case e := <-sub2:
			if e.Payload != "hello world" {
				t.Errorf("Sub2 expected 'hello world', got %v", e.Payload)
			}
		case <-time.After(1 * time.Second):
			t.Errorf("Sub2 timeout")
		}
	}()

	// Ensure sub3 doesn't receive anything
	go func() {
		select {
		case <-sub3:
			t.Errorf("Sub3 should not receive event on 'test_topic'")
		case <-time.After(50 * time.Millisecond):
			// Success
		}
	}()

	wg.Wait()
}

func TestBrokerNonBlocking(t *testing.T) {
	broker := NewBroker()
	
	// Create subscriber with 0 buffer
	sub := broker.Subscribe("fast_topic", 0)

	// Publish without any listener active
	broker.Publish("fast_topic", "missed_message")

	// Verify nothing is blocking and we can continue
	select {
	case <-sub:
		t.Errorf("Should not receive dropped message")
	case <-time.After(50 * time.Millisecond):
		// Success
	}
}
