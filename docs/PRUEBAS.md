# Pruebas — cómo se prueba este proyecto, y por qué así

Este documento es el mapa de la Fase 9 (la fase de cierre): qué tipos de
prueba tiene el proyecto, qué verifica cada uno, cómo correrlos, y qué
limitaciones conocidas tienen. Se escribió al mismo tiempo que se
construían las pruebas, no después — así que también sirve como
explicación de por qué se diseñaron así.

## La pirámide de pruebas: por qué hay muchas de un tipo y pocas de otro

Este proyecto tiene cuatro niveles de prueba, y deliberadamente NO tiene
el mismo número de cada uno:

```
                    ▲
                   ╱ ╲          9 pruebas (2 más, sin claves de Stripe)
                  ╱E2E╲         Playwright — navegador real, app real
                 ╱─────╲
                ╱  Fron- ╲      14 pruebas
               ╱  tend    ╲     Vitest + Testing Library
              ╱─────────────╲
             ╱  Integración   ╲  4 pruebas + 1 permanente
            ╱  (Go + Postgres) ╲ HTTP real, base de datos real
           ╱───────────────────╲
          ╱   Unitarias (Go)     ╲  84 pruebas
         ╱  dominio + casos de uso ╲ en memoria, sin nada externo
        ╱───────────────────────────╲
```

La razón no es "las de arriba son menos importantes" — es justo lo
contrario: las de arriba son las que MÁS se parecen a como un usuario de
verdad usa la tienda, pero también son las más caras de escribir, las más
lentas de correr, y las más frágiles (un cambio de texto en un botón
puede romper un test E2E sin que haya ningún bug real). Si el proyecto
tuviera 80 pruebas E2E en vez de 9, cada cambio pequeño en la interfaz
obligaría a tocar decenas de pruebas, y la suite completa tardaría
minutos en vez de segundos — un costo que no se paga por casualidad, se
paga porque hace que la gente deje de correr los tests seguido.

En cambio, una prueba unitaria de la máquina de estados del dominio
(`maquina_estados_test.go`) corre en milisegundos, no depende de que
Postgres esté levantado, y señala el problema exacto (qué transición
falló) en vez de "algo en el checkout no funcionó". Por eso el dominio y
los casos de uso —donde vive casi toda la lógica de negocio real de este
proyecto— tienen la base ancha de la pirámide: 84 pruebas que verifican
reglas concretas, una por una, sin nada de por medio.

Cada nivel prueba algo que el nivel de abajo NO puede probar:

| Nivel | Qué prueba | Qué NO puede probar |
|---|---|---|
| Unitarias (Go) | La lógica de negocio en sí: transiciones de estado válidas/inválidas, cálculo de totales, reglas de inventario | Si el SQL real funciona, si las rutas HTTP están bien conectadas |
| Integración (Go + Postgres) | Que el SQL real, las transacciones, las llaves foráneas y el router HTTP encajan con la lógica de negocio | Cómo se ve o se siente usar la app de verdad |
| Frontend (Vitest) | Que un componente de React reacciona bien a props/eventos, sin API de verdad | Que el backend real responde lo que el componente espera |
| E2E (Playwright) | El camino completo: navegador real → frontend real → backend real → Postgres real | — es el nivel más alto, no hay nada "por debajo" que se le escape |

## Backend: pruebas unitarias del dominio y los casos de uso

**Dónde:** `backend/internal/dominio/entidades/*_test.go` (42 funciones de
prueba) y `backend/internal/aplicacion/*_test.go` (39 funciones de
prueba, sin contar la de idempotencia que se explica más abajo).

**Cómo correrlas:**

```bash
make be-test
# o directamente:
cd backend && go test ./internal/dominio/... ./internal/aplicacion/... -v
```

No necesitan Postgres, ni Docker, ni red — corren en menos de 3 segundos
en total.

### El dominio: sobre todo, la máquina de estados

`maquina_estados_test.go` es la prueba más importante del proyecto por
pedido explícito: en vez de confiar en unos pocos casos "felices",
`TestMaquinaEstados_TodasLasCombinaciones` construye una tabla
INDEPENDIENTE de las 7 × 7 = 49 combinaciones posibles de "desde qué
estado, hacia qué estado", y comprueba, una por una, que
`PuedeCambiarA` y `CambiarEstado` coinciden con lo que esa tabla dice que
debería pasar — y que una transición inválida NUNCA modifica el pedido.

