# Contexto del proyecto

Este documento se actualiza al cerrar cada fase. Refleja el estado real del
proyecto, no el plan original.

## Estado actual: Fase 8 completada

### Herramientas verificadas (2026-08-15)

| Herramienta     | Versión                  |
|-----------------|---------------------------|
| Go              | 1.26.5 (windows/amd64)    |
| Node            | v24.14.1                  |
| npm             | 11.11.0                   |
| Docker          | 29.2.1                    |
| Docker Compose  | v5.0.2                    |
| Git             | 2.53.0                    |
| Stripe CLI      | No instalada (se instala en la Fase 6, necesaria para `stripe listen --forward-to`) |

### Decisiones de negocio (Fase 0)

- **Pasarela de pago:** Stripe, modo test, SDK oficial `stripe-go`.
- **Checkout:** admitía invitado y usuario registrado — **revertido después
  de la Fase 9** (ver la sección "Corrección post-Fase 9" más abajo):
  ahora el carrito y el checkout exigen sesión iniciada, sin excepción. La
  búsqueda de un pedido por número + email (sin cuenta) SÍ se conserva —
  es solo una consulta, no una forma de comprar.
- **Envíos:** se captura una dirección de envío básica por pedido. Sin
  cálculo de costos de envío, sin múltiples direcciones guardadas, sin
  integración con transportistas.
- **Moneda:** una sola, **USD**, 2 decimales. Los montos se guardan como
  enteros en centavos (ver regla de seguridad en `docs/PAGOS.md`, que se
  crea en la Fase 6).

### Configuración inicial de git y Go

- Repositorio git inicializado en la raíz del proyecto, rama por defecto `main`.
- Rama de trabajo actual: `feature/setup-inicial`.
- Módulo Go inicializado en `backend/`, path del módulo: `ecommerce/backend`.
- Aún no hay commits: el primer commit se hará al cerrar la Fase 1, cuando
  exista el esqueleto completo (backend + frontend + docker-compose + Makefile).

## Fase 1 — Esqueleto, Docker y configuración

### Qué se construyó

- **`docker-compose.yml`**: un solo servicio, `postgres:16`, con volumen
  nombrado `pgdata` (persiste entre `docker compose down`) y `healthcheck`
  con `pg_isready`.
- **Configuración por variables de entorno**, tres archivos `.env.example`:
  - raíz (`.env.example`): credenciales de Postgres para docker-compose.
  - `backend/.env.example`: puerto del servidor, `DATABASE_URL`,
    `CORS_ALLOWED_ORIGINS`, `JWT_SECRET`, claves de Stripe (placeholders
    hasta la Fase 5/6).
  - `frontend/.env.example`: `VITE_API_URL`.
  - `.gitignore` excluye los `.env` reales; solo los `.env.example` van al repo.
- **Backend (Go)**: esqueleto completo de carpetas de la arquitectura
  hexagonal (`dominio/`, `aplicacion/`, `infraestructura/`, `api/`), más
  `internal/infraestructura/config/config.go` (carga `.env` + variables de
  entorno reales, con las de entorno real ganando sobre el archivo) y
  `internal/api/middleware/cors.go`. `cmd/api/main.go` arranca un servidor
  HTTP mínimo con un único endpoint `GET /salud` para probar que todo el
  cableado funciona. Se explica el porqué de la carpeta `config/` (no
  estaba en el árbol original) en `docs/ARQUITECTURA.md`.
- **Frontend (React + TS + Vite)**: escafoldado con `create-vite`
  (plantilla `react-ts`), más Tailwind CSS v4 (`@tailwindcss/vite`),
  TanStack Query, y Vitest + React Testing Library configurados y
  funcionando. Carpetas `api/`, `componentes/`, `paginas/`, `hooks/`,
  `estado/` creadas. La app de ejemplo (`App.tsx` + `useSaludBackend.ts`)
  consulta `GET /salud` del backend con TanStack Query, solo para probar
  el circuito completo; se reemplaza por las pantallas reales en la Fase 7.
- **`Makefile`** con targets para Docker (`up`, `down`, `logs`, `ps`),
  migraciones (`migrate-up`, `migrate-down`, `migrate-new`), backend
  (`be-run`, `be-build`, `be-test`, `be-test-race`, `be-tidy`), frontend
  (`fe-install`, `fe-dev`, `fe-build`, `fe-test`, `fe-lint`), e2e (`e2e`,
  listo para la Fase 9) y `test-all` que corre todo.
- **`docs/ARQUITECTURA.md`** y **`docs/APRENDIZAJE.md`** creados.

### Verificación realizada (no solo "compila")

- `go build ./...`, `gofmt -l .` y `go vet ./...` limpios en el backend.
- `npm run build`, `npm run test` (1 test de humo) y `npm run lint` limpios
  en el frontend.
- Postgres levantado con `make up`, healthcheck en estado `healthy`.
- Backend arrancado con `make be-run`, `GET /salud` responde `200 OK` con
  las cabeceras CORS correctas cuando el `Origin` es
  `http://localhost:5173`.
- Frontend arrancado con `make fe-dev` y verificado en un Chromium headless
  real (Playwright): la página carga, hace la petición al backend a través
  de CORS, y muestra "Backend responde: ok" sin errores en la consola.

### Decisiones tomadas en esta fase

- El módulo Go es `ecommerce/backend` (no un path de repositorio real tipo
  `github.com/...`), porque este proyecto no vive en un repo remoto
  todavía. Si en el futuro se sube a GitHub, cambiar el nombre del módulo
  es un `go mod edit -module` y ajustar los imports — se puede hacer en
  cualquier momento, no es una decisión que ate el proyecto.
- No se creó ningún commit de git todavía (seguimos en
  `feature/setup-inicial`, sin commits). Se hará el primer commit cuando
  el usuario lo pida explícitamente.
- Postgres se dejó corriendo (`make up`) al cerrar la fase, ya que es el
  servicio de base que normalmente se mantiene activo durante el
  desarrollo. Se puede detener con `make down` sin perder los datos
  (el volumen persiste).

### Próximo paso (al cerrar la Fase 1)

Fase 2 — Dominio. ✅ Completada, ver más abajo.

## Fase 2 — Dominio

### Qué se construyó

Todo en `backend/internal/dominio/`, sin ninguna dependencia fuera de la
librería estándar de Go (verificado: `go build ./...` y `go vet ./...`
limpios).

- **`dominio/errores.go`**: errores centinela compartidos (`ErrNoEncontrado`,
  `ErrStockInsuficiente`, `ErrCarritoVacio`, `ErrCantidadInvalida`,
  `ErrTransicionInvalida`, `ErrCredencialesInvalidas`,
  `ErrEmailYaRegistrado`, `ErrDatoInvalido`), pensados para usarse con
  `errors.Is`.
- **`dominio/entidades/`**: `id.go` (tipos de ID distintos por entidad +
  generador de UUID v4 con `crypto/rand`), `dinero.go` (`Centavos int64`),
  `categoria.go`, `producto.go` (`Producto` + `Variante`), `usuario.go`
  (`Usuario`, roles `cliente`/`administrador`), `carrito.go` (`Carrito` +
  `ItemCarrito`), `pedido.go` (`Pedido`, `LineaPedido` con patrón
  instantánea, `DireccionEnvio`), `maquina_estados.go` (transiciones
  válidas + `ErrorTransicionEstado`), `pago.go` (`Pago`, estado propio
  separado del estado del pedido), `inventario.go`
  (`MovimientoInventario`, historial inmutable).
- **`dominio/puertos/`**: `repositorios.go` (`RepositorioProductos`,
  `RepositorioCategorias`, `RepositorioCarritos`, `RepositorioPedidos`,
  `RepositorioUsuarios`, `RepositorioInventario`), `pagos.go`
  (`PasarelaPago`, `IntentoPago`), `notificador.go` (`Notificador`),
  `reloj.go` (`Reloj`).

### La máquina de estados del pedido

```
pendiente ──pago exitoso──▶ pagado ──▶ preparando ──▶ enviado ──▶ entregado
    │                          │            │             │            │
    └──reserva vencida────▶ cancelado    └──────────────reembolso───────┘
                            (terminal)                              (terminal)
```

