# Go Boilerplate

Production-ready Go REST API starter — batteries included.

## Stack

| Layer | Technology |
|---|---|
| Framework | [Gin](https://github.com/gin-gonic/gin) |
| ORM | [GORM](https://gorm.io) + PostgreSQL |
| Cache / Sessions | Redis |
| Auth | JWT (access + refresh via `golang-jwt/jwt`) |
| Logging | [zerolog](https://github.com/rs/zerolog) |
| Validation | [go-playground/validator](https://github.com/go-playground/validator) |
| Migrations | [golang-migrate](https://github.com/golang-migrate/migrate) |
| Docs | Swagger via [swaggo](https://github.com/swaggo/swag) |
| Live Reload | [Air](https://github.com/air-verse/air) |

---

## Project Layout

```
.
├── cmd/api/            # main entrypoint
├── internal/
│   ├── auth/           # JWT service (issue, validate, revoke)
│   ├── config/         # env-based configuration
│   ├── database/       # Postgres + Redis connection + migrations
│   ├── handlers/       # HTTP handlers (auth, user, …)
│   ├── middleware/      # RequestID, Logger, Recovery, CORS, Auth, RateLimiter
│   ├── models/         # GORM models + DTOs
│   ├── repository/     # Data access layer (interfaces + GORM impl)
│   ├── routes/         # Route registration
│   └── server/         # http.Server wrapper
├── migrations/         # SQL migrations (up/down)
├── pkg/
│   ├── logger/         # zerolog factory
│   ├── response/       # JSON envelope helpers
│   └── validator/      # validation wrapper with human messages
├── .air.toml           # live-reload config
├── .env.example        # copy to .env and fill in
├── docker-compose.yml  # Postgres + Redis + API
├── Dockerfile          # multi-stage scratch image
└── Makefile            # all dev commands
```

---

## Quick Start

```bash
# 1. Clone and enter
git clone https://github.com/yourorg/go-boilerplate && cd go-boilerplate

# 2. Configure environment
cp .env.example .env
# edit .env — at minimum set JWT_ACCESS_SECRET and JWT_REFRESH_SECRET

# 3. Start Postgres + Redis
make docker-up

# 4. Run migrations
make migrate-up

# 5. Start API with live reload
make dev
# or without live reload: make run
```

API is now available at **http://localhost:8080**.  
Swagger UI: **http://localhost:8080/swagger/index.html**

---

## API Endpoints

### Auth
| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/api/v1/auth/register` | — | Register new user |
| POST | `/api/v1/auth/login` | — | Login, receive token pair |
| POST | `/api/v1/auth/refresh` | — | Refresh access token |
| POST | `/api/v1/auth/logout` | ✓ | Revoke refresh token |
| GET  | `/api/v1/auth/me` | ✓ | Current user profile |

### Users (admin)
| Method | Path | Auth | Description |
|---|---|---|---|
| GET    | `/api/v1/users` | admin | List users (paginated) |
| GET    | `/api/v1/users/:id` | admin | Get user by ID |
| PUT    | `/api/v1/users/me` | ✓ | Update own profile |
| DELETE | `/api/v1/users/:id` | admin | Soft-delete user |

---

## Common Make Commands

```bash
make build          # compile binary
make run            # compile + run
make dev            # live-reload with Air
make test           # run tests with race detector
make lint           # golangci-lint
make swag           # regenerate Swagger docs
make migrate-up     # apply all migrations
make migrate-down   # roll back one migration
make migrate-create NAME=add_posts   # new migration pair
make help           # full command list
```

---

## Adding a New Module

1. Add the model to `internal/models/`
2. Add repository interface + GORM impl in `internal/repository/`
3. Add handler in `internal/handlers/`
4. Register routes in `internal/routes/routes.go`
5. Create migration: `make migrate-create NAME=create_<table>`

---

## Environment Variables

See `.env.example` — every variable has a sensible default except the two JWT secrets, which **must** be set.

---

## License

MIT