Es deliberado que esta tabla NO importe la tabla real de transiciones del
código de producción: si lo hiciera, el test solo confirmaría "el código
está de acuerdo consigo mismo", no "el código implementa la regla de
negocio correcta". Escribir la tabla dos veces, por separado, es lo que
hace que el test tenga valor real — si alguien cambia sin querer una
transición permitida en el dominio, este test lo detecta porque la
segunda tabla (la del test) no cambió con él.

El resto de `entidades/*_test.go` cubre las demás reglas de validación
del dominio: `producto_test.go`, `categoria_test.go`, `usuario_test.go`
(incluida la validación de formato de email), `carrito_test.go`,
`pedido_test.go` (sobre todo que `CalcularTotal` SIEMPRE recalcula desde
las líneas, nunca confía en un total previo — la regla de seguridad #1
de `docs/PAGOS.md`, probada aquí directamente) e `id_test.go` (que los
generadores de ID no producen duplicados).

### Los casos de uso: con dobles en memoria de cada puerto

`backend/internal/aplicacion/dobles_test.go` implementa, en memoria, una
versión de cada puerto del dominio (`RepositorioProductos`,
`RepositorioInventario`, `PasarelaPago`, etc.) — sin Postgres, sin
Stripe, sin SMTP. Es el beneficio de la arquitectura hexagonal (desde la
Fase 2) dando sus frutos: los casos de uso no saben, ni les importa, si
hablan con la infraestructura real o con uno de estos dobles.

Importante: estos dobles NO son atajos triviales. `repoInventarioFalso`,
por ejemplo, reimplementa la misma regla de "dos bolsas"
(disponible/reservado) y el mismo comportamiento "todo o nada" al
reservar varias variantes a la vez que tiene el adaptador real de
Postgres — porque un doble que se comporta distinto al real solo daría
una falsa sensación de seguridad.

Con estos dobles se prueban, entre otros: `checkout_test.go` (incluida
`TestIniciarCheckout_DosClientesCompitenPorLaUltimaUnidad`, que lanza dos
checkouts concurrentes de verdad con goroutines por la última unidad de
stock — el caso central de todo el proyecto), `procesar_webhook_mock_test.go`
(pago exitoso, pago fallido, reembolso, evento ignorado, y que un fallo
al mandar el correo de confirmación no rompe el webhook),
`admin_pedidos_test.go` (que un administrador NUNCA puede marcar un
pedido como "pagado" o "reembolsado" a mano — eso es exclusivo del
webhook), `admin_productos_test.go` (la lógica de "reemplazar el
agregado completo" al editar variantes: las que tienen ID se actualizan
conservando su historial, las nuevas se crean, las omitidas se borran),
`carrito_test.go`, `admin_categorias_test.go`, `liberar_reservas_test.go`
(el job de la Fase 6, verificando que libera SOLO los pedidos realmente
vencidos), `registrar_usuario_test.go` e `iniciar_sesion_test.go`
(incluida la prueba de que un email inexistente y una contraseña
incorrecta producen el mismo mensaje de error, para no ayudar a un
atacante a enumerar cuentas).

## Backend: pruebas de integración (Go + Postgres real)

**Dónde:** `backend/internal/api/composicion/router_test.go` (4 pruebas)
y `backend/internal/aplicacion/procesar_webhook_test.go` (1 prueba
permanente desde la Fase 6, la de idempotencia).

**Requieren Postgres real corriendo** (`make up`) — si no está
disponible, `router_test.go` se salta solo (`t.Skip`) en vez de fallar.

```bash
make up
cd backend && go test ./internal/api/composicion/... ./internal/aplicacion/... -run TestRouter -v
```

Esta es la única capa que llama a los endpoints HTTP reales (con un
`*http.ServeMux` completo, montado exactamente igual que en producción) y
a Postgres real al mismo tiempo — verifica que el router, los
middlewares (`Autenticacion`, `RequerirAdmin`, CORS), la serialización
JSON y el SQL real encajan entre sí, algo que ningún doble en memoria
puede confirmar.

`backend/internal/api/composicion/router.go` existe por esto: antes, el
router se armaba en una función no exportada dentro de `cmd/api/main.go`
— un test no puede importar el paquete `main`. Se extrajo a un paquete
`composicion` propio, con una struct `Dependencias` que permite inyectar
un doble de `PasarelaPago` y de `Notificador` (para no depender de
Stripe ni de SMTP reales) mientras se usa Postgres real para todo lo
demás — `cmd/api/main.go` deja esos dos campos en `nil` y
`ConstruirRouter` arma los adaptadores reales por defecto.