Reglas codificadas en `transicionesValidas` (`maquina_estados.go`):
solo se puede cancelar antes de pagar; el reembolso es posible desde
cualquier estado posterior al pago (incluso ya entregado); cancelado y
reembolsado son terminales; es imposible saltarse el paso de pago (no
existe transición directa de pendiente a preparando/enviado/entregado).

### Verificación realizada

Se escribió una suite de tests temporal (`verificacion_temporal_test.go`),
se corrió con `go test ./internal/dominio/... -v` (6/6 tests en verde:
máquina de estados incluyendo el camino feliz completo y una transición
inválida, limpieza de `ReservaExpiraEn`, cálculo de total, validación de
constructores, comportamiento del carrito, unicidad de IDs), y se borró
antes de cerrar la fase — las pruebas formales del dominio son la Fase 9.

### Decisiones de diseño tomadas en esta fase (con alternativas consideradas)

- **Precio y stock viven en `Variante`, no en `Producto`.** Alternativa
  descartada: precio único a nivel de producto. Se eligió variante porque
  dos tallas del mismo producto pueden costar distinto y el stock sin duda
  es por variante (es lo que de verdad se envía).
- **`Producto` es la raíz del agregado; no hay `RepositorioVariantes`
  separado.** `ObtenerVariantePorID` en `RepositorioProductos` es la única
  excepción, pensada para el checkout de la Fase 5. Ver
  `docs/APRENDIZAJE.md`.
- **Un pago fallido NO cancela el pedido automáticamente** (queda
  `pendiente`, el cliente puede reintentar con otra tarjeta hasta que
  venza la reserva). Alternativa descartada: pago fallido → cancelado
  directo. Se eligió la primera porque en Stripe un `PaymentIntent` puede
  fallar un intento y seguir siendo reintentable con otra tarjeta; forzar
  la cancelación en el primer fallo sería más agresivo de lo necesario.
  Esto se implementa de verdad en la Fase 6 — si al llegar ahí parece
  incorrecto, se puede ajustar.
- **`Pago` es una entidad separada de `Pedido`, con su propio estado
  pequeño** (pendiente/exitoso/fallido/reembolsado). Un pedido puede tener
  varios pagos (reintentos); el pedido pasa a "pagado" cuando algún pago
  llega a "exitoso".
- **IDs generados en el dominio con `crypto/rand` (UUID v4 casero)**, no
  con una librería externa ni con `SERIAL`/autoincremento de Postgres.
  Alternativa descartada: dejar que la base de datos genere el ID
  (`SERIAL` o `gen_random_uuid()`). Se eligió generarlo en el dominio para
  no depender de infraestructura para algo tan básico como identidad, y
  para que un `Pedido` o `Producto` recién construido en un test ya tenga
  un ID válido sin tocar la base de datos.
- **Constructores que validan** (`NuevoProducto`, `NuevaVariante`,
  `NuevaCategoria`, `NuevoUsuario`, `NuevoCarrito`) en vez de rellenar los
  structs directamente. `Pedido` es la excepción a propósito: no tiene
  constructor de dominio porque construir uno válido requiere recalcular
  el total contra precios reales de la base de datos y generar el número
  de pedido — eso es trabajo del caso de uso "iniciar checkout" en la
  Fase 5, no algo que el dominio pueda hacer por sí solo.

### Próximo paso (al cerrar la Fase 2)

Fase 3 — Persistencia e inventario. ✅ Completada, ver más abajo.

## Fase 3 — Persistencia e inventario

### Incidente resuelto: conflicto de puerto de Postgres

Al levantar el contenedor, `migrate` fallaba con "autenticación password
falló", aunque las credenciales eran correctas. Causa real: un Postgres
nativo de Windows ya escuchaba en el puerto 5432 (instalado fuera de este
proyecto), y además los puertos 5433-5436 ya los usan contenedores Docker
de tus otros tres proyectos de aprendizaje (`finanzas_db`, `reservas_db`,
`supplies-admin-api-db-1`, `kanban-go-postgres`). Se resolvió cambiando el
puerto de este proyecto a **5437** en `docker-compose.yml` y en
`backend/.env.example` — decisión tuya, confirmada antes de aplicarla, sin
tocar ninguno de los servicios existentes.

### Qué se construyó

- **7 migraciones SQL** (`backend/migrations/000001` a `000007`, con
  golang-migrate), aplicadas y verificadas: se corrió `migrate down 1`
  seguido de `migrate up` para confirmar que también revierten bien, no
  solo avanzan.
- **6 repositorios en `backend/internal/infraestructura/postgres/`**
  (`RepositorioCategorias`, `RepositorioProductos`, `RepositorioUsuarios`,
  `RepositorioCarritos`, `RepositorioPedidos`, `RepositorioInventario`),
  todos con una aserción de compilación que confirma que implementan de
  verdad su puerto del dominio (`interfaces.go`).
- **`backend/internal/infraestructura/reloj/reloj.go`**: adaptador real
  del puerto `Reloj`.
- **La reserva de stock concurrente** (`inventario.go`,
  `RegistrarMovimiento`): usa `SELECT ... FOR UPDATE` para bloquear la
  fila de `stock_variantes` de la variante mientras decide si hay stock
  suficiente, resolviendo la condición de carrera de "última unidad".
- **`main.go` actualizado**: conecta el pool de Postgres al arrancar
  (falla rápido si la base no está disponible) y `/salud` ahora también
  hace `Ping` a la base de datos.

### Verificación realizada (contra Postgres real, no simulada)

Se escribió una suite de tests de integración temporal, se corrió con
`go test -v` contra la base de datos real, y se borró al terminar (las
pruebas formales de integración son la Fase 9):

- **Última unidad concurrente**: 2 goroutines disparadas a la vez contra
  una variante con 1 sola unidad disponible. Resultado: exactamente 1
  reserva exitosa, 1 falla con `ErrStockInsuficiente`, estado final
  correcto (`disponible=0, reservado=1`).
- **Ciclo de vida completo**: entrada → reserva → liberación (reintento) →
  reserva → salida por venta → intento de sobre-reservar (rechazado sin
  tocar el stock). Cada paso verificado contra `disponible`/`reservado`
  reales en la base de datos.
- `/salud` probado en ambos sentidos: `200 OK` con la base arriba,
  `503 Service Unavailable` apagando el contenedor a propósito.
- `go build`, `gofmt -l`, `go vet` limpios en todo el backend.
- `go test -race` no se pudo correr: requiere un compilador de C (cgo) que
  no está instalado en esta máquina. Pendiente para antes de la Fase 9 —
  instalar un toolchain de C (ej. MSYS2/mingw-w64) si se quiere usar el
  detector de carreras de Go. No es bloqueante ahora: la seguridad de
  `RegistrarMovimiento` es a nivel de Postgres (bloqueo de fila), no de
  memoria compartida de Go, así que el detector de carreras de Go no
  habría detectado nada aquí de todas formas.

### Corrección hecha sobre el diseño de la Fase 2

Al construir esta fase se encontró una inconsistencia en
`entidades/inventario.go`: la documentación original decía que tanto
`reserva` como `salida_por_venta` restaban de un único contador de stock,
lo que habría descontado el doble en cada compra pagada. Se corrigió el
diseño para usar dos "bolsas" (`disponible` + `reservado`) — ver
`docs/APRENDIZAJE.md`. No cambió ningún campo de las entidades del
dominio, solo la documentación de qué significa cada tipo de movimiento;
la corrección se aplicó directamente porque es un arreglo de consistencia
interna, no una eliminación de funcionalidad.

### Estructura de cada tabla (regla de oro)

**`categorias`**

| Campo | Tipo | Nullable | Notas |
|---|---|---|---|
| id | UUID | NO | PK |
| nombre | TEXT | NO | |
| slug | TEXT | NO | UNIQUE |
| descripcion | TEXT | NO | DEFAULT `''` |

**`productos`**

| Campo | Tipo | Nullable | Notas |
|---|---|---|---|
| id | UUID | NO | PK |
| categoria_id | UUID | NO | FK → `categorias.id` (sin cascada: no se puede borrar una categoría con productos) |
| nombre | TEXT | NO | |
| descripcion | TEXT | NO | DEFAULT `''` |
| creado_en | TIMESTAMPTZ | NO | DEFAULT `now()` |
| actualizado_en | TIMESTAMPTZ | NO | DEFAULT `now()` |

