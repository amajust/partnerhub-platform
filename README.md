# Admin System Go API

This project is a GoFiber API for listing mitra from the rekosistem-rekoverse-v2.field_workers table.

## Setup

1. Copy `config.env` and update with your MySQL credentials.
2. Run `go mod tidy` to install dependencies.
3. Start the server with `go run main.go`.

## Endpoint

- `GET /mitra`: Returns a list of mitra (field workers).