Las cuatro pruebas: `TestRouter_CatalogoCarritoYCheckout` (el camino feliz
completo por HTTP, con una cuenta autenticada: catálogo → carrito →
checkout, con el total recalculado desde el catálogo real),
`TestRouter_RutasAdminExigenAutenticacionYRolAdmin` (sin token → 401, con
token de cliente normal → 403, con token de administrador de verdad →
201 — las tres ramas de la cadena `Autenticacion` + `RequerirAdmin`),
`TestRouter_CarritoYCheckoutExigenSesion` (verifica, para las 6 rutas de
carrito y checkout, que ninguna acepta una petición sin token — comprar
como invitado ya no está permitido, ver la corrección post-Fase 9 en
`docs/CONTEXTO.md`) y `TestRouter_WebhookActualizaElPedidoAPagado` (un
webhook simulado hace que el pedido pase a "pagado" al consultarlo
después por HTTP).

`TestWebhookEsIdempotente` (Fase 6, permanente) dispara el MISMO webhook
de pago exitoso 5 veces seguidas y confirma que el pedido solo se procesa
una vez — con el adaptador REAL de Stripe para la verificación de firma
(criptografía local, sin red).

## `go test -race`: el detector de carreras

```bash
make be-test-race
```

Corre TODO el backend (unitarias + integración) con instrumentación que
detecta accesos concurrentes sin sincronizar a la misma memoria — muy
relevante en este proyecto porque el caso central (dos checkouts
compitiendo por la última unidad de stock) es, por definición,
concurrencia real.

**Requiere un compilador de C** (el detector de carreras de Go usa una
librería en C, así que necesita CGO). En Windows, sin uno instalado,
`go build`/`go test` con `-race` falla con un error de "cgo: C compiler
not found" — se resolvió en la Fase 9 instalando GCC (WinLibs, vía
`winget install BrechtSanders.WinLibs.POSIX.UCRT`). Con GCC instalado
pero fuera del PATH activo de una terminal ya abierta, hace falta
añadirlo manualmente a esa sesión antes de correr el comando (en
PowerShell: `$env:PATH += ";C:\ruta\a\mingw64\bin"`).

Con el compilador disponible: `go test -race ./...` corre limpio, sin
ninguna advertencia de carrera detectada, en todo el backend.

## Frontend: pruebas de componentes (Vitest + Testing Library)

**Dónde:** `frontend/src/**/*.test.tsx` (14 pruebas en 5 archivos:
`App.test.tsx` de la Fase 7, más `ProductoCard.test.tsx`,
`LoginPage.test.tsx`, `CarritoPage.test.tsx` y `ProductoDetallePage.test.tsx`
de la Fase 9 — este último añadido después, junto con la corrección que
exige sesión iniciada para comprar, ver `docs/CONTEXTO.md`).

```bash
make fe-test
# o: cd frontend && npm run test
```

Estas pruebas renderizan componentes de React de verdad (con
`@testing-library/react`) pero con `fetch` reemplazado por un doble
(`vi.stubGlobal('fetch', ...)`) — nunca llaman al backend real. Verifican
comportamiento de UI: `ProductoCard` calcula bien el precio "desde" y el
stock total y enlaza al producto correcto; `LoginPage` navega al inicio
tras un login exitoso y muestra el mensaje de error del backend tras uno
fallido; `CarritoPage` muestra el carrito vacío correctamente, calcula el
total, y llama a la API correcta (`PUT`/`DELETE`) al cambiar cantidad o
quitar un item; `ProductoDetallePage` manda a un visitante sin sesión a
`/iniciar-sesion` al intentar agregar al carrito (en vez de llamar a la
API), y sí llama a la API cuando hay sesión iniciada.

## End-to-end (Playwright)

**Dónde:** carpeta `e2e/` (proyecto Node separado, con su propio
`package.json`).

### Preparación (una sola vez)

```bash
make e2e-install
```

### Requisitos para correrlas

1. Postgres levantado y con el catálogo sembrado: `make up` (y, si es la
   primera vez, `make migrate-up && make seed`).
2. El backend corriendo de verdad, en otra terminal: `make be-run`
   (escuchando en `:8080`).