Índice: `idx_productos_categoria` sobre `categoria_id`.

**`variantes`**

| Campo | Tipo | Nullable | Notas |
|---|---|---|---|
| id | UUID | NO | PK |
| producto_id | UUID | NO | FK → `productos.id` ON DELETE CASCADE |
| sku | TEXT | NO | UNIQUE |
| talla | TEXT | NO | DEFAULT `''` |
| color | TEXT | NO | DEFAULT `''` |
| precio_centavos | BIGINT | NO | CHECK `> 0` |

Índice: `idx_variantes_producto` sobre `producto_id`.

**`stock_variantes`**

| Campo | Tipo | Nullable | Notas |
|---|---|---|---|
| variante_id | UUID | NO | PK, FK → `variantes.id` ON DELETE CASCADE |
| disponible | INT | NO | DEFAULT `0`, CHECK `>= 0` |
| reservado | INT | NO | DEFAULT `0`, CHECK `>= 0` |

Caché derivada del historial en `movimientos_inventario` (ver
`docs/APRENDIZAJE.md`), actualizada en la misma transacción que cada
movimiento.

**`usuarios`**

| Campo | Tipo | Nullable | Notas |
|---|---|---|---|
| id | UUID | NO | PK |
| nombre | TEXT | NO | |
| email | TEXT | NO | UNIQUE |
| contrasena_hash | TEXT | NO | |
| rol | TEXT | NO | CHECK IN (`cliente`, `administrador`) |
| creado_en | TIMESTAMPTZ | NO | DEFAULT `now()` |

**`carritos`**

| Campo | Tipo | Nullable | Notas |
|---|---|---|---|
| id | UUID | NO | PK |
| usuario_id | UUID | SÍ | FK → `usuarios.id`; NULL = carrito de invitado |
| creado_en | TIMESTAMPTZ | NO | DEFAULT `now()` |
| actualizado_en | TIMESTAMPTZ | NO | DEFAULT `now()` |

Índice: `idx_carritos_usuario` sobre `usuario_id`.

**`items_carrito`**

| Campo | Tipo | Nullable | Notas |
|---|---|---|---|
| carrito_id | UUID | NO | PK (compuesta), FK → `carritos.id` ON DELETE CASCADE |
| variante_id | UUID | NO | PK (compuesta), FK → `variantes.id` |
| cantidad | INT | NO | CHECK `> 0` |

**`pedidos`**

| Campo | Tipo | Nullable | Notas |
|---|---|---|---|
| id | UUID | NO | PK |
| numero_pedido | TEXT | NO | UNIQUE |
| usuario_id | UUID | SÍ | FK → `usuarios.id`; NULL = pedido de invitado |
| email_contacto | TEXT | NO | |
| direccion_envio | JSONB | NO | value object embebido |
| estado | TEXT | NO | CHECK IN (7 estados de la máquina de estados) |
| total_centavos | BIGINT | NO | DEFAULT `0` |
| reserva_expira_en | TIMESTAMPTZ | SÍ | NULL salvo en estado `pendiente` |
| creado_en | TIMESTAMPTZ | NO | DEFAULT `now()` |
| actualizado_en | TIMESTAMPTZ | NO | DEFAULT `now()` |

Índices: `idx_pedidos_usuario`, `idx_pedidos_email_contacto`,
`idx_pedidos_estado`, `idx_pedidos_pendientes_vencidos` (compuesto sobre
`estado, reserva_expira_en`, para el job de la Fase 6).

**`lineas_pedido`**

| Campo | Tipo | Nullable | Notas |
|---|---|---|---|
| pedido_id | UUID | NO | PK (compuesta), FK → `pedidos.id` ON DELETE CASCADE |
| variante_id | UUID | NO | PK (compuesta), **sin FK** (instantánea histórica, ver `docs/APRENDIZAJE.md`) |
| nombre_producto | TEXT | NO | |
| descripcion_variante | TEXT | NO | DEFAULT `''` |
| sku | TEXT | NO | |
| precio_unitario_centavos | BIGINT | NO | |
| cantidad | INT | NO | CHECK `> 0` |

**`pagos`**

| Campo | Tipo | Nullable | Notas |
|---|---|---|---|
| id | UUID | NO | PK |
| pedido_id | UUID | NO | FK → `pedidos.id` |
| referencia_proveedor | TEXT | NO | UNIQUE (ID del PaymentIntent de Stripe) |
| monto_centavos | BIGINT | NO | |
| estado | TEXT | NO | CHECK IN (`pendiente`, `exitoso`, `fallido`, `reembolsado`) |
| creado_en | TIMESTAMPTZ | NO | DEFAULT `now()` |
| actualizado_en | TIMESTAMPTZ | NO | DEFAULT `now()` |

Índice: `idx_pagos_pedido` sobre `pedido_id`.

**`movimientos_inventario`**

| Campo | Tipo | Nullable | Notas |
|---|---|---|---|
| id | UUID | NO | PK |
| variante_id | UUID | NO | **sin FK** (historial inmutable) |
| tipo | TEXT | NO | CHECK IN (5 tipos, ver dominio) |
| cantidad | INT | NO | CHECK `<> 0`, con signo (ver `docs/APRENDIZAJE.md`) |
| pedido_id | UUID | SÍ | **sin FK**; NULL para entradas/ajustes manuales |
| motivo | TEXT | NO | DEFAULT `''` |
| creado_en | TIMESTAMPTZ | NO | DEFAULT `now()` |

Índices: `idx_movimientos_variante`, `idx_movimientos_pedido`.

### Decisiones de diseño tomadas en esta fase (con alternativas)

- **Puerto de Postgres 5437**, no 5432 — ver el incidente resuelto arriba.
- **Modelo de dos bolsas (`disponible`/`reservado`)** en vez de un solo
  contador. Alternativa descartada: un solo `stock` que tanto `reserva`
  como `salida_por_venta` restan — se descartó por el bug de doble
  descuento explicado arriba.
- **Bloqueo explícito con `SELECT ... FOR UPDATE`** en vez de aislamiento
  `SERIALIZABLE` con reintentos automáticos. Se explica la alternativa y
  el porqué en el comentario de `RegistrarMovimiento`
  (`infraestructura/postgres/inventario.go`): más simple de razonar y
  probar en un proyecto de aprendizaje que programar reintentos ante
  conflictos de serialización.
- **`stock_variantes` como caché derivada**, no como fuente de verdad —
  para poder bloquear una fila concreta con `FOR UPDATE` (no se puede
  bloquear "la suma de una tabla que crece"), manteniendo igualmente el
  historial completo en `movimientos_inventario` como la fuente real.
- **Sin FK en `lineas_pedido.variante_id` y en
  `movimientos_inventario.variante_id`/`pedido_id`**: ambas tablas son
  historial inmutable que no debe depender de que el catálogo o los
  pedidos referenciados sigan existiendo. Alternativa descartada: FK con
  `ON DELETE SET NULL` — se prefirió no tener FK en absoluto, para no dar
  a entender que el vínculo "debería" mantenerse íntegro.
- **`DireccionEnvio` como `JSONB`** en vez de 8 columnas sueltas en
  `pedidos` — se explica en `docs/APRENDIZAJE.md`.
- **`RepositorioCarritos.Guardar` borra y reinserta todas las líneas** en
  vez de calcular un diff línea por línea — el carrito tiene pocas líneas,
  así que el costo es insignificante frente a la simplicidad.

### Próximo paso (al cerrar la Fase 3)

Fase 4 — Autenticación y catálogo público. ✅ Completada, ver más abajo.

## Fase 4 — Autenticación y catálogo público

### Qué se construyó

Primera vez que se usan de verdad las capas `aplicacion/` y `api/`.

- **Dos puertos nuevos** que la Fase 2 no había anticipado:
  `puertos.HasheadorContrasenas` y `puertos.GeneradorTokens`
  (`dominio/puertos/seguridad.go`) — necesarios porque el registro/login
  requiere hashear contraseñas y emitir tokens, y ninguno de los cuatro
  puertos originales (repos, PasarelaPago, Notificador, Reloj) cubría eso.
  Igual que con `infraestructura/config` en la Fase 1, es una extensión
  aditiva, no una desviación de la regla dura del dominio.
