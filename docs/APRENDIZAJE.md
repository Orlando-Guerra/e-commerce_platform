# Aprendizaje

Conceptos nuevos explicados en simple, a medida que aparecen en el
proyecto. Cada entrada dice en qué fase apareció.

## Fase 1

### Docker Compose y volúmenes persistentes

Un contenedor de Docker es "desechable" por diseño: si lo borras, todo lo
que escribió dentro se pierde. Eso es un problema para una base de datos,
cuyos datos sí queremos conservar entre reinicios.

Un **volumen** es un espacio de almacenamiento que Docker gestiona por
fuera del contenedor. En `docker-compose.yml`:

```yaml
volumes:
  - pgdata:/var/lib/postgresql/data
```

Esto le dice a Postgres "escribe tus archivos en `/var/lib/postgresql/data`
dentro del contenedor", pero esa carpeta en realidad está mapeada al
volumen `pgdata`, que vive fuera del contenedor. Si borras el contenedor
(`docker compose down`) el volumen sigue existiendo y los datos con él. Solo
se borra si pides explícitamente `docker compose down -v`.

### `${VAR:-valor_por_defecto}` en docker-compose.yml

Es sintaxis de shell, no de Docker. Significa "usa la variable de entorno
`VAR` si está definida (por ejemplo, en el archivo `.env`); si no,
usa `valor_por_defecto`". Así el proyecto funciona nada más clonarlo,
incluso si todavía no has copiado `.env.example` a `.env`.

### `healthcheck` en Postgres

Un contenedor puede estar "iniciado" pero la base de datos dentro puede
tardar unos segundos más en aceptar conexiones. El `healthcheck` ejecuta
`pg_isready` cada pocos segundos y marca el contenedor como `healthy`
solo cuando Postgres ya acepta conexiones de verdad. Esto importa cuando
otro proceso (una migración, el backend) necesita esperar a que la base de
datos esté realmente lista, no solo "iniciada".

### Variables de entorno como configuración

En vez de escribir el puerto, las claves de Stripe o la contraseña de la
base de datos directamente en el código, se leen de variables de entorno
al arrancar el proceso (`config.Cargar` en
`backend/internal/infraestructura/config/config.go`). Ventajas:

- El mismo binario compilado sirve para desarrollo, pruebas y producción:
  lo único que cambia son las variables de entorno, no el código.
- Los secretos (contraseñas, claves de Stripe) nunca quedan escritos en el
  código fuente ni en el historial de git.

### CORS (Cross-Origin Resource Sharing)

**El problema:** el navegador aplica una regla de seguridad llamada
"same-origin policy" (política del mismo origen). Por defecto, JavaScript
que corre en una página de `http://localhost:5173` (el frontend) **no
puede leer** la respuesta de una petición a `http://localhost:8080` (el
backend), porque son "orígenes" distintos (distinto puerto ya cuenta como
distinto origen, aunque el host sea el mismo `localhost`). Esto no es un
capricho: evita que una página maliciosa cualquiera haga peticiones a tu
banco usando la sesión que tienes abierta en otra pestaña y lea la
respuesta.

**La solución:** el servidor (el backend) puede decirle explícitamente al
navegador "confío en que el origen `http://localhost:5173` lea mis
respuestas", añadiendo una cabecera `Access-Control-Allow-Origin` a sus
respuestas. Eso es lo que hace `middleware.CORS` en
`backend/internal/api/middleware/cors.go`: mantiene una lista blanca de
orígenes permitidos (tomada de la variable de entorno
`CORS_ALLOWED_ORIGINS`) y solo añade esa cabecera cuando la petición viene
de un origen conocido.

**¿Por qué en la Fase 1 y no antes?** Porque hasta que no existen dos
procesos corriendo en dos puertos distintos (el backend en `:8080`, el
frontend en `:5173`) no hay "orígenes cruzados" que resolver. Es un
problema que solo aparece cuando frontend y backend son aplicaciones
separadas — que es la decisión de arquitectura que tomamos para este
proyecto (frontend en React/Vite, sin backend-for-frontend intermedio).

**Sobre el "preflight" OPTIONS:** cuando el navegador va a hacer una
petición "no trivial" (con método `PUT`/`PATCH`/`DELETE`, o con cabeceras
como `Authorization`), primero manda automáticamente una petición
`OPTIONS` preguntando "¿me dejas hacer esta petición?". El servidor debe
responder con las cabeceras `Access-Control-Allow-*` sin ejecutar ninguna
lógica de negocio. Por eso `middleware.CORS` corta ahí mismo con un `204
No Content` en vez de dejar pasar el `OPTIONS` al handler real.

**Nota importante:** CORS es una protección que aplican los *navegadores*,
no el servidor. Un cliente que no sea un navegador (como `curl`, o un
script) puede leer la respuesta igual, tenga o no la cabecera CORS —
por eso en las pruebas con `curl` de la Fase 1, una petición desde un
origen "no permitido" igual devuelve `200 OK` con el cuerpo completo.
Lo que cambia es que un navegador real, al ver que falta la cabecera
`Access-Control-Allow-Origin`, bloquea que el JavaScript de la página
*lea* esa respuesta, aunque la petición ya se haya hecho.

### TanStack Query vs. `useState` + `fetch`

Con `useState` + `fetch` a mano, cada componente que pide datos al backend
tiene que reinventar: una bandera de "cargando", una de "error", guardar
los datos, evitar pedir lo mismo dos veces si dos componentes lo necesitan,
volver a pedir los datos si el usuario vuelve a la pestaña, reintentar si
falló por una caída de red momentánea, etc. Con muchas pantallas, ese
código se repite o se vuelve inconsistente (una pantalla maneja el error
distinto que otra).

TanStack Query resuelve todo eso una sola vez: le das una `queryKey` (una
"etiqueta" para los datos, ej. `['salud']`) y una función que los obtiene
(`queryFn`), y la librería se encarga de la caché, el estado de
carga/error, evitar peticiones duplicadas, reintentos y revalidación. En
`frontend/src/hooks/useSaludBackend.ts` se ve el patrón mínimo; en la
Fase 7 se usará para el catálogo, el carrito y el checkout.

### Vite y las variables `VITE_*`

Vite es el "empaquetador" (bundler) y servidor de desarrollo del frontend.
Solo expone al código del navegador las variables de entorno que empiezan
con el prefijo `VITE_` (ej. `VITE_API_URL`). Esto es una medida de
seguridad: cualquier variable sin ese prefijo (secretos del backend, si
por error estuvieran en el mismo `.env`) nunca termina en el JavaScript
que se descarga el navegador.

## Fase 2

### Tipos de ID distintos en vez de `string` para todo

