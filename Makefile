.PHONY: dev/backend dev/frontend build test up down tidy

# ── Development ──────────────────────────────────────────────────────────────

# Run the Go API server (postgres must be running: make up)
dev/backend: web/dist
	go run ./cmd/server

# Run the Vite dev server (proxies /api to localhost:8080)
dev/frontend: web/node_modules
	cd web && npm run dev

# ── Build ─────────────────────────────────────────────────────────────────────

build: bin/server

bin/server: build/frontend go.sum $(shell find . -name '*.go')
	mkdir -p bin
	go build -o bin/server ./cmd/server

build/frontend: web/dist

web/dist: web/node_modules web/src web/index.html web/vite.config.ts web/tsconfig.json
	cd web && npm run build

web/node_modules: web/package.json web/package-lock.json
	cd web && npm ci
	@touch web/node_modules  # update mtime so make doesn't rebuild unnecessarily

# ── Test ──────────────────────────────────────────────────────────────────────

test:
	go test ./...

# ── Docker ────────────────────────────────────────────────────────────────────

# Start postgres for local development
up:
	docker compose up -d db

down:
	docker compose down

# Build and run the full stack in Docker
docker/up:
	docker compose up --build

# ── Misc ──────────────────────────────────────────────────────────────────────

tidy:
	go mod tidy