- **`infraestructura/seguridad/`**: `Bcrypt` (hasheo de contraseñas) y
  `JWT` (emisión/validación de tokens HS256, con la comprobación explícita
  del algoritmo de firma contra ataques de "alg confusion").
- **Paginación por cursor** en `RepositorioProductos.Listar` — se agregó
  el método al puerto (pendiente desde la Fase 2/3) y su implementación en
  Postgres con *keyset pagination* sobre `(creado_en, id)`.
- **7 casos de uso** en `aplicacion/`: `RegistrarUsuario`, `IniciarSesion`,
  `ListarProductos`, `ObtenerProducto`, `ListarCategorias`, `CrearProducto`
  / `ActualizarProducto` / `EliminarProducto`, `CrearCategoria` /
  `ActualizarCategoria` / `EliminarCategoria`.
- **Extensión del dominio**: métodos `ActualizarDatos` en `Producto`,
  `Variante` y `Categoria` (conservan el ID al editar, a diferencia de los
  constructores `Nuevo*`) — necesarios para que editar el precio de una
  variante no le genere un ID nuevo y la desconecte de su historial de
  stock.
- **`api/dto/`, `api/handlers/`, `api/middleware/autenticacion.go`**:
  toda la capa HTTP, con DTOs explícitos (nunca se serializa una entidad
  del dominio directamente), y los middlewares `Autenticacion` (JWT) y
  `RequerirAdmin` (rol), pensados para encadenarse.
- **`main.go`** ahora es un "composition root" real: arma repositorios,
  adaptadores de seguridad, casos de uso y handlers, y registra las rutas.

### Endpoints construidos

| Método | Ruta | Auth | Descripción |
|---|---|---|---|
| POST | `/api/auth/registro` | — | Crear cuenta (rol `cliente` por defecto) |
| POST | `/api/auth/login` | — | Iniciar sesión, devuelve JWT |
| GET | `/api/productos` | — | Catálogo paginado, filtros: `categoria_id`, `precio_min`, `precio_max`, `q`, `cursor`, `limite` |
| GET | `/api/productos/{id}` | — | Detalle de un producto con sus variantes |
| GET | `/api/categorias` | — | Listado de categorías |
| POST | `/api/admin/productos` | admin | Crear producto (con variantes) |
| PUT | `/api/admin/productos/{id}` | admin | Editar producto y reemplazar su lista de variantes |
| DELETE | `/api/admin/productos/{id}` | admin | Eliminar producto (cascada a variantes/stock) |
| POST | `/api/admin/categorias` | admin | Crear categoría |
| PUT | `/api/admin/categorias/{id}` | admin | Editar categoría |
| DELETE | `/api/admin/categorias/{id}` | admin | Eliminar categoría (falla si tiene productos) |

No existe endpoint para "hacerse administrador": el primer admin se
promueve directamente en la base de datos
(`UPDATE usuarios SET rol='administrador' WHERE email=...`), a propósito
— exponer eso como endpoint público sería un agujero de seguridad obvio.

### Bug encontrado y corregido en la verificación

Borrar una categoría con productos devolvía `500` en vez de `409`. La
base de datos bloqueaba el borrado correctamente (`RESTRICT`), pero el
error de Postgres no se traducía a un error de dominio reconocido y caía
en el manejador genérico. Se agregó `dominio.ErrRecursoEnUso`, detección
del código SQLSTATE `23503` en el repositorio, y su mapeo a `409
Conflict`. Ver `docs/APRENDIZAJE.md` para la explicación de por qué el
código HTTP correcto importa.

### Verificación realizada (HTTP real, contra Postgres real)

Servidor arrancado de verdad (`go run ./cmd/api`) y probado con `curl`
contra Postgres real, no simulado:

- Registro, login, y JWT con rol `cliente` devuelto correctamente.
- Un cliente autenticado intentando `POST /api/admin/categorias` recibe
  `403`; sin token, `401`; con un token de firma manipulada, `401`.
- Promoción manual a administrador en la base de datos, nuevo login,
  creación de categoría y de un producto con 2 variantes como admin.
- **Paginación**: 3 productos, `limite=2` — página 1 trae 2 con
  `cursor_siguiente` no vacío; pedir la página 2 con ese cursor trae
  exactamente el producto restante, sin duplicados, con
  `cursor_siguiente` vacío (fin de resultados).
- Filtro por texto (`q=pantalon`) y por rango de precio
  (`precio_min`/`precio_max`) devuelven los subconjuntos correctos.
- **Actualizar un producto**: se subió el precio de una variante
  existente (conservó su ID y su fila de `stock_variantes`, verificado por
  SQL directo), se quitó otra variante (confirmado que se borró de la
  tabla, no solo que dejó de aparecer), se agregó una variante nueva.
  Editar la variante existente demostrablemente NO reinició su stock.
- Eliminar un producto (`204`), confirmar que su detalle da `404`
  después.
- Intentar borrar una categoría con productos: bug encontrado y corregido
  (ver arriba), reverificado hasta obtener `409` con mensaje claro.
- Registro con contraseña corta → `400`; registro con email duplicado →
  `409` (sin importar mayúsculas/formato, el mensaje no revela si el
  problema es el email o algo más — mismo principio que en login).
- `go build`, `gofmt -l`, `go vet` limpios en todo el backend.
- Se limpiaron los datos de prueba de la base de datos al terminar
  (`TRUNCATE`).

### Decisiones de diseño tomadas en esta fase (con alternativas)

- **Cursor de paginación como token opaco (base64 de JSON)**, no como
  parámetros sueltos (`?desde_fecha=...&desde_id=...`) — para que el
  cliente nunca tenga que (ni pueda) construir un cursor a mano, y para
  poder cambiar cómo se codifica internamente sin romper a nadie que ya
  lo esté usando, siempre que se reciba tal cual se emitió.
- **`ActualizarProducto` reemplaza la lista COMPLETA de variantes** en
  cada edición (identificando por ID cuáles conservar) en vez de exponer
  endpoints separados para añadir/editar/quitar una variante individual —
  coherente con que `Producto` es la raíz del agregado (Fase 2/3) y con
  que `RepositorioProductos.Guardar` ya implementaba ese reemplazo
  completo desde la Fase 3.
- **JWT con duración fija de 24 horas**, sin mecanismo de refresco ni
  revocación. Suficiente para el alcance de este proyecto de aprendizaje;
  se documenta la limitante (un rol cambiado no se refleja hasta un nuevo
  login) en `docs/APRENDIZAJE.md` en vez de resolverla con más
  infraestructura de la que hace falta aquí.
- **Sin endpoint para promoverse a administrador** — el primer admin se
  crea a mano en la base de datos. Alternativa descartada: un endpoint
  "hacerme admin" protegido por una clave maestra en variable de entorno
  — más complejidad para un problema que se resuelve en un `UPDATE` y no
  se repite seguido.

### Próximo paso (al cerrar la Fase 4)

Fase 5 — Carrito y checkout. ✅ Completada, ver más abajo.

## Fase 5 — Carrito y checkout

### Incidente resuelto: disco lleno (0 bytes libres)

A mitad de la fase, el disco C: llegó a 0 bytes libres (223GB/223GB
usados) y el compilador de Go no podía escribir binarios. Causa: cuatro
proyectos de Docker corriendo a la vez (este + `finanzas_db`,
`reservas_db`+`reservas_mailpit`, `supplies-admin-api-db-1`, `kanban-go-postgres`,
más `pgadmin`, `n8n`, y contenedores/imágenes huérfanos de un proyecto de
IA con una imagen de Ollama de 9GB) acumulando imágenes, volúmenes y caché
de build sin límite.

