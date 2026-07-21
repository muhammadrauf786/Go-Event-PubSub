# Go Custom Event Dispatcher

![License](https://img.shields.io/badge/license-MIT-blue.svg)

This repository implements a lightweight **In-Memory Pub/Sub Broker** in Go. Modern AI backend systems require decoupling components to ensure scalability. For instance, when a request hits the AI proxy, an event can be dispatched asynchronously to logging modules, billing metrics, or webhook systems without slowing down the primary response time.

> **White-Hat Educational Disclaimer:** This tool is purely for educational backend engineering to understand concurrency patterns (goroutines, channels, mutexes). It complies fully with GitHub's Terms of Service and Community Guidelines. 

## Features
- **Topic-Based Routing:** Isolate domains by topic (e.g., `audit_logs`, `webhook_triggers`).
- **Asynchronous Broadcasting:** Dispatches events in independent goroutines to avoid blocking the main thread.
- **Non-Blocking Delivery:** Uses Go `select` statements to silently drop events if a subscriber's channel buffer is full, preventing system-wide deadlocks caused by a single slow consumer.
- **Thread-Safe Registration:** Uses `sync.RWMutex` to safely manage the subscriber registry under heavy concurrent load.

## Setup & Testing
This project requires Go 1.20+.

```bash
# Run tests
go test ./pubsub/... -v
```

## License
MIT License. See the `LICENSE` file for details.
