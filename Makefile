
GOVERSION=1.27.0

APP="helix"

.SILENT:

build:
	echo "building ${APP} 👷🏽‍♀️🛠️"
	go build -o ./bin/helix ./cmd/main.go

api: build
	@echo "🚀 Starting ${APP} API"
	@if [ ! -f .env ]; then echo "⚠️  Warning: .env file not found"; fi
	set -a && [ -f .env ] && . ./.env; set +a && \
	./bin/helix api

tidy:
	go mod tidy -go=${GOVERSION}

migrate-up: build
	@echo "running migrate up with step=1"
	./bin/helix migrate up --steps 1

migrate-force:
	@echo "running migrate up with step=1"
	./bin/helix migrate up --steps 1 --force

migrate-down:
	@echo "running migrate down with step=1"
	./bin/helix migrate down

migrate-version:
	@echo "getting migration state"
	./bin/helix migrate version