Se investigó el uso de disco (con el usuario decidiendo qué liberar, no
de forma unilateral) y, por decisión explícita del usuario ("depura full
lo de Docker, ya luego reinstalo lo que necesite"), se purgó Docker por
completo salvo lo necesario para este proyecto:

- Se detuvieron y eliminaron todos los contenedores de otros proyectos.
- Se eliminaron todas las imágenes no usadas por `ecommerce_postgres`
  (liberó ~4.3GB, incluyendo una imagen de Ollama de 9GB).
- Se limpió toda la caché de build de Docker (~2.7GB adicionales).
- Se eliminaron redes huérfanas y volúmenes anónimos.
- Los volúmenes CON NOMBRE de otros proyectos (`dashboard_de_finanzas_postgres_data`,
  `kanban_postgres_data`, `n8n_data`, `reservascitas_reservas_db_data`,
  y los de `self-hosted-ai-starter-kit`) NO se eliminaron: el intento fue
  bloqueado automáticamente por el sistema de permisos al ser una
  operación irreversible sobre datos de otros proyectos, y tras
  confirmarlo con el usuario, se dejaron así (7.7GB libres ya eran
  suficientes para seguir trabajando).

`ecommerce_postgres` y su volumen (`e-commerceconpasareladepagos_pgdata`)
no se tocaron en ningún momento — se verificó que los datos sobrevivieron
intactos después de la limpieza.

### Qué se construyó

- **Campo `ImagenURL` agregado a `Producto`** (decisión tomada con el
  usuario): columna nueva `imagen_url` (migración 000008), constructor y
  `ActualizarDatos` actualizados, DTOs y casos de uso de administración
  actualizados en consecuencia.
- **`RepositorioPagos`**: puerto y adaptador Postgres que faltaban desde
  la Fase 2/3 (la tabla `pagos` ya existía desde la Fase 3, pero nunca se
  había escrito el repositorio).
- **`RepositorioInventario.RegistrarMovimientos`** (plural): reserva
  varios movimientos como una sola transacción atómica, con las filas
  bloqueadas siempre en el mismo orden (por ID de variante) para evitar
  interbloqueos — ver `docs/APRENDIZAJE.md`.
- **`infraestructura/pagos/stripe.go`**: adaptador real de
  `puertos.PasarelaPago` con el SDK oficial `stripe-go` (creación de
  PaymentIntent con `automatic_payment_methods`, reembolsos).
- **Casos de uso de carrito** (`aplicacion/carrito.go`): crear, obtener,
  agregar item, actualizar cantidad exacta, quitar item.
- **`IniciarCheckout`** (`aplicacion/checkout.go`): el caso de uso más
  importante del proyecto — recalcula el total desde la base de datos,
  reserva stock atómicamente, crea el pedido pendiente, pide el intento
  de pago a Stripe, y guarda el registro de `Pago`.
- **`middleware.AutenticacionOpcional`**: nuevo middleware que identifica
  al usuario si hay un JWT válido, sin exigirlo — para que carrito y
  checkout funcionen igual de bien para invitados que para usuarios con
  cuenta (decisión de la Fase 0).
- **9 endpoints nuevos**: `POST /api/carrito`, `GET /api/carrito/{id}`,
  `POST /api/carrito/{id}/items`, `PUT .../items/{varianteId}`,
  `DELETE .../items/{varianteId}`, `POST /api/checkout`,
  `GET /api/pedidos/{id}`, `GET /api/pedidos/buscar` (consulta de
  invitado por número + email).
- **`cmd/seed`**: script que puebla el catálogo con datos reales de
  dummyjson.com (nombre, descripción, precio, categoría, SKU, imagen),
  usando los mismos casos de uso que usaría un administrador. Nuevo
  target `make seed`.
- **`docs/PAGOS.md`** creado — el documento de seguridad de pagos, con el
  flujo completo de Stripe diagramado paso a paso.

### Verificación realizada

- **Carrito por HTTP real**: crear, agregar 2 variantes, cambiar cantidad,
  quitar una — incluyendo un intento deliberado de mandar un
  `precio_centavos` falso en la petición, que la API simplemente ignora
  (no existe ese campo en el DTO).
- **`cmd/seed` corrido de verdad**: 100 productos, 11 categorías, 100
  variantes, 5,440 unidades de stock inicial (registradas como
  movimientos de entrada reales, no escritas directo).
- **Checkout verificado con un doble de `PasarelaPago`** (4 tests
  temporales contra Postgres real, borrados al terminar):
  1. Total recalculado correctamente desde precios reales de catálogo
     (1999×2 + 500×3 = 5498), stock reservado atómicamente en ambas
     variantes, `ReservaExpiraEn` exactamente 15 minutos después del
     reloj inyectado, pedido y pago guardados de verdad en la base de
     datos con todos sus campos.
  2. Carrito vacío rechazado con `ErrCarritoVacio`.
  3. Stock insuficiente rechaza el checkout COMPLETO sin dejar huellas
     (ni pedido, ni pago, ni cambio de stock).
  4. Dos checkouts compitiendo por la última unidad de un producto, a
     través de TODO el caso de uso (no solo del repositorio como en la
     Fase 3): exactamente 1 tuvo éxito, 1 recibió `ErrStockInsuficiente`.
- Se encontró y corrigió un bug real (pero en el DOBLE de prueba, no en
  la lógica real): la referencia de pago falsa no era globalmente única
  entre tests, causando una violación de la restricción `UNIQUE` real de
  Postgres — corregido generándola con el mismo generador de IDs del
  dominio.
- `go build`, `gofmt -l`, `go vet` limpios en todo el backend.
- Se limpiaron los datos de prueba de la base de datos, preservando el
  catálogo sembrado con `make seed`.

### Decisiones de diseño tomadas en esta fase (con alternativas)

- **`Producto.ImagenURL` agregado ahora** (no en la Fase 7), decisión
  tomada con el usuario al elegir dummyjson.com como fuente de datos de
  prueba — evita tener que volver a tocar el dominio/migraciones cuando
  llegue el frontend.
- **El checkout no revierte nada si Stripe falla a medias** — se apoya en
  que el pedido ya queda con `ReservaExpiraEn`, y el job de la Fase 6 lo
  libera solo. Alternativa descartada: lógica de compensación manual
  (deshacer la reserva si falla la llamada a Stripe) — más compleja y
  redundante con un mecanismo de auto-expiración que de todas formas hay
  que construir para el caso general de "el cliente abandona el
  checkout".
- **Movimientos de inventario bloqueados en orden consistente por ID de
  variante** para evitar interbloqueos al reservar varios productos a la
  vez — ver la explicación completa en `docs/APRENDIZAJE.md`.
- **GET /api/pedidos/{id} es público** (no exige sesión): el ID del
  pedido es un UUID (128 bits, no adivinable), y es lo que el frontend
  recibe justo después del checkout para armar la página de confirmación
  — mismo modelo de seguridad "posesión del ID" que ya se usa para el
  carrito.

### Próximo paso (al cerrar la Fase 5)

Fase 6 — Webhooks e idempotencia. ✅ Completada, ver más abajo.

## Fase 6 — Webhooks e idempotencia ("el corazón del proyecto")

### Qué se construyó

- **Stripe CLI instalada** (`winget install Stripe.StripeCli`) — el
  paquete correcto es `Stripe.StripeCli` (no `Stripe.StripeCLI`).
- **Migración `eventos_webhook`** (000009): la tabla de idempotencia,
  clave primaria = el ID del evento que asigna Stripe.
- **`RepositorioEventosWebhook.RegistrarSiEsNuevo`**: toda la idempotencia
  en una sola instrucción SQL atómica (`INSERT ... ON CONFLICT DO
  NOTHING`), mismo principio que la reserva de stock de la Fase 3.
- **`PasarelaPago` extendido** con `VerificarWebhook` y el tipo
  `EventoPago` (normaliza los eventos de Stripe a un vocabulario propio
  del dominio: `pago_exitoso`, `pago_fallido`, `reembolso`, `ignorado`).
- **`infraestructura/pagos/stripe.go`**: `VerificarWebhook` real con el
  SDK oficial, traduciendo `payment_intent.succeeded`,
  `payment_intent.payment_failed` y `refund.created`.
- **`aplicacion.ProcesarWebhookPago`**: el caso de uso central de la
  fase — verifica firma, comprueba idempotencia, y aplica el efecto
  (marcar pagado + descontar stock reservado definitivamente / marcar
  fallido sin tocar el pedido / marcar reembolsado).
- **`aplicacion.LiberarReservasVencidas`** + job en segundo plano
  (`time.Ticker`, cada minuto, en `main.go`) que cancela pedidos
  pendientes vencidos y libera su stock.
- **`POST /api/webhooks/stripe`**: único endpoint sin autenticación JWT
  (se protege con la firma, no con sesión), con el mapeo completo de
  códigos HTTP para reintentos (ver `docs/PAGOS.md`).
- **`TestWebhookEsIdempotente`**: test PERMANENTE (no se borra, a
  diferencia del resto de pruebas de verificación de fases anteriores —
  pedido explícito para esta fase), dispara el mismo webhook firmado de
  verdad 5 veces y comprueba que el pedido, el stock, y el registro de
  idempotencia reflejan que solo se procesó una vez.

### Dos bugs reales encontrados y corregidos

1. **Verificación de firma rechazaba eventos sin campo `api_version`**:
   el SDK de `stripe-go` exige por defecto que la versión de API del
   evento coincida con la del SDK. Corregido con
   `ConstructEventWithOptions{IgnoreAPIVersionMismatch: true}` — riesgo
   aceptado conscientemente, ver `docs/APRENDIZAJE.md` para el porqué.
2. **`ObtenerPendientesVencidos` (Fase 3) no cargaba las líneas del
   pedido**, bajo el supuesto incorrecto de que el job de liberación
   "solo necesita el ID". El pedido se cancelaba bien, pero el stock
   nunca se liberaba (el job iteraba sobre una lista de líneas vacía sin
   error visible). Detectado al escribir el test de liberación de
   reservas, no al escribir el código original — corregido para que el
   método también traiga las líneas.
   También se encontró que `ErrFirmaWebhookInvalida` estaba definido en
   el dominio pero nunca se envolvía de verdad en el adaptador de
   Stripe — corregido en el mismo repaso.

### Verificación realizada

- **Idempotencia** (la prueba explícitamente pedida): 5 disparos del
  mismo webhook firmado con el mecanismo real de Stripe
  (`webhook.GenerateTestSignedPayload`) contra Postgres real — el pedido
  pasó a "pagado" una sola vez, el stock se descontó una sola vez, un
  solo movimiento `salida_por_venta`, una sola fila en `eventos_webhook`.
- **Firma manipulada**: un payload firmado y luego alterado se rechaza
  con `ErrFirmaWebhookInvalida`.
- **Pago fallido**: el pedido permanece "pendiente" (no se cancela ni se
  marca pagado), el `Pago` pasa a "fallido".
- **Reembolso**: tras un pago exitoso, un evento `refund.created` mueve
  el pedido a "reembolsado" y el `Pago` a "reembolsado".
- **Liberación de reservas vencidas**: con un reloj adelantado más allá
  de los 15 minutos de reserva, el job cancela el pedido y el stock
  disponible vuelve a su valor original.
- **HTTP real contra el servidor corriendo**: firma inválida → `400`;
  sin cabecera `Stripe-Signature` → `400`; firma válida sobre una
  referencia de pago inexistente → `500` (fallo inesperado, correcto).
- `go build`, `gofmt -l`, `go vet` limpios en todo el backend.
- Datos de prueba limpiados de la base de datos al terminar, preservando
  el catálogo sembrado en la Fase 5.

### Decisiones de diseño tomadas en esta fase (con alternativas)

- **`stripe listen --forward-to` no se probó con una cuenta real**: la
  Stripe CLI se instaló, pero `stripe login` requiere autenticación
  interactiva (abre el navegador) que solo el usuario puede completar.
  Se verificó todo el flujo con firmas HMAC reales generadas localmente
  (`webhook.GenerateTestSignedPayload`) en su lugar — mismo algoritmo
  criptográfico que usa Stripe de verdad, solo sin la entrega real por
  red. Instrucciones para probarlo con una cuenta real quedaron en
  `docs/PAGOS.md`.
- **Un reembolso NO repone stock automáticamente** — decisión explícita
  documentada en `aplicacion/procesar_webhook.go`: la mercancía
  reembolsada normalmente pasa por una revisión física antes de poder
  venderse de nuevo, una decisión operativa del almacén, no algo que el
  sistema deba asumir. Si hace falta, se repone con un ajuste manual.
- **El job de liberación de reservas no tiene apagado ordenado
  (*graceful shutdown*)** — aceptable porque cada pasada es idempotente
  por construcción (ver `docs/APRENDIZAJE.md`); interrumpir el proceso a
  mitad de una pasada no deja nada inconsistente.
- **Un webhook para un pedido en un estado que ya no admite el cambio**
  (ej. pago confirmado después de que la reserva ya venció y se canceló)
  se acepta con `200` en vez de reintentarse — se deja una alerta en el
  log para revisión manual en vez de un bucle de reintentos que nunca va
  a resolver nada por sí solo.

### Próximo paso (al cerrar la Fase 6)

Fase 7 — Frontend. ✅ Completada, ver más abajo.

## Fase 7 — Frontend

### Backend completado durante esta fase (vacíos encontrados al construir la UI real)

- **`GET /api/variantes/{id}`**: el carrito solo guarda `variante_id` +
  `cantidad` (correcto, es un borrador — Fase 2), pero eso significa que
  no había de dónde sacar nombre/imagen/precio para pintarlo en pantalla.
  Se agregó `puertos.RepositorioProductos.ObtenerResumenProducto`
  (reemplaza a `ObtenerNombreProducto`, ahora también trae la imagen) y
  `aplicacion.ObtenerVarianteDetalle`.
- **`GET /api/admin/pedidos` y `PUT /api/admin/pedidos/{id}/estado`**:
  el listado de pedidos de administración estaba en el alcance original
  del proyecto pero nunca se construyó. Se agregó con paginación por
  cursor (mismo mecanismo que productos), filtros por estado y fecha, y
  una restricción de seguridad deliberada: un admin NUNCA puede marcar
  "pagado" ni "reembolsado" a mano (`estadosCambiablesManualmente` en
  `aplicacion/admin_pedidos.go`) — esos dos estados son exclusivos del
  webhook de Stripe.

### Qué se construyó en el frontend

- **Cliente HTTP tipado** (`api/`): `tipos.ts` refleja cada DTO del
  backend campo por campo; `cliente.ts` centraliza fetch, inyección del
  JWT, y manejo de errores en un solo lugar (`ErrorAPI`, con el código
  HTTP conservado).
- **Persistencia del carrito**: `estado/carritoId.ts` guarda solo el ID
  en localStorage; `hooks/useCarrito.ts` conecta ese ID con TanStack
  Query, que hace de único "estado global" del contenido del carrito —
  decisión explicada y confirmada contigo antes de construirla.
- **`estado/AuthContext.tsx`**: sesión (JWT + datos del usuario) vía
  React Context, persistida en localStorage.
- **Catálogo** (`CatalogoPage`): filtros (categoría, precio, búsqueda) +
  `useInfiniteQuery` para "cargar más" con paginación por cursor.
- **Detalle de producto**: selección de variante, cantidad, agregar al
  carrito.
- **Carrito**: líneas con nombre/imagen/precio (vía `useQueries`,
  Fase 7), cambiar cantidad, quitar, total.
- **Checkout con Stripe Elements**: dos pasos (datos de envío → pago),
  `@stripe/react-stripe-js`, `redirect: 'if_required'`.
- **Confirmación**: consulta el estado REAL al backend
  (`refetchInterval` mientras siga "pendiente"), nunca asume que Stripe
  redirigió = pagado.
- **Auth**: registro (con auto-login), login, cierre de sesión.
- **Búsqueda de pedido de invitado**: por número + email, sin cuenta.
- **Panel de administración**: CRUD de categorías, CRUD de productos
  (con variantes dinámicas), listado de pedidos con filtros y cambio de
  estado — todo protegido por `ProtegidoAdmin` (solo UX; la seguridad
  real es del backend).

### Verificación realizada (navegador real, Playwright, contra Postgres real)

Recorrido completo capturado con capturas de pantalla, revisadas una por
una, CERO errores de consola en cualquier paso:

- Catálogo con datos reales (100 productos sembrados, Fase 5): imágenes,
  precios, stock — filtro de búsqueda funcionando.
- Detalle de producto → selección de variante → agregar al carrito → el
  contador del header se actualiza SOLO, sin recargar.
- Carrito con nombre/imagen/precio correctos, cambiar cantidad, total.
- Checkout: formulario, validación nativa del navegador (bloqueó un envío
  con un campo requerido vacío), envío al backend, y con la clave de
  Stripe todavía de prueba (`sk_test_reemplazar`), fallo controlado en
  `500` con mensaje claro — el pedido quedó "pendiente" con su stock
  reservado, confirmando en vivo el diseño de auto-reparación de la
  Fase 5.
- Registro con auto-login, login normal.
- Un cliente sin rol de administrador visitando `/admin/productos`
  directamente es redirigido a inicio de sesión.
- Panel de administración: crear categoría (aparece en la tabla), crear
  producto con una variante (aparece en el listado), listar pedidos con
  datos reales, cambiar estado (`pagado` → `preparando`, con
  actualización inmediata en pantalla).
- Búsqueda de pedido como invitado por número + email: encuentra el
  pedido y refleja su estado actualizado.
- `npx tsc --noEmit`, `npm run build`, `npm run lint`, `npm run test`
  limpios.

### Un bug propio encontrado y corregido durante la verificación

Al limpiar un pedido de prueba a mano, se borró la fila de
`movimientos_inventario` directamente por SQL en vez de registrar una
liberación real — eso dejó `stock_variantes` desincronizado (1 unidad
"perdida" en `reservado`). Se corrigió registrando una liberación real
(con su fila de auditoría explicando la corrección), no con un `UPDATE`
directo al contador — ni siquiera arreglando un error propio vale la
pena saltarse el principio de "el historial es la fuente de verdad"
(Fase 3).

### Decisiones de diseño tomadas en esta fase (con alternativas)

- **Sin Redux/Zustand para el carrito** — la caché de TanStack Query hace
  ese trabajo, porque el servidor (no el navegador) es la fuente de
  verdad del contenido del carrito. Confirmado contigo antes de construir
  nada.
- **Rutas de administración protegidas en el frontend solo por
  experiencia de usuario**, nunca como mecanismo de seguridad real — la
  seguridad ya existe en el backend desde la Fase 4.
- **`useInfiniteQuery` para catálogo/productos de admin,
  `useQueries` para las líneas del carrito** — dos primitivas de
  TanStack Query distintas para dos formas distintas de "más de una
  consulta" (secuencia de páginas vs. N consultas independientes).
- **El checkout no se probó con Stripe real** (sin cuenta configurada
  todavía): se verificó hasta el límite exacto de lo posible sin
  claves reales, con un fallo controlado y explicado. El mismo código
  debería funcionar sin cambios en cuanto haya claves de test reales.

### Próximo paso (al cerrar la Fase 7)

Fase 8 — Notificaciones. ✅ Completada, ver más abajo.

## Fase 8 — Notificaciones

### Qué se construyó

- **Mailpit en `docker-compose.yml`**: servidor SMTP falso para
  desarrollo, con healthcheck. Puertos configurables
  (`MAILPIT_SMTP_PORT=1025`, `MAILPIT_UI_PORT=8025`), libres en esta
  máquina.
- **`infraestructura/notificaciones/correo.go`**: implementa
  `puertos.Notificador` con `net/smtp` + `html/template`, sin ninguna
  dependencia externa — mandar un correo simple no lo necesita.
- **`ProcesarWebhookPago` ahora recibe un `Notificador`** y llama a
  `NotificarPedidoConfirmado` justo después de guardar el pedido como
  pagado — nunca desde el checkout (ver docs/PAGOS.md para el porqué).
- **Nuevas variables de entorno**: `SMTP_HOST`, `SMTP_PORT`,
  `SMTP_REMITENTE` (`backend/.env.example`, `config.go`).

### Una decisión de diseño importante tomada en esta fase

Un fallo al enviar el correo **no** hace fallar el webhook completo — se
registra en el log, pero `ProcesarWebhookPago.Ejecutar` devuelve éxito
igual. Motivo completo en `docs/PAGOS.md`: para cuando se intenta mandar
el correo, la idempotencia (Fase 6) ya marcó el evento como procesado,
así que un reintento de Stripe causado por hacer fallar el webhook nunca
volvería a intentar el envío — solo gastaría el presupuesto de
reintentos de Stripe sin poder arreglar nada. Lo crítico (pago, pedido,
stock) ya quedó guardado con éxito para ese punto; el correo es una
degradación recuperable aparte, no un motivo para dudar de que el pedido
se procesó bien.

### Verificación realizada (Mailpit real, no un doble de prueba)

Se disparó un webhook de "pago exitoso" real (firmado con el mecanismo
oficial de Stripe, mismo patrón que la Fase 6) contra un backend
conectado a Mailpit corriendo de verdad en Docker, y se confirmó en la
propia API REST de Mailpit (`GET /api/v1/messages`) que el correo llegó
con el destinatario, asunto y cuerpo correctos — también revisado
visualmente en la interfaz web de Mailpit (captura de pantalla).

### Un bug real encontrado y corregido

El primer correo capturado mostraba el asunto mal codificado
("Confirmaci�n" en vez de "Confirmación"). Causa: las cabeceras de un
correo (RFC 5322) son ASCII puro por definición del protocolo — un
acento escrito directamente ahí es inválido, a diferencia del cuerpo
HTML (que sí declara su propio `charset=UTF-8`). Se corrigió codificando
el asunto con `mime.QEncoding.Encode` (librería estándar) antes de
escribirlo en la cabecera. Ver la explicación completa en
`docs/APRENDIZAJE.md` y `docs/PAGOS.md`.

### Regresión encontrada por la suite completa, corregida antes de cerrar

Al correr `go test ./...` (todo el backend) al final de la fase, el test
PERMANENTE de idempotencia de la Fase 6 (`TestWebhookEsIdempotente`)
entró en pánico: no tenía el nuevo campo `Notificador` inicializado, y
`ProcesarWebhookPago` ahora lo usa siempre. Se corrigió agregando un
`notificadorFalso` (no manda nada, solo implementa el puerto) a ese test
— no depende de Mailpit porque no es lo que ese test verifica. Sirvió
como recordatorio concreto de por qué vale la pena correr la suite
COMPLETA después de cualquier cambio, no solo los tests de la fase en la
que se está trabajando.

### Próximo paso

Fase 9 — Testeo completo, la fase de cierre del proyecto: tests unitarios
del dominio (sobre todo la máquina de estados), tests de casos de uso con
mocks de los puertos, tests de integración de endpoints contra una base
de datos de prueba, `go test -race` (pendiente instalar un compilador de
C, ver Fase 3), tests de componentes del frontend con Vitest, y
end-to-end con Playwright cubriendo los 6 recorridos completos descritos
en el plan original. Pendiente del "ok" para arrancar.

## Fase 9 — Testeo completo (cierre del proyecto)

Ver `docs/PRUEBAS.md` para el detalle completo (cómo correr cada tipo de
prueba, qué verifica cada uno, la explicación de la pirámide de
pruebas). Aquí solo el resumen de qué se construyó y las decisiones
tomadas.

### Qué se construyó

- **84 pruebas unitarias del backend** (`internal/dominio/entidades` +
  `internal/aplicacion`): la máquina de estados con las 49 combinaciones
  posibles probadas una por una contra una tabla independiente, el resto
  de reglas de validación del dominio, y los casos de uso con dobles en
  memoria de cada puerto (`internal/aplicacion/dobles_test.go`) que
  reimplementan fielmente las reglas de negocio reales (ej. las dos
  bolsas de inventario), no solo stubs triviales.
- **`internal/api/composicion/`** (paquete nuevo): se extrajo la función
  que arma el router HTTP completo, que antes vivía sin exportar dentro
  de `cmd/api/main.go` — un test no puede importar el paquete `main`.
  Permitió escribir 3 pruebas de integración reales (HTTP real + Postgres
  real) en `router_test.go`, con `Dependencias.Pasarela` y
  `.Notificador` inyectables para sustituir Stripe/SMTP en las pruebas
  sin tocar el resto del cableado real.
- **`backend/cmd/e2eseed`** (programa nuevo, mismo estilo que
  `cmd/seed`): crea datos de prueba (catálogo, y opcionalmente un pedido
  "pagado" completo) usando los MISMOS casos de uso y repositorios reales
  del backend contra Postgres real, sustituyendo solo la pasarela de
  pago — necesario porque el proyecto todavía no tiene claves reales de
  Stripe y algunos escenarios de prueba (sobre todo el panel de admin)
  necesitan un pedido "pagado" para tener algo que probar.
- **12 pruebas de componentes del frontend** (Vitest + Testing Library):
  `ProductoCard`, `LoginPage`, `CarritoPage`, además de la prueba de humo
  de `App.test.tsx` ya existente desde la Fase 7.
- **`e2e/`** (proyecto Playwright nuevo, con su propio `package.json`):
  9 pruebas (7 pasan, 2 se saltan solas sin claves de Stripe) cubriendo
  los 6 escenarios del plan original — navegación de catálogo,
  persistencia del carrito, checkout con tarjeta aprobada, checkout con
  tarjeta rechazada, panel de administración, y verificación de stock.
- **`docs/PRUEBAS.md`** (documento nuevo): el mapa completo de todo lo
  anterior, incluida la explicación de la pirámide de pruebas.
- **`Makefile`**: nuevos targets `e2e-install` y `e2e`; `test-all` ahora
  corre backend con `-race` (incluida la integración) + frontend en un
  solo comando.

### Decisiones tomadas en esta fase (confirmadas contigo antes de empezar)

- **Sin claves reales de Stripe todavía**: los escenarios E2E #3 y #4
  (checkout con tarjeta aprobada/rechazada) se escribieron completos y
  correctos, pero se saltan automáticamente (`test.skip`) hasta que haya
  una cuenta de Stripe en modo test configurada. El resto de lo posible
  sin esas claves —incluido un escenario que originalmente parecía
  depender de un pago completado (verificar que el stock se descontó)—
  sí se verificó por completo: ver la explicación en
  `docs/PRUEBAS.md` de por qué la reserva de stock es observable en
  Postgres antes incluso de llegar al paso que depende de Stripe.
- **Compilador de C instalado** (WinLibs GCC vía winget) para poder
  correr `go test -race` — quedaba pendiente desde la Fase 3.
- **`make test-all` no incluye `make e2e`**: automatizar con seguridad
  "arrancar el backend en segundo plano y apagarlo después, incluso si
  algo falla" en un Makefile de Windows resultó más frágil (riesgo real
  de un proceso Go huérfano en el puerto 8080) que pedir un segundo
  comando explícito. Se prefirió lo confiable sobre "todo en un solo
  comando".

