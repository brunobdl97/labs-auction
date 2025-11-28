# Labs Auction Service

## Overview
This Go service powers the Labs Auction API, enabling users to register, create auctions, submit bids, and query winning bids in near real-time. It exposes REST endpoints via Gin, persists entities in MongoDB, and encapsulates domain rules inside dedicated use cases so the API layer stays thin.

## Architecture
- `cmd/auction`: main entry point that wires environment variables, database connections, and HTTP routes.
- `internal/usecase`: orchestrates domain logic for auctions, bids, and users.
- `internal/infra/api/web/controller`: Gin handlers responsible for request validation and response serialization.
- `internal/infra/database`: repositories that interact with MongoDB collections through the official driver.
- `configuration/database/mongodb`: helper that configures and shares the Mongo connection.

## Prerequisites
- Go 1.20+
- MongoDB instance (local or remote)
- Docker & Docker Compose (optional, for containerized runs)

Create `cmd/auction/.env` with at least:
```
MONGODB_URL=mongodb://localhost:27017
MONGODB_DB=auction
PORT=8080
```

## Run Locally
```
go run cmd/auction/main.go
```
The server listens on `:8080` by default and provides endpoints such as `POST /auction`, `GET /auction/:auctionId`, `POST /bid`, and `GET /auction/winner/:auctionId`.

### Run with Docker Compose
```
docker compose up --build app mongodb
```
This builds the Go binary, starts the API, and provisions MongoDB plus a persistent `mongo-data` volume.

## Testing
Execute all unit tests alongside the use case and repository packages:
```
go test ./...
```
Adopt table-driven tests and stub repositories when Mongo access is unnecessary. HTTP request samples live under `test/generated-requests.http` for manual verification.

## Technology Stack
- Go 1.20 with standard `testing`, `context`, and `log` packages.
- Gin (`github.com/gin-gonic/gin`) for HTTP routing and middleware.
- Official MongoDB Go Driver (`go.mongodb.org/mongo-driver`) for persistence and transactions.
- `github.com/joho/godotenv` to load environment variables in local development.
- Dockerfile + Docker Compose for reproducible deployments.
- Go modules for dependency management and reproducible builds.
