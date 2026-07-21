# Product Requirements Document (PRD)

**Project Title:** Go Custom Event Dispatcher (Go Event PubSub)
**Category:** Python & Go - Advanced AI & Custom Engines
**Target Audience:** Backend Engineers, System Architects.

## 1. Executive Summary & Objective
To build loosely coupled, asynchronous AI microservices, an internal Event Dispatcher (Publish/Subscribe pattern) is essential. This project implements an in-memory Go PubSub broker using Go channels and goroutines, allowing different components of an application (like logging, webhook triggers, and metric collection) to subscribe to events asynchronously.

## 2. Core Features & Capabilities
- **Topic-Based Routing:** Publishers send messages to specific string-based topics.
- **Dynamic Subscriptions:** Subscribers can dynamically subscribe or unsubscribe to topics using Go channels.
- **Asynchronous Delivery:** Events are broadcasted to all subscribers of a topic asynchronously via goroutines to prevent blocking the publisher.

## 3. Technical Specifications & Architecture
- **Language:** Go 1.20+
- **Key Packages:** `sync`, `time`

### 3.1 Required Directory Structure
```text
Go_Event_PubSub/
├── Go_Event_PubSub_PRD.md
├── README.md
├── go.mod
├── .gitignore
├── LICENSE
├── pubsub/
│   └── broker.go
└── pubsub/
    └── broker_test.go
```

## 4. Organic Git & Anti-Bot Strategy
- **README Style:** Go Concurrency Patterns.
- **Commit Strategy:** 
  - `init go event pubsub broker`
  - `implement topic subscription and mutex locking`
  - `add asynchronous broadcast and unit tests`

## 5. Security & Edge Cases
- **Concurrent Maps:** Uses `sync.RWMutex` to protect the internal topic map from concurrent read/write panics.
- **Channel Deadlocks:** Employs non-blocking sends or buffered channels to prevent slow subscribers from deadlocking the entire broker.