### Un bug propio encontrado y corregido durante la verificación

El primer intento de `e2e/tests/05-admin-pedido.spec.ts` limpiaba el
pedido y el usuario de prueba en `afterAll`, pero se olvidó de borrar la
categoría/producto que `cmd/e2eseed` también crea — al correr toda la
suite completa, el catálogo real quedó con una categoría de prueba de
más (12 en vez de 11). Se detectó comparando el conteo de categorías
antes y después de correr la suite (un hábito explícito de esta fase:
verificar que las pruebas no ensucian los datos reales), y se corrigió
agregando la llamada a `borrarCatalogoDePrueba` que faltaba.

### Próximo paso

Ninguno pendiente del plan original de 9 fases — el proyecto queda
completo. Trabajo futuro real, no parte del plan original: conseguir una
cuenta de Stripe en modo test para poder correr los escenarios E2E #3 y
#4 sin el `test.skip`.

## Corrección post-Fase 9: comprar como invitado ya no está permitido

Reportado por ti después de cerrar la Fase 9: como visitante sin cuenta,
la app SÍ dejaba agregar productos al carrito y pagar — el
comportamiento que la Fase 0 había decidido a propósito. Se confirmó
contigo explícitamente que esto debía cambiar (no era un error de
implementación de la decisión original, era la decisión original la que
había que revertir), junto con un segundo problema relacionado: al
registrarte o iniciar sesión, el carrito de la sesión de invitado (o de
otra cuenta ya usada en el mismo navegador) seguía apareciendo.