Cada entidad tiene su propio tipo (`ProductoID`, `VarianteID`, `PedidoID`,
etc.), definidos como `type ProductoID string`. En tiempo de ejecución
siguen siendo cadenas de texto normales, pero el compilador de Go los trata
como tipos distintos: una función que espera un `VarianteID` no acepta un
`ProductoID`, aunque ambos "sean" strings por dentro. Sin esto, sería fácil
escribir por accidente `ObtenerVariantePorID(producto.ID)` (pasando el ID
equivocado) y que el código compile igual, para fallar solo en tiempo de
ejecución con un "no encontrado" confuso. Con tipos distintos, ese error se
detecta al compilar.

### El patrón "constructor que valida" (`NuevoProducto`, `NuevaVariante`...)

En vez de crear un `Producto{}` directamente (un "struct literal"), el
dominio expone funciones `NuevoProducto(...)`, `NuevaVariante(...)`, etc.,
que validan los datos y devuelven un error si algo no cumple las reglas
mínimas (nombre vacío, precio negativo, email con formato inválido). Esto
garantiza que **si existe un `Producto`, es porque pasó la validación** —
ningún código en el resto del proyecto tiene que volver a comprobar "¿este
producto tiene nombre?" en cada sitio donde lo use. La validación ocurre
una sola vez, en la frontera donde entran los datos (el formulario de
administración, en la Fase 4), que es exactamente donde las reglas de
trabajo del proyecto dicen que corresponde validar.

### El patrón de "instantánea" (snapshot) en `LineaPedido`

`LineaPedido` copia el nombre, el SKU y el precio de la variante en el
momento de la compra, en vez de solo guardar una referencia (`VarianteID`)
y consultar el catálogo cada vez que hace falta mostrar el pedido. La razón:
el catálogo cambia con el tiempo (precios suben, productos se renombran o
se eliminan), pero un pedido histórico debe seguir mostrando exactamente lo
que el cliente pagó el día que compró, no los datos actuales del catálogo.
Este mismo patrón reaparece en la Fase 6: el total del pedido se calcula
una vez, al iniciar el checkout, a partir del catálogo en ese instante — y
ese total ya no cambia aunque el precio del producto cambie después.

### La máquina de estados del pedido como tabla, no como `if`/`switch` sueltos

`transicionesValidas` (en `maquina_estados.go`) es un mapa que dice, para
cada estado, a qué otros estados se puede pasar directamente. `CambiarEstado`
consulta ese mapa antes de mutar el pedido. La alternativa —un montón de
`if p.Estado == "pagado" && nuevo == "preparando" { ... }` repartidos por
el código— tiene un problema: nada garantiza que todos esos `if` estén de
acuerdo entre sí, y añadir un estado nuevo obliga a buscar y actualizar
cada uno. Con una tabla centralizada, las reglas de transición viven en un
solo lugar, y es literalmente imposible que otra parte del código mueva un
pedido de un estado a otro sin pasar por esa tabla — porque `Estado` no se
modifica en ningún otro método.

### `errors.Is` y `errors.As`: dos preguntas distintas sobre un error

