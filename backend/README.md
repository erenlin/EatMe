# EatMe Backend

This is the Go HTTP backend for EatMe.

For full setup instructions, see the [root README](../README.md) and the [Local Database Setup Guide](../docs/LOCAL_DATABASE_SETUP.md).

## Structure

- `cmd/server` — application entry point
- `internal/api` — HTTP routes and middleware
- `internal/controller` — request handling and response encoding
- `internal/store` — database access (PostgreSQL)
- `internal/domain` — core domain types
- `internal/config` — environment configuration

## Run Locally

Configure environment variables first (see root README), then from the backend directory:

```bash
go run ./cmd/server
```

The server listens on port 8080 by default. Verify with:

```bash
curl -i http://localhost:8080/health
```

## Test

```bash
go vet ./...
go test ./...
```

## Endpoints

| Feature | Endpoints |
| --- | --- |
| Authentication | `POST /create`, `POST /login`, `GET /me` |
| Saved foods | `GET /items`, `POST /items` |
| Food types | `GET /variants`, `POST /variants` |
| Inventory | `GET /variants/{id}/instances`, `POST /instances`, `POST /instances/use` |
| Expiration settings | `GET /variants/{id}/expiry`, `POST /variants/{id}/expiry`, `DELETE /variants/{id}/expiry` |
| Recipes | `GET /recipes`, `POST /recipes` |
| Recipe ingredients | `GET /recipes/{id}/ingredients`, `POST /recipes/{id}/ingredients` |
| Cook recipe | `POST /recipes/cook` |
| Shopping list | `GET /restock`, `POST /recipes/{id}/restock`, `POST /restock/resolve` |
| Sharing | `GET /grants`, `POST /grants`, `POST /grants/{id}/revoke` |
| Health check | `GET /health` |