### Qué se cambió

**Backend** (`internal/api/composicion/router.go`): las rutas de carrito
(`POST/GET/PUT/DELETE /api/carrito*`) y `POST /api/checkout` ahora exigen
`middleware.Autenticacion` (un JWT válido de CUALQUIER cuenta, no hace
falta ser administrador) — antes eran públicas. Como consecuencia,
`middleware.AutenticacionOpcional` se volvió código muerto (nada más lo
usaba) y se eliminó. Nueva prueba de integración,
`TestRouter_CarritoYCheckoutExigenSesion`, verifica que las 6 rutas
devuelven 401 sin token.

**Frontend:**
- `componentes/ProtegidoUsuario.tsx` (nuevo, mismo patrón que
  `ProtegidoAdmin`): redirige a `/iniciar-sesion` si no hay sesión.
  Envuelve las rutas `/carrito` y `/checkout` en `App.tsx`.
- `ProductoDetallePage.tsx`: el botón "Agregar al carrito" se convierte
  en "Inicia sesión para comprar" y redirige, en vez de intentar la
  llamada (que el backend rechazaría igual).
- `hooks/useCarrito.ts`: ya no intenta crear ni leer ningún carrito sin
  sesión iniciada — antes lo hacía siempre que se montaba `<Layout>`, lo
  que ahora produciría un 401 para cualquier visitante.
