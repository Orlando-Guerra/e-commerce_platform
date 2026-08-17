# E-commerce con pasarela de pagos

Tienda en línea con carrito, checkout y pago con Stripe (modo test).
Backend en Go con arquitectura hexagonal, frontend en React + TypeScript.
Proyecto de aprendizaje: cuarto de una serie, enfocado en profundizar en
Go, arquitectura hexagonal y el flujo completo de una pasarela de pagos.

Documentación completa en [`docs/`](docs/):

- [`docs/ARQUITECTURA.md`](docs/ARQUITECTURA.md) — arquitectura hexagonal aplicada a este repo
- [`docs/CONTEXTO.md`](docs/CONTEXTO.md) — estado actual del proyecto, se actualiza por fase
- [`docs/APRENDIZAJE.md`](docs/APRENDIZAJE.md) — conceptos nuevos explicados en simple
- [`docs/PAGOS.md`](docs/PAGOS.md) — seguridad en el flujo de pagos (desde la Fase 5)
- [`docs/PRUEBAS.md`](docs/PRUEBAS.md) — cómo correr cada tipo de test (desde la Fase 9)

## Requisitos

- Go 1.23+
- Node 20+
- Docker + Docker Compose
- [`golang-migrate` CLI](https://github.com/golang-migrate/migrate) (`go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest`)
- [Stripe CLI](https://stripe.com/docs/stripe-cli) (solo para probar webhooks en local, desde la Fase 6)
- `make`

## Arranque rápido

```bash
# 1. Copiar las plantillas de variables de entorno
cp .env.example .env
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env.local

# 2. Levantar Postgres
make up

# 3. Backend (en una terminal)
make be-run

# 4. Frontend (en otra terminal)
make fe-install
make fe-dev
```

Backend: http://localhost:8080 · Frontend: http://localhost:5173

Ver todos los comandos disponibles:

```bash
make help
```

## Estructura del repositorio

```
backend/     API en Go, arquitectura hexagonal (ver docs/ARQUITECTURA.md)
frontend/    React + TypeScript + Vite + Tailwind + TanStack Query
e2e/         Tests end-to-end con Playwright (desde la Fase 9)
docs/        Documentación del proyecto
```
