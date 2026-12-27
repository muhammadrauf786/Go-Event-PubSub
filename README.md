# Go Event PubSub: In-Memory Publish Subscribe Broker

A small in-memory pub/sub broker in Go for decoupling side effects inside one process, built with channels, goroutines, and a mutex-guarded topic registry.

Full write-up: https://muhammadrauf.com/go-pub-sub-broker/

## Features

- Topic based routing with string topics such as `audit_logs` and `webhook_triggers`
- One buffered channel per subscriber, buffer size chosen by the caller
- Asynchronous fan-out, one goroutine per subscriber per event
- Non-blocking delivery: a full subscriber buffer drops the event instead of stalling the broker
- `sync.RWMutex` guarding the subscriber registry
- No external dependencies, standard library only

## Installation

Requires Go 1.20 or newer, matching `go.mod` (module `event_pubsub`).

```bash
git clone https://github.com/muhammadrauf786/Go-Event-PubSub.git
cd Go-Event-PubSub
go test ./pubsub/... -v
```

## Usage

```go
broker := pubsub.NewBroker()
audit := broker.Subscribe("audit_logs", 100)

go func() {
    for event := range audit {
        fmt.Println(event.Topic, event.Payload)
    }
}()

broker.Publish("audit_logs", "request completed")
```

`Publish` is fire-and-forget. It returns no error and no delivered count. A topic with no subscribers drops the event silently.

## Configuration

No configuration files or environment variables. The only tuning knob is the buffer size passed to `Subscribe(topic, bufferSize)`. Size it from your publish rate and consumer latency. A zero buffer means the receiver must be waiting at publish time or the event drops.

## Testing

```bash
go test ./pubsub/... -v
```

Two tests cover fan-out with topic isolation and non-blocking drop with a zero buffer. Run them on your machine before depending on the package.

## Limitations

- No `Unsubscribe` method. Subscriptions live for the life of the broker and channels are never closed.
- No persistence, replay, or delivery guarantee. At-most-once, in-memory only, single process.
- Silent drops when a subscriber buffer is full, with no counter or callback.
- `Payload` is `interface{}`, so type safety is the caller's job.
- A negative buffer size panics in `make`; it is not validated.
- For cross-service or durable events use a real broker such as NATS, Kafka, or Redis Streams.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT. See [LICENSE](LICENSE). Copyright holder as stated in the LICENSE file.

Maintainer: Muhammad Rauf. Related work: https://muhammadrauf.com/ai-solutions/