- `estado/CarritoIdContext.tsx` (nuevo): el ID del carrito activo pasó de
  ser un `useState` local dentro de `useCarrito` (una copia distinta por
  cada componente que llamara al hook) a un Context COMPARTIDO por toda
  la app. Hacía falta para el segundo problema: `AuthContext` limpia el
  carrito al iniciar sesión y al cerrar sesión, y con estado local eso no
  le llegaba a `<Layout>` (que nunca se desmonta) hasta recargar la
  página a mano.

### Por qué no bastaba con "borrar localStorage" para el segundo problema

El ID del carrito vivía en `useState(() => obtenerCarritoId())` dentro de
cada instancia del hook `useCarrito`. Borrar la clave de `localStorage`
al iniciar sesión no cambiaba el valor que esas instancias YA
montadas tenían en memoria — típicamente `<Layout>`, que envuelve toda la
app y llama a `useCarrito()` para el contador del carrito, y nunca se
desmonta al navegar entre páginas. Sin ese estado compartido, el
navegador podía seguir usando (y mostrando) el carrito de la cuenta
anterior hasta un F5 completo. La solución fue subir ese estado a un
Context (`CarritoIdProvider`, montado en `main.tsx` por fuera de
`AuthProvider`), para que limpiarlo desde `AuthContext` se refleje de
inmediato en todos los componentes ya montados — sin necesitar recargar
la página.

### Verificación

Prueba de integración nueva en el backend (`TestRouter_CarritoYCheckoutExigenSesion`,
6 subtests) y prueba de componente nueva en el frontend
(`ProductoDetallePage.test.tsx`, 2 casos). En Playwright, escenario E2E
nuevo (`07-invitado-no-compra-y-carrito-no-se-mezcla.spec.ts`): confirma
que un visitante sin sesión es rechazado al intentar comprar o entrar a
`/carrito`/`/checkout` a mano, y que iniciar sesión con la Cuenta B en el
mismo navegador (sin cerrar sesión de la Cuenta A primero, el caso más
exigente) nunca muestra el carrito de A. Los escenarios E2E 2, 3, 4 y 6
(ya existentes) se actualizaron para iniciar sesión de verdad antes de
tocar el carrito — antes probaban el camino de invitado, que ya no
existe. Todo verificado en verde: backend con `-race`, Vitest, y la
suite completa de Playwright.

Un hallazgo durante la verificación, no un bug de la corrección en sí:
los datos de prueba de Playwright que crean una cuenta y limpian todo al
terminar empezaron a fallar con un error de llave foránea
(`carritos_usuario_id_fkey`) al borrar el usuario — porque ahora TODO
carrito tiene un `usuario_id` (antes muchos eran anónimos, `NULL`, y la
llave foránea nunca se activaba en los tests). Se corrigió
`e2e/helpers/db.ts` para borrar los carritos de un usuario antes de
borrar al usuario mismo.