- `errors.Is(err, dominio.ErrTransicionInvalida)` responde **"¿este error
  es (o envuelve) ese error centinela?"** — sirve para decidir *qué hacer*
  con el error (ej. "si es un error de transición inválida, devuelve 409
  Conflict en la API").
- `errors.As(err, &errTransicion)` responde **"¿puedo sacar de este error
  un `*ErrorTransicionEstado` con sus campos `Desde`/`Hacia`?"** — sirve
  para *obtener detalle* del error (ej. armar el mensaje "no se puede pasar
  de pagado a cancelado").

`ErrorTransicionEstado` implementa un método `Unwrap() error` que devuelve
`dominio.ErrTransicionInvalida`. Ese método es lo que conecta ambas
preguntas: sin él, `errors.Is` no tendría forma de saber que ese error
concreto "es" un error de transición inválida.

### El puerto `Reloj`

Ningún código de dominio o de casos de uso llama a `time.Now()`
directamente; lo pide a través del puerto `Reloj`. Esto se explica en
detalle en `backend/internal/dominio/puertos/reloj.go`: permite que un test
de "esta reserva vencida hace 10 minutos se libera" controle el tiempo
exactamente, en vez de depender de `time.Sleep` real o de tocar el reloj
del sistema operativo. Se usa por primera vez de verdad en la Fase 3
(reserva de stock con expiración).

## Fase 3

### Migraciones con `golang-migrate`

Una migración es un archivo SQL con un cambio concreto al esquema de la
base de datos (crear una tabla, añadir una columna...), numerado en orden
(`000001_categorias.up.sql`, `000002_productos_variantes.up.sql`, ...).
`golang-migrate` lleva la cuenta de cuáles ya se aplicaron en una tabla
propia, `schema_migrations`, así que `make migrate-up` siempre sabe
exactamente qué falta por correr, sin importar en qué máquina se ejecute.

Cada migración tiene un par `.up.sql` (aplicar el cambio) y `.down.sql`
(deshacerlo). Probé `make migrate-down` seguido de `make migrate-up` en la
Fase 3 para confirmar que de verdad se puede revertir, no solo avanzar —
algo que conviene comprobar una vez con cada proyecto nuevo, porque un
`.down.sql` roto no se nota hasta que hace falta usarlo de verdad, muchas
veces en plena emergencia.

### El problema de la última unidad, y `SELECT ... FOR UPDATE`

Este es el problema central de la Fase 3, ya explicado con detalle línea
por línea en el código
(`backend/internal/infraestructura/postgres/inventario.go`, función
`RegistrarMovimiento`): dos clientes intentando comprar la última unidad
de un producto al mismo tiempo.

La idea en una frase: `SELECT ... FOR UPDATE` bloquea la fila que se está
leyendo hasta que la transacción actual termina, así que si dos peticiones
intentan leer y decidir sobre la misma fila a la vez, la segunda tiene que
ESPERAR a que la primera termine — y para entonces, ya ve el valor
actualizado, no uno viejo. Es lo mismo que se usó para el mismo problema en
el proyecto de reservas (evitar que dos personas reserven el mismo horario
a la vez).

La prueba de la Fase 3 lanzó dos goroutines a competir de verdad por la
última unidad, contra la base de datos real (no simulado): una ganó, la
otra recibió `ErrStockInsuficiente`, y el estado final de la base de datos
quedó correcto (0 disponibles, 1 reservada) — no "1.5" ni ningún estado
intermedio inconsistente.

### Por qué el stock vive en DOS números (`disponible` + `reservado`), no en uno solo

Se explica a fondo en el dominio
(`entidades/inventario.go`), pero el resumen es: si "reservar al iniciar
checkout" y "descontar al confirmar el pago" restaran los dos del mismo
contador, una compra pagada descontaría el doble. Separar "disponible"
(lo que se puede vender ahora) de "reservado" (lo apartado para pedidos
pendientes de pago) hace que cada operación tenga un efecto claro y sin
ambigüedad, y que sumando ambos números siempre se sepa cuánta unidad
física hay en total.

### Por qué un historial de movimientos es mejor que sobrescribir un número de stock

Si `variantes` tuviera una sola columna `stock` que cada operación
sobrescribe (`UPDATE variantes SET stock = stock - 1`), el sistema sabría
"cuánto queda" pero no "por qué" ni "cuándo cambió". Con un historial
completo en `movimientos_inventario`:

- **Se puede auditar**: si el stock de un producto se ve raro, se puede
  ver la lista completa de movimientos que lo llevaron ahí — no hay que
  confiar ciegamente en un número.
- **Se puede reconstruir el stock en cualquier momento pasado**: "¿cuánto
  stock había el 3 de marzo a las 10am?" es una consulta sobre el
  historial, no algo que se perdió para siempre al sobrescribir un número.
- **Es más difícil corromper por un bug**: un `UPDATE` directo mal escrito
  puede dejar el número en cualquier valor sin dejar rastro de qué pasó;
  insertar un movimiento nuevo, en cambio, nunca destruye información
  anterior.

La tabla `stock_variantes` (con `disponible`/`reservado`) SÍ es un número
que se sobrescribe — pero deliberadamente, como una caché derivada del
historial, actualizada en la misma transacción que cada movimiento nuevo,
nunca como la única fuente de verdad. Si algún día hubiera dudas sobre si
esa caché quedó desincronizada, se puede recalcular desde cero sumando
todo el historial.

### `JSONB` para guardar un "value object" embebido (`DireccionEnvio`)

`DireccionEnvio` es un conjunto de campos (calle, ciudad, código postal...)
que siempre se lee y se escribe como una unidad junto con su Pedido, y
nunca se consulta por sus campos internos (no existe "buscar pedidos por
ciudad" en los requisitos). Guardarlo como una sola columna `JSONB` en vez
de ocho columnas sueltas (`direccion_linea1`, `direccion_ciudad`, ...)
mantiene la tabla `pedidos` más legible, a cambio de perder la capacidad
de indexar o filtrar por un campo individual de la dirección — una
pérdida aceptable porque esa capacidad no la necesitamos.

### El patrón `INSERT ... ON CONFLICT DO UPDATE` (upsert)

"Upsert" = "update" + "insert": una sola instrucción que inserta la fila
si no existe, o la actualiza si ya existía, sin que el código Go tenga que
consultar primero "¿existe?" para decidir cuál de las dos operaciones
hacer (lo que además abriría su propia condición de carrera). Los
repositorios de esta fase lo usan para que un solo método `Guardar`
funcione tanto para crear como para editar.

### FK a propósito ausentes: historial inmutable vs. integridad referencial

`lineas_pedido.variante_id` y `movimientos_inventario.variante_id` NO
tienen restricción de llave foránea (`FOREIGN KEY`) hacia `variantes`,
a pesar de guardar un ID que en teoría "debería" existir ahí. Es
intencional: ambas tablas son historial inmutable (instantáneas de pedidos
ya hechos, o el registro de por qué cambió el stock), y no deben depender
de que un producto siga existiendo en el catálogo, ni bloquear su borrado.
Es el mismo principio explicado en la Fase 2 sobre `LineaPedido` como
instantánea, llevado a la base de datos.

En cambio, `stock_variantes.variante_id` SÍ tiene FK con
`ON DELETE CASCADE` hacia `variantes`, porque esa tabla no es histórica: es
un contador del estado ACTUAL de una variante viva, y no tiene sentido que
sobreviva a la variante que describe.

### `pgxpool`: un *pool* de conexiones, no una sola conexión

Abrir una conexión nueva a Postgres por cada petición HTTP sería lento (el
handshake de TCP + autenticación tarda). Un *pool* mantiene un grupo de
conexiones ya abiertas y las reparte entre las peticiones que las
necesitan en cada momento, reutilizándolas. `postgres.NuevoPool` además
hace un `Ping` al crear el pool, para que el servidor falle al arrancar
—con un mensaje claro— si la base de datos no está disponible, en vez de
arrancar "en verde" y fallar de forma confusa en la primera visita.

### Por qué `/salud` ahora comprueba la base de datos, no solo el proceso HTTP

Antes (Fase 1), `/salud` solo probaba que el proceso Go seguía vivo. Un
servidor puede estar "vivo" (responde HTTP) y al mismo tiempo ser
completamente inútil porque perdió la conexión con su base de datos. Un
chequeo de salud que ignore sus dependencias da una falsa sensación de que
todo funciona. Por eso ahora `/salud` hace `pool.Ping(ctx)` y devuelve
`503 Service Unavailable` si la base de datos no responde — se probó
apagando el contenedor de Postgres a propósito y confirmando el `503`.

## Fase 4

### Paginación por cursor vs. `OFFSET`: por qué importa con muchos productos

La forma "obvia" de paginar en SQL es `OFFSET`: `LIMIT 20 OFFSET 40` para
la página 3 (saltar 40, traer 20). Es simple y permite saltar a cualquier
página por número. Pero tiene dos problemas reales que empeoran con el
tamaño del catálogo:

1. **Se vuelve más lenta cuanto más profunda es la página.** Para
   calcular `OFFSET 40`, Postgres tiene que primero encontrar y descartar
   las 40 filas anteriores — en cada petición, no solo la primera vez. La
   página 3 hace ese trabajo extra sobre 40 filas; la página 1000 lo hace
   sobre 20,000, aunque ninguna de esas filas se devuelva nunca. Con un
   catálogo pequeño no se nota; con miles de productos, las páginas
   profundas se vuelven notablemente más lentas que las primeras.
2. **Es inconsistente si el catálogo cambia mientras alguien pagina.** Si
   se inserta un producto nuevo entre que alguien pide la página 1 y la
   página 2, todo se corre una posición: puede que un producto aparezca
   dos veces (una vez en cada página) o que otro desaparezca sin que nadie
   lo vea. `OFFSET` cuenta posiciones, no identifica productos concretos.

La paginación por cursor (también llamada *keyset pagination*) no cuenta
posiciones: en vez de "sáltate 40 y dame 20", pide "dame los 20 productos
que vienen después de ESTE de aquí" — el cursor codifica la posición
exacta (`creado_en`, `id`) del último producto que el cliente ya vio. La
consulta usa esa posición directamente en el `WHERE` (`WHERE (creado_en,
id) < (...)`), apoyada en un índice, así que encontrar el punto de partida
es rápido sin importar qué tan "profunda" sea la página — y como identifica
una posición real, no un conteo, insertar o borrar productos en otro lado
del catálogo no descoloca ni duplica nada.

La contrapartida: con cursor no se puede saltar directo a "la página 47"
— solo se puede pedir "la siguiente" o "la anterior" desde una posición
conocida. Para un catálogo de scroll infinito (que es lo que se está
construyendo aquí) eso es exactamente lo que se necesita y nunca se echa
en falta; para un panel con números de página clickeables ("1 2 3 ... 50")
sí haría falta `OFFSET` u otra técnica, aceptando su costo a cambio de esa
navegación.

El cursor que ve el cliente es un token opaco (`cursor.go`, base64 de un
JSON con `creado_en` e `id`): nadie fuera del backend necesita saber qué
hay codificado ahí, solo reenviar exactamente lo que recibió.

### JWT (JSON Web Token): qué contiene y cómo se verifica

Un JWT tiene tres partes separadas por puntos: cabecera (qué algoritmo de
firma se usó), payload (los "claims" — en este proyecto, el ID del usuario
y su rol) y firma. La cabecera y el payload son solo texto en base64, NO
están cifrados: cualquiera que tenga el token puede leerlos (por eso nunca
se mete nada sensible ahí, como la contraseña). Lo que hace al token
confiable es la FIRMA: se calcula con un secreto (`JWT_SECRET`) que solo el
servidor conoce, así que nadie puede fabricar un token válido ni modificar
uno existente (cambiar el rol de "cliente" a "administrador" en el payload,
por ejemplo) sin que la firma deje de coincidir al verificarla.

Verificar un token es sin estado (*stateless*): el servidor no necesita
consultar una base de datos para saber si el token es válido, solo
recalcular la firma con su secreto y compararla. Eso lo hace rápido y
simple, a cambio de una limitante real: un token ya emitido sigue siendo
válido hasta que expira, aunque el rol del usuario cambie después (se
comprobó en la Fase 4: tras promover una cuenta a administrador
directamente en la base de datos, hubo que volver a iniciar sesión para
que el nuevo token reflejara el rol nuevo — el token viejo seguía
diciendo "cliente"). Para un proyecto de este tamaño es un costo
aceptable; sistemas más grandes resuelven esto con tokens de vida corta
más un mecanismo de refresco, algo que no hace falta aquí.

### bcrypt: por qué un hash "lento" a propósito

Se explica en detalle en el código
(`infraestructura/seguridad/contrasena.go`), resumen corto: un hash
rápido (como SHA-256) es lo opuesto a lo que se necesita para contraseñas.
Si la base de datos de usuarios se filtra alguna vez, lo que protege a los
usuarios no es que el hash sea "irreversible" en teoría —es que probar
millones de contraseñas candidatas contra ese hash sea lento y caro en la
práctica. bcrypt está diseñado exactamente para eso, y además genera una
sal aleatoria distinta por contraseña, así que dos usuarios con la misma
contraseña no delatan que la comparten.

### Autenticación vs. autorización, como dos middlewares separados

"¿Quién eres?" (autenticación) y "¿puedes hacer esto?" (autorización) son
preguntas distintas, resueltas por dos middlewares distintos
(`Autenticacion` y `RequerirAdmin`) que se encadenan. Separarlos permite
componerlos: una ruta que solo necesita saber quién eres (ninguna en este
proyecto todavía, pero por ejemplo "ver mi propio perfil" en el futuro) usa
solo `Autenticacion`; una ruta de administración encadena las dos. Fundir
ambas cosas en un solo middleware "verificar todo" habría hecho imposible
esa reutilización.

### DTOs: por qué no serializar las entidades del dominio directamente

Se explica en `api/dto/errores.go`: si un handler devolviera
`entidades.Usuario` tal cual como JSON, el campo `ContrasenaHash`
—el hash de la contraseña— se filtraría en la respuesta a menos que
alguien se acuerde de excluirlo a mano. Un DTO (`UsuarioResponse`)
explícito, que simplemente no tiene ese campo, hace ese error imposible
en vez de depender de que nadie lo olvide. Además desacopla el contrato
HTTP del modelo interno: el dominio se puede reestructurar sin romper a
quien consume la API, siempre que el mapeo `Desde*` se actualice.

### El "composition root": por qué `main.go` conoce todas las capas

`main.go` es el único archivo del proyecto que importa infraestructura
concreta (Postgres, bcrypt, JWT) Y casos de uso Y handlers a la vez, y los
conecta unos con otros (`construirRouter`). Se le llama "composition
root" (raíz de composición): es la excepción intencional a la regla de
capas, el único lugar donde se decide qué implementación real usa cada
puerto. El dominio y los casos de uso nunca ven este archivo ni saben que
existe — por eso se pueden testear sin él.

### Un bug real encontrado en la verificación: `500` en vez de `409`

Al probar borrar una categoría que todavía tenía productos, la API
devolvía `500 Internal Server Error` con un mensaje genérico, aunque el
`RESTRICT` de Postgres SÍ estaba bloqueando el borrado correctamente. El
problema no era la base de datos, era que ese error de Postgres (violación
de llave foránea, SQLSTATE `23503`) caía en el caso por defecto de
`manejarError`, pensado para errores realmente inesperados. Un `500` le
dice al cliente "algo se rompió en el servidor, no es tu culpa"; lo
correcto aquí era un `409 Conflict` ("tu petición es válida, pero choca
con el estado actual del sistema — esta categoría está en uso"). Se
corrigió detectando ese código de Postgres específico
(`esViolacionLlaveForanea`) y traduciéndolo a un nuevo error de dominio,
`dominio.ErrRecursoEnUso`, mapeado a `409`. Elegir bien el código HTTP no
es un detalle cosmético: le dice al cliente de la API si tiene sentido
reintentar la petición tal cual (nunca, en un `409` de este tipo) o si es
un fallo temporal del servidor (con un `500`, sí podría tener sentido
reintentar).

## Fase 5

### Carrito (borrador) vs. Pedido (instantánea): dos verdades distintas a propósito

El carrito y el pedido parecen lo mismo ("una lista de productos con
cantidades"), pero cumplen roles opuestos. El carrito es un BORRADOR: no
guarda precios, solo IDs de variante y cantidades, y se puede editar
libremente. El pedido es una INSTANTÁNEA congelada en el momento del
checkout: cada línea copia el nombre y el precio EXACTOS de ese instante
(ver Fase 2). El paso de uno a otro —`IniciarCheckout`— es exactamente el
momento donde el borrador se "revela" contra el catálogo real y deja de
poder cambiar. Antes de ese momento, nada está comprometido: ni el precio,
ni el stock, ni el pedido existen todavía.

### El puerto `PasarelaPago` dando sus frutos: verificar checkout sin llamar a Stripe

Esto es lo que se prometió explicar desde la Fase 2: la Fase 5 verificó
CUATRO escenarios completos de checkout —recálculo correcto del total,
reserva atómica de stock, rechazo limpio ante stock insuficiente, y dos
checkouts compitiendo por la última unidad— contra Postgres real, sin
tocar la red ni la cuenta de Stripe ni una sola vez. Bastó con una
implementación falsa de `puertos.PasarelaPago` (`pasarelaFalsa` en el test
temporal) que devuelve una respuesta fija al instante. El caso de uso
`IniciarCheckout` ejecutó exactamente el mismo código que ejecutaría en
producción — no sabe ni le importa si "Stripe" al otro lado del puerto es
real o falso.

### Bloqueo de MÚLTIPLES filas en el mismo orden, para evitar interbloqueos

`RegistrarMovimientos` (plural, Fase 5) reserva el stock de varias
variantes distintas —un carrito con productos diferentes— como una sola
transacción atómica. Eso significa bloquear varias filas de
`stock_variantes` dentro de la MISMA transacción, y ahí aparece un peligro
nuevo que no existía con `RegistrarMovimiento` (singular, Fase 3): el
interbloqueo (*deadlock*).

Ejemplo concreto: el checkout A reserva las variantes "camiseta" y
"pantalón", en ese orden. Al mismo tiempo, el checkout B reserva las
mismas dos variantes, pero en el orden "pantalón" y luego "camiseta". Si A
alcanza a bloquear "camiseta" y B alcanza a bloquear "pantalón" antes de
que ninguno siga, entonces A espera a que se libere "pantalón" (que tiene
B) y B espera a que se libere "camiseta" (que tiene A) — los dos esperan
para siempre, un interbloqueo.

La solución es simple pero hay que aplicarla siempre: antes de bloquear
nada, `RegistrarMovimientos` ORDENA los movimientos por ID de variante.
Así, TODAS las transacciones —sin excepción, sin coordinarse entre sí—
bloquean las filas siempre en el mismo orden. Con eso, la situación de
arriba es imposible: quien llegue segundo a una fila siempre espera a
quien llegó primero, nunca al revés, así que no puede haber un ciclo de
esperas mutuas.

### Por qué el checkout no deshace nada si Stripe falla a medias

`IniciarCheckout` reserva el stock, guarda el pedido, y SOLO DESPUÉS le
pide un PaymentIntent a Stripe. Si esa llamada a Stripe falla (la red
falla, Stripe está caído), el pedido se queda "pendiente" con su stock ya
reservado — el caso de uso no intenta deshacer la reserva a mano.

¿Por qué es correcto no deshacerlo? Porque el pedido YA tiene
`ReservaExpiraEn` puesto. El job en segundo plano de la Fase 6 va a
liberar automáticamente cualquier pedido pendiente cuya reserva venza sin
haberse pagado — exactamente el mismo mecanismo que protege contra un
cliente que simplemente abandona el checkout sin pagar. No hace falta un
mecanismo de "deshacer" (rollback) distinto para el caso "Stripe falló":
el sistema ya se autorepara con el tiempo, con un solo mecanismo que
cubre todos los casos donde un pedido pendiente nunca se paga.

### El SDK de Stripe: una clave global de proceso, no un cliente por petición

`stripe.Key = claveSecreta` (en `infraestructura/pagos/stripe.go`) es una
variable de PAQUETE, no un campo de un struct — se configura una sola vez
al arrancar el servidor, y de ahí en adelante funciones sueltas como
`paymentintent.New(params)` la usan automáticamente. Es distinto del
patrón de "cliente" más común en otros SDKs (crear un objeto cliente y
llamar a sus métodos); Stripe lo ofrece igual como opción
(`paymentintent.Client`), pero para un proyecto con una sola cuenta de
Stripe, la forma más simple (variable global) es suficiente y es la que
usa la mayoría de la documentación oficial.

### El script de siembra (`cmd/seed`) y por qué datos reales valen más que datos inventados

Probar paginación, filtros y búsqueda con dos o tres productos escritos a
mano no revela mucho: cualquier bug de "la página 2 no debería repetir
resultados de la página 1" solo se nota con datos suficientes para que
existan varias páginas de verdad. `cmd/seed` (Fase 5) resuelve esto
llamando a una API pública gratuita, [dummyjson.com](https://dummyjson.com)
(100+ productos reales con nombre, descripción, precio, categoría e
imagen), y los carga usando los MISMOS casos de uso que usaría un
administrador real (`CrearCategoria`, `CrearProducto`) — así el seed
también sirve como una prueba más de que esos casos de uso funcionan.

### Espacio en disco: un problema real de infraestructura, no de código

A mitad de esta fase, el disco se llenó por completo (0 bytes libres) y
el compilador de Go no podía ni escribir el binario de salida — un
recordatorio de que "no compila" no siempre es un bug en el código. La
causa: cuatro proyectos de Docker corriendo a la vez (este y tres
anteriores) acumulando imágenes, volúmenes y caché de build sin límite.
Se resolvió depurando Docker por completo salvo lo necesario para este
proyecto (decisión explícita del usuario, ver `docs/CONTEXTO.md`), lo que
liberó suficiente espacio para seguir. Vale la pena revisar
`docker system df` de vez en cuando en cualquier máquina con varios
proyectos en Docker corriendo a la vez.

## Fase 6

### "Al menos una vez", no "exactamente una vez": el modelo mental correcto para webhooks

Muchos sistemas de mensajería (y los webhooks de Stripe son uno) están
diseñados con la garantía de **"at least once delivery"** (al menos una
entrega), nunca "exactamente una". Es una elección de diseño deliberada
del lado de quien envía: es mucho más fácil garantizar "definitivamente
te lo mandé, puede que más de una vez" que garantizar "te lo mandé
exactamente una vez pase lo que pase" (esto último requeriría que
emisor y receptor se pusieran de acuerdo perfectamente sobre si una
entrega llegó o no, incluso ante fallos de red — un problema
genuinamente difícil, conocido en sistemas distribuidos). La consecuencia
práctica es que **cualquier receptor de webhooks tiene que ser
idempotente por diseño**, no como una optimización opcional — se explica
a fondo, con el test que lo demuestra, en `docs/PAGOS.md`.

### Un bug real: `ConstructEvent` exige que la versión de API coincida

Al firmar un evento de prueba y verificarlo con el SDK oficial, la
verificación fallaba con un error sobre "API version mismatch" — el SDK
de Stripe, por defecto, rechaza un webhook si su campo `api_version` no
coincide EXACTAMENTE con la versión para la que se compiló esa versión
del SDK. Como el payload de prueba no traía ese campo, la verificación
fallaba.

La causa raíz revela algo importante: la versión de API de un webhook la
fija la cuenta de Stripe (o el endpoint) en el momento en que se
configuró, no el SDK que lo verifica. Si algún día se actualiza la
versión del SDK (`stripe-go`) sin volver a configurar el webhook en el
dashboard de Stripe con la nueva versión, TODOS los webhooks reales
empezarían a fallar esta comprobación — un efecto secundario sorprendente
de algo tan rutinario como `go get -u`. Se resolvió usando
`ConstructEventWithOptions` con `IgnoreAPIVersionMismatch: true`, un
riesgo aceptado conscientemente porque este adaptador solo lee un puñado
de campos muy estables entre versiones (el ID del evento, el ID del
PaymentIntent) — nunca los campos que sí cambian de forma entre
versiones de la API.

### Un bug real: la caché de un método que "solo se usaba para una cosa"

`RepositorioPedidos.ObtenerPendientesVencidos` se escribió en la Fase 3
sin cargar las líneas del pedido, con el razonamiento (documentado en su
momento) de que "el job que lo usa solo necesita el ID para cancelar y
liberar stock". Ese razonamiento resultó estar mal: para liberar el
stock hace falta saber QUÉ variante y CUÁNTA cantidad devolver a
"disponible" — información que vive exactamente en las líneas que el
método no traía.

El bug no se notó al escribir el código (compilaba perfecto, no lanzaba
ningún error) — se notó al escribir el TEST que verifica el
comportamiento completo: el pedido sí se cancelaba, pero el stock nunca
volvía a estar disponible, porque el job iteraba sobre una lista de
líneas vacía sin que nada avisara que estaba vacía por error y no porque
el pedido no tuviera productos. Es un buen ejemplo de por qué "compila y
no lanza excepciones" no es lo mismo que "hace lo que se supone que debe
hacer" — y de por qué vale la pena escribir un test que compruebe el
efecto real (el stock volvió a estar disponible), no solo que la llamada
no falló.

### Probar la verificación de firmas sin necesitar una cuenta de Stripe

`webhook.GenerateTestSignedPayload` (parte del SDK oficial de Stripe) crea
una firma HMAC real, con el mismo algoritmo exacto que usan los
servidores de Stripe, a partir de un payload y un secreto compartido —
sin ninguna llamada de red. Esto permitió probar la parte más sensible
de todo el proyecto (¿de verdad rechazamos payloads sin firma válida?
¿de verdad aceptamos los que sí la tienen?) con la misma rigurosidad que
tendría una prueba contra Stripe real, sin necesitar una cuenta,
credenciales, ni conexión a internet. La única pieza que esto NO prueba
es la entrega real por red desde los servidores de Stripe — para eso
existe `stripe listen`, documentado en `docs/PAGOS.md` para cuando haya
una cuenta de Stripe real disponible.

### El job en segundo plano: `time.Ticker` y por qué no hace falta más

`iniciarJobLiberacionReservas` (`main.go`) usa `time.NewTicker` para
correr `LiberarReservasVencidas` cada minuto, para siempre, en una
goroutine separada. Es deliberadamente simple: sin coordinación entre
varias instancias del servidor (innecesaria con una sola instancia, que
es el alcance de este proyecto) y sin apagado ordenado (*graceful
shutdown*). Esto último es seguro porque cada pasada del job es
**idempotente por construcción**: solo toca pedidos que están realmente
vencidos en ese momento, así que interrumpir el proceso a mitad de una
pasada no deja nada a medias — la siguiente pasada, un minuto después,
recoge cualquier pedido que se haya quedado pendiente de liberar.

## Fase 7

### El carrito sin estado global propio: la caché de TanStack Query como única fuente de verdad

Se explicó antes de construirlo (con tu confirmación): `localStorage`
guarda SOLO el ID del carrito (`estado/carritoId.ts`), nunca sus
productos. `useCarrito` (hooks/useCarrito.ts) pide el contenido real al
servidor con `useQuery(['carrito', carritoId], ...)`. Cualquier
componente que llame a `useCarrito()` —el badge del header, la página del
carrito— lee de esa MISMA entrada de caché. Cuando una mutación (agregar,
quitar, cambiar cantidad) tiene éxito, se actualiza esa entrada con
`queryClient.setQueryData(...)`, y React vuelve a renderizar
automáticamente TODOS los componentes suscritos a ella — sin Redux, sin
Zustand, sin pasar props de carrito por ningún lado. Se verificó en el
navegador: agregar un producto en la página de detalle actualizó el badge
del header al instante, sin recargar la página.

### `useInfiniteQuery` y `useQueries`: dos formas distintas de "más de una consulta"

- `useInfiniteQuery` (catálogo y productos de administración) es para
  UNA secuencia de páginas relacionadas entre sí por un cursor: cada
  página "sabe" cuál es la siguiente. Encaja perfecto con la paginación
  por cursor del backend (Fase 4) — el `cursor_siguiente` de una página
  es literalmente el parámetro que pide la próxima.
- `useQueries` (detalle de cada línea del carrito) es para un número
  VARIABLE de consultas INDEPENDIENTES entre sí (una por variante en el
  carrito) — no hay "página siguiente", solo "N peticiones en paralelo,
  cada una con su propio estado de carga/error".

Usar el que no corresponde funcionaría a medias: `useQueries` para el
catálogo no sabría paginar; `useInfiniteQuery` para el carrito sería
forzar una relación de "página siguiente" que no existe entre las líneas.

### Stripe Elements en dos actos, y por qué no se puede saltar el primero

`CheckoutPage` tiene dos pasos porque Stripe Elements necesita el
`client_secret` de un PaymentIntent que YA EXISTE para poder dibujarse —
no hay forma de mostrar el formulario de tarjeta antes de que el backend
calcule el total real y cree el intento de pago (Fase 5). Por eso el
formulario de envío se manda primero (`POST /api/checkout`), y solo
cuando esa respuesta trae el `cliente_secreto` se monta `<Elements
options={{ clientSecret }}>` con el formulario de pago real dentro.

`redirect: 'if_required'` en `stripe.confirmPayment()` evita el salto de
página completo salvo que el método de pago elegido lo necesite de
verdad (algunas billeteras sí requieren autenticación fuera del sitio);
para una tarjeta normal, el resultado de la confirmación vuelve
directamente al código JavaScript, sin recargar la página — mejor
experiencia dentro de una SPA.

**Verificado sin necesitar Stripe real:** con la clave de prueba
`sk_test_reemplazar`, el checkout completo (formulario, validación
nativa del navegador, envío al backend, recálculo del total, reserva de
stock) funciona hasta el punto exacto donde el backend intenta crear el
PaymentIntent real — ahí falla con `500` (mostrado con un mensaje claro
en pantalla, sin romper la app), y el pedido queda "pendiente" con su
stock reservado, exactamente como se diseñó en la Fase 5 (se
autorrepara solo en 15 minutos). Cuando haya claves reales de Stripe, el
mismo código sin ningún cambio debería completar el pago de verdad.

### Rutas protegidas del lado del cliente son solo UX, no seguridad

`ProtegidoAdmin` redirige a `/iniciar-sesion` si quien visita `/admin/*`
no es administrador — pero esto se ejecuta en el NAVEGADOR del visitante,
que es exactamente la parte del sistema que un atacante controla por
completo (podría, en teoría, borrar ese componente del código
descargado y visitar la página igual). La protección real ya existía
desde la Fase 4: `middleware.Autenticacion` + `RequerirAdmin` en el
backend, que rechazan la petición HTTP en sí, sin importar qué mostró o
dejó de mostrar el navegador. Se verificó en el navegador que un cliente
sin rol de administrador que visita `/admin/productos` directamente es
redirigido — pero la razón por la que eso es SEGURO (y no solo una
buena experiencia) es que el backend rechazaría igual la petición aunque
la redirección del frontend no existiera.

### Dos vacíos del backend descubiertos al construir la UI real

Construir la interfaz real —no solo imaginar los endpoints— sacó a la luz
dos huecos que el backend no cubría:

1. **El carrito no traía nombre/imagen/precio de sus líneas.**
   `entidades.Carrito` correctamente solo guarda `VarianteID` +
   `Cantidad` (es un borrador, no una instantánea — Fase 2), pero eso
   significa que la interfaz no tenía de dónde sacar qué mostrar. Se
   agregó `GET /api/variantes/{id}` (`aplicacion.ObtenerVarianteDetalle`)
   específicamente para esto.
2. **No existía el listado de pedidos de administración.** Estaba en el
   alcance original del proyecto ("Listado de pedidos con filtros...")
   pero nunca se construyó en las Fases 4-6 porque ninguna pantalla lo
   había necesitado todavía. Se agregó `RepositorioPedidos.Listar` (con
   la misma paginación por cursor que productos) y
   `CambiarEstadoPedido`, con una restricción de seguridad importante:
   un admin NUNCA puede marcar un pedido como "pagado" o "reembolsado" a
   mano desde el panel — esos dos estados son exclusivos del webhook de
   Stripe (ver docs/PAGOS.md). Se verificó intentándolo directamente
   contra el caso de uso: rechazado con el mismo error de transición
   inválida que cualquier otro salto ilegal de estados.

En ambos casos, el patrón se repite: el backend "parecía completo" porque
compilaba y pasaba sus pruebas, pero solo construir la pantalla real que
lo consume reveló qué le faltaba.

### `erasableSyntaxOnly` de TypeScript: por qué una sintaxis común de TS no compiló

El constructor `constructor(public status: number, mensaje: string)`
—una forma muy común de declarar y asignar una propiedad de clase en un
solo paso— falló al compilar con
`This syntax is not allowed when 'erasableSyntaxOnly' is enabled`. Esa
opción del compilador (activada por defecto en el proyecto desde la
Fase 1) exige que todo lo que sea EXCLUSIVO de TypeScript se pueda
"borrar" sin dejar rastro para obtener JavaScript válido — un chequeo
pensado para proyectos que compilan TypeScript quitando solo los tipos,
sin una pasada de transformación real. Los parámetros de constructor con
modificador de visibilidad (`public`/`private`) no cumplen eso: generan
código de verdad (`this.status = status`), no solo anotaciones de tipo.
Se resolvió declarando el campo aparte y asignándolo a mano en el cuerpo
del constructor — una línea más, pero "erasable" de verdad.

## Fase 8

### `net/smtp`: mandar correo sin ninguna librería externa

Mandar un correo simple por SMTP no necesita ningún paquete de terceros:
`net/smtp.SendMail` (librería estándar) hace la conexión, el saludo del
protocolo, y el envío. Lo único que hay que construir a mano es el propio
mensaje (`construirMensaje` en `infraestructura/notificaciones/correo.go`):
unas pocas cabeceras (`From`, `To`, `Subject`, `Content-Type`), una línea
en blanco, y el cuerpo — el formato exacto que define RFC 5322, sin
ninguna magia. Para Mailpit (sin usuario ni contraseña) ni siquiera hace
falta el parámetro de autenticación de `SendMail`.

### `html/template` vs. concatenar strings: por qué importa incluso en un correo

El cuerpo del correo se genera con `html/template`, no con
`fmt.Sprintf` ni con `text/template`. La diferencia es el escape
automático: `html/template` sabe que está generando HTML, y por eso
convierte cualquier `<`, `>`, `&` o `"` que aparezca en los DATOS (no en
la plantilla en sí) a su forma segura (`&lt;`, `&gt;`, etc.) antes de
insertarlos. Sin eso, un campo controlado por el usuario —el nombre de un
producto, una línea de dirección— que contuviera código HTML terminaría
EJECUTÁNDOSE en el cliente de correo de quien lo reciba, en vez de
mostrarse como texto. Es la misma clase de vulnerabilidad que un XSS en
una página web (Fase 7 no tiene este problema porque React ya escapa por
defecto); aquí el "navegador" es el programa de correo del destinatario.
`text/template` no habría dado ninguna protección — solo sustituye
valores, sin saber que el resultado es HTML.

### RFC 5322: las cabeceras de un correo son ASCII, el cuerpo no tiene por qué serlo

Se explica el bug real completo en `docs/PAGOS.md`, la idea corta: un
correo tiene dos partes con reglas distintas. Las CABECERAS (`Subject`,
`From`, `To`) son texto ASCII puro por definición del protocolo — un
acento ahí requiere el formato "encoded-word"
(`mime.QEncoding.Encode`, librería estándar). El CUERPO, en cambio, declara
su propia codificación con `Content-Type: text/html; charset=UTF-8`, y
ahí sí puede llevar acentos y eñes tal cual. Confundir las dos reglas
—que es fácil, porque "es todo texto" a primera vista— es exactamente lo
que causó el bug: el cuerpo (con su `Content-Type` declarado) siempre se
vio bien; solo el asunto, sin la codificación correcta, salía mal.

### Verificar contra Mailpit de verdad, no contra un doble de prueba

A diferencia del puerto `PasarelaPago` (Fase 2), donde vale la pena
verificar con un doble de prueba para no depender de Stripe real, aquí se
verificó contra un Mailpit REAL corriendo en Docker: se disparó un
webhook real, se esperó a que el correo llegara, y se consultó la propia
API de Mailpit para comprobar destinatario/asunto/cuerpo. La diferencia
con Stripe: Mailpit es parte de la infraestructura de DESARROLLO de este
proyecto (corre en local, gratis, sin cuenta), no un servicio externo de
terceros — no hay ninguna razón para simularlo cuando probarlo de verdad
es igual de rápido y más convincente.

### Por qué `Producto` es la raíz del agregado y `Variante` no tiene repositorio propio

En DDD (Domain-Driven Design) un "agregado" es un grupo de entidades que
siempre se modifican juntas y deben mantenerse consistentes entre sí. Aquí,
`Producto` y sus `Variante` son un agregado: no tiene sentido guardar una
`Variante` sin que exista su `Producto`, ni modificar una variante sin
pasar por las reglas del producto al que pertenece. Por eso solo existe
`RepositorioProductos` (no un `RepositorioVariantes` aparte) — se guarda y
se lee el producto completo con todas sus variantes como una unidad. La
única excepción es `ObtenerVariantePorID`, pensada específicamente para el
checkout (Fase 5), que necesita una variante concreta sin cargar todo el
producto.

## Fase 9

### La pirámide de pruebas no es sobre cantidad, es sobre qué puede detectar cada nivel

Es tentador pensar "más pruebas siempre es mejor" y escribir E2E para
todo, porque son las que más se parecen a usar la app de verdad. El
problema es que una prueba E2E que falla no te dice QUÉ se rompió, solo
que "algo en el camino completo ya no funciona" — y corregirla cuesta
minutos (levantar todo, esperar al navegador) en vez de milisegundos.
Una prueba unitaria de `maquina_estados_test.go` que falla te señala
exactamente qué transición dejó de comportarse como se esperaba, en el
tiempo que tarda en compilar. Por eso la base de la pirámide (84 pruebas
unitarias del backend) es donde vive la mayor parte del esfuerzo: no
porque las de arriba importen menos, sino porque cada nivel superior
debería existir solo para probar lo que el nivel de abajo, por diseño,
no puede ver — sobre todo que las piezas EN CONJUNTO (router real,
Postgres real, un navegador real) siguen encajando.

### Escribir la tabla de transiciones dos veces, a propósito

`maquina_estados_test.go` construye su propia tabla de "qué transición es
válida" en el archivo de test, en vez de importar la tabla real del
dominio y solo comprobar "¿el código hace lo que dice la tabla?". Esa
segunda forma parece más simple pero no prueba nada: si alguien cambia
sin querer una regla de negocio en la tabla real, el test seguiría
pasando porque compara el código contra sí mismo. Con dos tablas
independientes, un cambio accidental en una rompe la otra — es más
trabajo escribir la prueba, pero es la única forma en que de verdad
verifica la REGLA, no la implementación.

### Un doble de prueba solo vale lo que se parece al original

`repoInventarioFalso` (el doble en memoria de `RepositorioInventario`)
reimplementa la misma regla de "dos bolsas" (disponible/reservado) y el
mismo comportamiento "todo o nada" al aplicar varios movimientos a la vez
que tiene el adaptador real de Postgres. La tentación fácil habría sido
un mapa simple `map[VarianteID]int` con solo una resta — pero eso
solo probaría el camino feliz, nunca las reglas que de verdad importan
(qué pasa si una de varias reservas no tiene stock suficiente). La
lección: un doble de prueba mal hecho no es "más simple", es una prueba
que miente sobre lo que verifica.

### `internal/api/composicion`: separar "cómo se cablea todo" de "cómo arranca el proceso"

Hasta la Fase 8, la función que armaba el router HTTP completo vivía sin
exportar dentro de `cmd/api/main.go` — funcionaba porque nada más
necesitaba usarla. En cuanto hizo falta una prueba de integración real
(HTTP + Postgres reales a la vez), esa decisión se volvió un problema: un
test no puede importar el paquete `main` de otro programa. La solución no
fue "hacer pública la función dentro de main" (main sigue sin ser
importable), sino moverla a su propio paquete
(`internal/api/composicion`) con una struct `Dependencias` explícita —
`cmd/api/main.go` pasa a ser solo el punto de entrada que llama a ese
paquete con la configuración real, y las pruebas lo llaman con los mismos
repositorios de Postgres real pero un doble de Stripe/SMTP. Separar
"cómo se arma la aplicación" de "cómo arranca el proceso" es lo que hizo
posible reutilizar EXACTAMENTE el mismo cableado en ambos lugares.

### Reusar los casos de uso reales para generar datos de prueba, en vez de SQL a mano

`backend/cmd/e2eseed` necesita un pedido en estado "pagado" para que la
prueba E2E del panel de administración tenga algo que probar, sin
depender de una cuenta de Stripe real. La opción más rápida habría sido
un `INSERT` directo a la tabla `pedidos` con `estado='pagado'` — pero eso
arriesga que los datos de prueba queden en un estado que la aplicación
real nunca produciría (¿se registró también el movimiento de inventario
correspondiente? ¿el pago asociado?). En vez de eso, `e2eseed` llama a
`aplicacion.IniciarCheckout` y `aplicacion.ProcesarWebhookPago` — los
MISMOS casos de uso que usa el servidor en producción — sustituyendo solo
la pasarela de pago por un doble. El pedido resultante es indistinguible
en Postgres de uno pagado de verdad, porque pasó por la misma lógica de
negocio real; la única diferencia es que nadie llamó a Stripe por la red.

### `go test -race` necesita un compilador de C, y por qué

El detector de carreras de Go no está escrito en Go puro: usa una
librería de tiempo de ejecución (parte de ThreadSanitizer) que sí está
en C, así que activar `-race` obliga a compilar con CGO habilitado
(`CGO_ENABLED=1`), y CGO necesita un compilador de C de verdad instalado
en la máquina. En Linux o macOS casi siempre ya hay uno (gcc/clang);
en Windows, no viene por defecto — hubo que instalar GCC (WinLibs) para
poder correr `-race` en este proyecto, algo que quedó pendiente desde la
Fase 3 hasta resolverse aquí, en la fase de cierre.

## Corrección post-Fase 9

### Un `useState` dentro de un hook personalizado no es "estado global", aunque se sienta así

`useCarrito()` guardaba el ID del carrito con `useState(() => obtenerCarritoId())` — funcionaba bien mientras el ID casi nunca cambiaba a mitad de sesión. En cuanto hizo falta que TODOS los componentes que llaman a `useCarrito()` se enteraran de un cambio (limpiar el carrito al iniciar sesión), ese diseño se rompió: cada componente que llama a un hook con `useState` adentro obtiene su PROPIA copia de ese estado, no una compartida. `<Layout>`, que nunca se desmonta, seguía con el ID viejo en memoria aunque `localStorage` ya lo hubiera borrado — porque `useState` solo lee su valor inicial la primera vez que el componente se monta, nunca después. La regla general: si dos instancias del mismo hook, en dos componentes distintos, alguna vez necesitan "enterarse" de un cambio que hizo la otra, ese estado no puede vivir en un `useState` local — necesita un Context (u otro mecanismo de estado compartido) desde el principio, no como un parche después.

### Por qué el orden de los providers en `main.tsx` no es arbitrario

`CarritoIdProvider` se montó por FUERA de `AuthProvider` (no al revés) porque `AuthProvider` necesita llamar a `useCarritoIdContext()` para limpiar el carrito al iniciar/cerrar sesión — y un componente solo puede usar el Context de un Provider que sea su ANCESTRO en el árbol, nunca al revés ni entre hermanos. La regla práctica para ordenar providers anidados: el que otros van a consumir va más afuera; el que consume va más adentro.

### Una regla de negocio revertida no es un "bug que siempre estuvo ahí"

Permitir comprar como invitado fue una decisión real de la Fase 0, implementada correctamente y probada a fondo en su momento (Fase 5, Fase 9). Que después se decidiera lo contrario no la convierte en un error retroactivo del código — es un cambio de requisito, y se trató como tal: se preguntó primero (¿de verdad se quiere exigir cuenta para TODO, o solo para pagar?; ¿vaciar el carrito al iniciar sesión, o fusionarlo?) en vez de asumir que "no dejar comprar como invitado" y "vaciar el carrito" eran obviamente lo que se quería decir.
