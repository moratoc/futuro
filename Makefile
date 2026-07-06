.PHONY: dev up down logs test lint build migrate

# Inicia o ambiente de desenvolvimento completo
dev:
	docker compose up --build --watch

# Sobe apenas a infraestrutura (Postgres)
up:
	docker compose up postgres -d

# Para todos os serviços
down:
	docker compose down

# Logs em tempo real
logs:
	docker compose logs -f api

# Executa todos os testes (requer Postgres activo via `make up`)
test:
	cd apps/api && DATABASE_URL="postgres://futuro:futuro_dev@localhost:5432/futuro?sslmode=disable" \
	    API_KEY=dev-key go test -race ./...

# Testes de integração apenas
test-integration:
	cd apps/api && DATABASE_URL="postgres://futuro:futuro_dev@localhost:5432/futuro?sslmode=disable" \
	    API_KEY=dev-key go test -race ./test/integration/...

# Lint
lint:
	cd apps/api && golangci-lint run ./...

# Build do binário
build:
	cd apps/api && go build -o bin/futuro-api ./cmd/api

# Aplica migrations manualmente
migrate:
	cd apps/api && DATABASE_URL="postgres://futuro:futuro_dev@localhost:5432/futuro?sslmode=disable" \
	    go run ./cmd/api -- migrate

# Health check da API
health:
	curl -s http://localhost:8080/health | jq .

# Inicia apenas o dashboard em modo dev
dashboard:
	cd apps/dashboard && npm run dev

# Instala dependências do dashboard
dashboard-install:
	cd apps/dashboard && npm install
