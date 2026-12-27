# Contributing

Thanks for your interest in Go Event PubSub.

## Setup

- Go 1.20 or newer
- Clone the repo and run `go test ./pubsub/... -v`

## Process

- Open an issue first for big changes, especially anything that changes delivery semantics.
- Keep the package dependency free unless there is a strong reason.
- Add or update tests for behaviour changes. Run the race detector for concurrency changes: `go test -race ./pubsub/...`
- One focused change per pull request, with a clear description of what changed and how it was tested.