3. El frontend NO hace falta arrancarlo a mano — Playwright lo arranca
   solo si no lo encuentra ya corriendo en `:5173` (ver
   `e2e/playwright.config.ts`).

```bash
make e2e
```

### Los 6 escenarios del plan original, y su estado real

Desde la corrección post-Fase 9 (comprar exige sesión iniciada, ver
`docs/CONTEXTO.md`), los escenarios 2, 3, 4 y 6 empiezan creando una
cuenta e iniciando sesión por la UI real (`e2e/helpers/auth.ts`) antes de
tocar el carrito — antes probaban el camino de invitado, que ya no
existe.

| # | Escenario | Estado |
|---|---|---|
| 1 | Un visitante navega el catálogo, filtra por categoría y busca por texto | ✅ Verificado completo |
| 2 | Se agrega un producto al carrito, se recarga la página, y el carrito sigue ahí | ✅ Verificado completo |
| 3 | Checkout con tarjeta de prueba aprobada, llega a la confirmación | ⏭️ Se salta sin claves reales de Stripe (ver abajo) |
| 4 | Checkout con tarjeta rechazada, muestra el error | ⏭️ Se salta sin claves reales de Stripe (ver abajo) |
| 5 | Un administrador inicia sesión, ve el pedido nuevo, y le cambia el estado | ✅ Verificado completo |
| 6 | El stock se descontó correctamente después de la compra | ✅ Verificado completo — el checkout se completa de verdad gracias al **pago simulado** (ver más abajo y `docs/PAGOS.md`): sin clave real de Stripe, el backend usa una pasarela simulada que confirma el pago en el mismo POST /api/checkout, así que la prueba puede confirmar que el pedido queda "pagado" y el stock reservado baja a 0, sin necesitar Stripe real |

Un séptimo escenario, añadido después del plan original: `07-invitado-no-compra-y-carrito-no-se-mezcla.spec.ts`
verifica directamente la corrección post-Fase 9 — un visitante sin
sesión no puede agregar al carrito ni entrar a `/carrito` o `/checkout`
a mano, y el carrito de una cuenta no se filtra a otra que inicia sesión
después en el mismo navegador (sin cerrar sesión de la primera).
✅ Verificado completo.

### Por qué los escenarios 3 y 4 no se han podido correr todavía

Este proyecto, a la fecha de la Fase 9, no tiene una cuenta de Stripe con
claves reales de test configuradas (`backend/.env` y
`frontend/.env.local` todavía tienen los valores de ejemplo
`sk_test_reemplazar` / `pk_test_reemplazar` — decisión tomada
explícitamente al empezar esta fase, para no bloquear el resto del
testeo en conseguir una cuenta).

**Nota post-Fase 9:** desde que existe el pago simulado (ver
`docs/PAGOS.md`), sin clave real el checkout YA NO falla — se completa
solo, sin pedir tarjeta. Eso es justo lo que hace que 3 y 4 sigan sin
poder correr: esos dos escenarios prueban específicamente la interacción
REAL con Payment Element de Stripe (tarjetas de prueba concretas,
`4242...` y `4000...0002`) — algo que el modo simulado, a propósito, se
salta por completo. `e2e/helpers/stripe.ts` los sigue saltando
(`test.skip`) mientras no haya claves reales, sin importar que el pago
simulado exista.

`e2e/tests/03-checkout-pago-exitoso.spec.ts` y
`e2e/tests/04-checkout-pago-rechazado.spec.ts` están escritos completos y
correctos (siguiendo el patrón oficial de Stripe para automatizar Payment
Element con Playwright: un iframe con
`title="Secure payment input frame"`, tarjeta `4242 4242 4242 4242` para
el éxito, `4000 0000 0000 0002` para el rechazo genérico) — un
`test.skip` los salta automáticamente mientras no haya claves reales
(`e2e/helpers/stripe.ts` detecta esto leyendo los `.env` reales). En
cuanto el proyecto tenga una cuenta de Stripe en modo test, deberían
pasar sin cambiar ni una línea. Además del par de claves, hace falta
`stripe listen --forward-to localhost:8080/api/webhooks/stripe`
corriendo aparte (Stripe no puede llamar a `localhost` desde sus propios
servidores) — ver `docs/PAGOS.md`.

