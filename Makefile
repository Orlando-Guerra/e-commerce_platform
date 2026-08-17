.PHONY: help up down logs ps \
	migrate-up migrate-down migrate-new \
	be-run be-build be-test be-test-race be-tidy \
	fe-install fe-dev fe-build fe-test fe-lint \
	e2e \
	test-all

# Carga las variables del backend (DATABASE_URL, etc.) si el archivo existe.
# El "-" delante de include hace que no falle si backend/.env todavía no
# existe (por ejemplo, la primera vez que se clona el repo).
-include backend/.env
export

help: ## Muestra esta ayuda
	@grep -E '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*## "}; {printf "  %-16s %s\n", $$1, $$2}'

## --- Docker / base de datos ---------------------------------------------

up: ## Levanta Postgres en segundo plano
	docker compose up -d

down: ## Detiene los contenedores (conserva el volumen de datos)
	docker compose down

logs: ## Sigue los logs de los contenedores
	docker compose logs -f

ps: ## Muestra el estado de los contenedores
	docker compose ps

## --- Migraciones (requiere la CLI "migrate": github.com/golang-migrate/migrate) --

migrate-up: ## Aplica todas las migraciones pendientes
	migrate -path backend/migrations -database "$(DATABASE_URL)" up

migrate-down: ## Revierte la última migración
	migrate -path backend/migrations -database "$(DATABASE_URL)" down 1

migrate-new: ## Crea un par de archivos de migración nuevos. Uso: make migrate-new NAME=nombre_migracion
	migrate create -ext sql -dir backend/migrations -seq $(NAME)

## --- Backend (Go) ---------------------------------------------------------

be-run: ## Arranca el servidor de la API en modo desarrollo
	cd backend && go run ./cmd/api

be-build: ## Compila el binario del servidor
	cd backend && go build -o ecommerce-api ./cmd/api

be-test: ## Corre los tests del backend
	cd backend && go test ./...

be-test-race: ## Corre los tests del backend con el detector de carreras
	cd backend && go test -race ./...

be-tidy: ## Ordena las dependencias del módulo Go
	cd backend && go mod tidy

seed: ## Llena el catálogo con datos realistas de dummyjson.com (solo desarrollo)
	cd backend && go run ./cmd/seed

## --- Frontend (Vite + React) ------------------------------------------

fe-install: ## Instala las dependencias del frontend
	cd frontend && npm install

fe-dev: ## Arranca el frontend en modo desarrollo
	cd frontend && npm run dev

fe-build: ## Compila el frontend para producción
	cd frontend && npm run build

fe-test: ## Corre los tests del frontend
	cd frontend && npm run test

fe-lint: ## Corre el linter del frontend
	cd frontend && npm run lint

## --- End-to-end (Playwright, desde la Fase 9) --------------------------

e2e-install: ## Instala las dependencias de las pruebas end-to-end (una sola vez, y cada vez que cambien)
	cd e2e && npm install
	cd e2e && npx playwright install chromium

# Requiere: Postgres levantado (make up) y el backend corriendo (make
# be-run) en otra terminal — Playwright arranca el frontend solo si hace
# falta, pero no puede levantar Docker ni el servidor Go por ti. Ver
# docs/PRUEBAS.md para el detalle completo, incluidos los dos escenarios
# que se saltan solos sin claves reales de Stripe.
e2e: ## Corre los tests end-to-end con Playwright (requiere Postgres + backend ya corriendo)
	cd e2e && npx playwright test

## --- Todo junto -----------------------------------------------------------

# be-test-race corre TODO el backend con el detector de carreras,
# incluidas las pruebas de integración contra Postgres real (ver
# docs/PRUEBAS.md) — por eso test-all también depende de "up" (Postgres
# levantado) antes de empezar.
#
# e2e NO es una dependencia de este target: a diferencia de las otras
# capas, necesita el backend corriendo como un PROCESO APARTE y de larga
# duración (no algo que "go test" pueda arrancar y apagar solo), y
# automatizar eso de forma segura en un Makefile en Windows (arrancarlo
# en segundo plano y garantizar que se apague después, incluso si algo
# falla) es más frágil que pedir un segundo comando — con "go run"
# terminando en un proceso hijo separado del propio proceso, hay riesgo
# real de dejar el backend huérfano corriendo en el puerto 8080. Se
# prefiere explícito y confiable sobre "todo en un solo comando" a
# costa de un poco de magia.
test-all: up be-test-race fe-test ## Corre backend (-race, incluye integración) + frontend. Para e2e, ver el target "e2e".
	@echo ""
	@echo "Backend y frontend: OK."
	@echo "Para las pruebas end-to-end, en otra terminal: 'make be-run', y luego 'make e2e' aquí."