**Una corrección sobre el escenario 4 tal como estaba descrito
originalmente:** el plan decía "...y el stock se libera". Eso no es lo
que hace el sistema, y es el comportamiento CORRECTO (ya probado en
`TestProcesarWebhook_PagoFallido_PedidoSiguePendiente`): un pago
rechazado deja el pedido "pendiente" con su stock TODAVÍA reservado, por
si el cliente reintenta con otra tarjeta en los próximos minutos.
Liberarlo de inmediato en el primer rechazo sería peor experiencia, no
mejor — el stock solo se libera cuando la reserva de 15 minutos vence de
verdad (el job de la Fase 6). La prueba verifica el comportamiento real,
no la descripción original.

### Cómo se resolvió necesitar un pedido "pagado" sin Stripe real

El escenario 5 necesita un pedido en estado "pagado" para poder probar
que el administrador le cambia el estado (el panel solo permite avanzar
manualmente a partir de "pagado" — nunca desde "pendiente", la misma
regla de `admin_pedidos_test.go`). Sin Stripe real, ningún pedido llega
a "pagado" pasando por un pago de verdad.

La solución: `backend/cmd/e2eseed` (un programa Go nuevo, en el mismo
estilo que `cmd/seed` de la Fase 5) que usa los MISMOS casos de uso y
repositorios reales que usa el servidor en producción
(`aplicacion.IniciarCheckout`, `aplicacion.ProcesarWebhookPago`) contra
la Postgres real de desarrollo, sustituyendo solo la pasarela de pago por
un doble que no llama a Stripe — exactamente el mismo patrón que ya usan
`procesar_webhook_mock_test.go` y `checkout_test.go`. El pedido que
produce es indistinguible, en la base de datos, de uno pagado de
verdad: pasó por la misma lógica de negocio real, solo sin la llamada de
red a Stripe. Se invoca automáticamente desde
`e2e/helpers/seed.ts` (`sembrarPedidoPagado()`), y también sirve en modo
`-solo-catalogo` para crear productos de prueba con stock, sin checkout,
para los escenarios 1, 2 y 6.

Nota: `cmd/e2eseed` y el pago simulado (`docs/PAGOS.md`) resuelven un
problema parecido de dos formas distintas, a propósito. `cmd/e2eseed`
llama a los casos de uso DIRECTAMENTE (sin HTTP, sin navegador) — es
para preparar datos de prueba rápido. El pago simulado vive DENTRO del
flujo HTTP real (`POST /api/checkout`) y es lo que usa la app de verdad
cuando tú, como persona, navegas el sitio a mano sin claves de Stripe —
por eso el escenario 5 (que solo necesita QUE EXISTA un pedido pagado,
no probar el checkout en sí) sigue usando `cmd/e2eseed`, mientras que el
escenario 6 (Fase 9) ahora completa el checkout de verdad, por la UI,
gracias al pago simulado.

### Aislamiento y limpieza de datos

Cada escenario crea su propia categoría/producto con un nombre único
(con un sufijo basado en la hora, ej. `Bicicleta E2E Exclusiva msv7l8vu`)
para no depender de qué productos existan hoy en el catálogo real de 100
productos sembrado desde dummyjson.com (Fase 5), y cada uno limpia todo
lo que crea en su `test.afterAll` — usuarios, pedidos, carritos,
productos y categorías de prueba, directamente contra Postgres
(`e2e/helpers/db.ts`), verificado explícitamente al cerrar la Fase 9 (el
catálogo real vuelve a quedar en 11 categorías / 100 productos después de
correr toda la suite).

Las pruebas corren con un solo worker (`workers: 1` en
`playwright.config.ts`) a propósito: todas comparten la MISMA base de
datos real, así que correrlas en paralelo podría hacer que, por ejemplo,
dos checkouts compitieran sin querer por el stock que otro escenario
todavía no había terminado de usar.

## Todo junto

```bash
make test-all     # backend (-race, incluye integración) + frontend
```

`make test-all` NO incluye `make e2e`: a diferencia de las otras tres
capas, E2E necesita el backend corriendo como un proceso aparte y de
larga duración, y automatizar con seguridad "arrancarlo en segundo plano
y garantizar que se apague después, incluso si algo falla" en un
Makefile de Windows es más frágil que pedir un segundo comando explícito
(con `go run`, el proceso hijo real que escucha en el puerto puede quedar
huérfano si solo se mata el proceso padre). Para correr literalmente
todo: `make test-all`, y en otra terminal `make be-run` seguido de
`make e2e` en la primera.
