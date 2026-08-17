# Pagos — seguridad y flujo completo

Este documento es el más importante del proyecto (regla de trabajo #9). Se
actualiza en cada fase que toque pagos: Fase 5 (creación del intento de
pago), Fase 6 (webhooks — la fuente de verdad de si se pagó de verdad) y
Fase 8 (notificaciones disparadas desde el webhook).

## Las reglas, sin excepción

### 1. Nunca confiar en el precio que manda el cliente

El frontend (Fase 7) va a mandar al backend, para agregar algo al
carrito, solo un ID de variante y una cantidad — **nunca un precio**. De
hecho, a nivel de API esto no es solo una convención: los DTOs de
petición (`dto.AgregarItemRequest`, `dto.IniciarCheckoutRequest`) ni
siquiera TIENEN un campo de precio. No es que el backend "ignore" un
precio que llegara del cliente — es que no hay ningún lugar en la
petición HTTP donde ponerlo.

El precio real de cada línea del pedido se lee de la base de datos en el
momento del checkout (`IniciarCheckout`, Fase 5,
`backend/internal/aplicacion/checkout.go`), y el total se calcula siempre
con `Pedido.CalcularTotal()` a partir de esos precios ya leídos —
nunca a partir de un total que alguien más calculó.

**Qué ataque previene esto:** sin esta regla, alguien con las herramientas
de desarrollador de su navegador podría interceptar la petición de
checkout y cambiar, por ejemplo, "1999" (19.99 dólares) por "1" (1
centavo) antes de que salga hacia el servidor. Si el servidor confiara en
ese número, cualquiera podría comprar cualquier cosa por prácticamente
nada. El precio del cliente en un formulario web es **una sugerencia para
la interfaz, nunca un dato de confianza** — el servidor es la única
fuente de verdad de cuánto cuesta algo, porque es el único que el
atacante no controla.

Verificado en la Fase 5: se envió una petición HTTP real con un campo
`precio_centavos` inventado en el cuerpo — el servidor simplemente lo
ignoró (el campo ni se deserializa) y el precio guardado siguió siendo el
real de la base de datos.

### 2. Nunca marcar un pedido como pagado desde el frontend

**Implementado desde la Fase 6.** Cuando Stripe redirige al navegador de
vuelta a la tienda después de un pago (o cuando
`stripe.confirmPayment()` en el frontend devuelve éxito), eso **no** es
la señal que el backend usa para marcar el pedido como pagado.

**Por qué la página de "pago exitoso" no sirve como confirmación:** el
navegador del cliente no es de confianza. Un cliente podría, en teoría,
navegar directamente a la URL de "gracias por tu compra" sin haber pagado
nunca, o la conexión podría cortarse justo después de que Stripe procesó
el pago pero antes de que el navegador reciba la respuesta (el pago sí se
hizo, pero el cliente nunca lo sabría, ni el backend). Confirmar un pago
basándose en lo que dice el navegador es exactamente el mismo error que
confiar en el precio del navegador: es una fuente de información que el
cliente controla y que puede fallar o mentir, sea a propósito o por un
error de red.

La única fuente de verdad de si Stripe cobró de verdad es el **webhook**:
una notificación que Stripe manda directamente al servidor (no al
navegador del cliente) cuando el estado de un pago cambia. El pedido pasa
de "pendiente" a "pagado" únicamente cuando llega y se verifica ese
webhook (`aplicacion.ProcesarWebhookPago`, Fase 6) — nunca antes. La
página de confirmación que verá el cliente (Fase 7) va a *consultar* el
estado real del pedido al backend (`GET /api/pedidos/{id}`), no a asumir
que pagó porque Stripe lo redirigió ahí.

### 3. Siempre verificar la firma del webhook

**Implementado desde la Fase 6.** El endpoint que recibe los webhooks de
Stripe (`POST /api/webhooks/stripe`) es una URL pública — Stripe necesita
poder llamarla desde fuera, así que no puede protegerse con un login o un
JWT como el resto de la API. Sin verificar que la petición viene
realmente de Stripe, cualquiera en internet podría mandar un POST falso a
esa URL diciendo "el pedido X se pagó" — y si el servidor lo creyera sin
más, eso sería indistinguible de fabricar pedidos pagados gratis.

Stripe firma cada webhook con una clave secreta compartida
(`STRIPE_WEBHOOK_SECRET`) que solo el servidor y Stripe conocen. La
cabecera `Stripe-Signature` trae una firma HMAC calculada sobre el cuerpo
exacto de la petición; `infraestructura/pagos/stripe.go`
(`Stripe.VerificarWebhook`) usa el SDK oficial
(`webhook.ConstructEventWithOptions`) para recalcular esa firma y
compararla. Si no coinciden, la petición se rechaza (`dominio.ErrFirmaWebhookInvalida`,
`400 Bad Request`) **antes** de interpretar una sola línea del contenido
— el payload nunca se decodifica con la firma sin verificar primero,
porque un payload sin firma válida no es de fiar en absoluto, ni siquiera
para leerlo.

Verificado en la Fase 6 con dos pruebas reales: un payload firmado
correctamente y luego manipulado después de firmarlo (se rechaza), y una
petición sin la cabecera `Stripe-Signature` en absoluto (también se
rechaza) — probado tanto a nivel de caso de uso como con peticiones HTTP
reales contra el servidor corriendo.

## Idempotencia: por qué el mismo webhook puede llegar más de una vez

Stripe no garantiza "exactamente una entrega" de cada webhook — garantiza
"al menos una". Si el servidor tarda en responder, si la respuesta se
pierde en la red, o simplemente por cómo funciona su sistema de
reintentos, Stripe puede mandar **el mismo evento más de una vez**, con
el mismo ID de evento cada vez.

**Qué pasaría sin idempotencia:** cada vez que llegara el webhook
`payment_intent.succeeded` de un mismo pago, el pedido pasaría a
"pagado" otra vez (fallaría la segunda vez, porque "pagado → pagado" no
es una transición válida de la máquina de estados — ver Fase 2), y peor
aún, el stock se descontaría **otra vez** con un nuevo movimiento de
`salida_por_venta` por cada entrega repetida. Con solo dos entregas del
mismo evento, ya se estaría contando una venta que ocurrió una sola vez
como si fueran dos — cobrando bien pero enviando mercancía de más, o
directamente dejando el contador de stock en un estado imposible
(negativo, cosa que la base de datos ni siquiera permite: hay un `CHECK`
que lo impide, así que sin idempotencia el sistema terminaría lanzando
errores en vez de solo contar mal).

**La solución** (`eventos_webhook`, migración 000009, y
`RepositorioEventosWebhook.RegistrarSiEsNuevo`): cada evento procesado
deja una fila con su ID. Antes de aplicar ningún efecto de negocio,
`ProcesarWebhookPago` intenta registrar el evento; si ya existía (la
restricción `UNIQUE` de Postgres lo impide, `INSERT ... ON CONFLICT DO
NOTHING`), simplemente no hace nada más — ni vuelve a marcar el pedido
como pagado, ni vuelve a tocar el stock. Es el mismo patrón de "verificar
y escribir en una sola operación atómica" que ya se usó para la reserva
de stock en la Fase 3, aplicado aquí a la pregunta "¿ya vi este evento?".

**Demostrado con un test real** (`TestWebhookEsIdempotente`,
`backend/internal/aplicacion/procesar_webhook_test.go`, permanente, no se
borra): dispara el mismo webhook de "pago exitoso" **cinco veces
seguidas** contra Postgres real, con el mismo evento firmado con el
mecanismo real de Stripe, y comprueba que: el pedido pasó a "pagado" una
sola vez, el stock se descontó una sola vez (no cinco), solo existe un
movimiento de inventario de tipo `salida_por_venta` para ese pedido, y la
tabla `eventos_webhook` tiene exactamente una fila para ese ID de evento.

## El correo de confirmación se dispara desde el webhook, no desde el checkout

**Implementado desde la Fase 8.** `ProcesarWebhookPago.procesarPagoExitoso`
llama a `Notificador.NotificarPedidoConfirmado` justo después de guardar
el pedido como "pagado" — nunca desde `IniciarCheckout` (Fase 5).

**Por qué esa diferencia importa:** `IniciarCheckout` se ejecuta ANTES de
que exista ninguna certeza de que el cliente vaya a pagar — en ese
momento solo se sabe que alguien empezó un checkout. Si el correo de
confirmación se mandara desde ahí, un cliente que abandona el pago (o
cuya tarjeta es rechazada) igual recibiría un correo diciendo "confirmado"
sobre algo que nunca se pagó — la misma clase de error que "marcar
pagado desde el frontend" (regla 2), aplicada a las notificaciones en vez
de al estado del pedido. El webhook es el único momento del sistema
donde de verdad se sabe que Stripe cobró — es también el único momento
correcto para avisarle al cliente que su compra se confirmó.

### Un correo que falla no debe tirar todo el webhook

`procesarPagoExitoso` guarda primero el pago, el pedido, y descuenta el
stock — y solo DESPUÉS de que todo eso quedó guardado con éxito, intenta
mandar el correo. Si el envío del correo falla (Mailpit no está
disponible, un typo en la configuración de SMTP), ese error se registra
en el log pero **no** hace que el caso de uso devuelva un error.

La razón es la idempotencia (ver más arriba): para cuando se intenta
mandar el correo, `RegistrarSiEsNuevo` ya marcó este evento como
procesado. Si se hiciera fallar el webhook completo por el correo, el
handler respondería `500` y Stripe reintentaría la entrega — pero ese
reintento se descartaría de inmediato por la idempotencia, sin volver a
intentar mandar el correo ni una sola vez más. Fallar el webhook entero
por un correo que no salió no arregla nada: solo gasta el presupuesto de
reintentos de Stripe sobre un problema que esos reintentos no pueden
resolver. Lo correcto es distinguir la severidad: un pago mal procesado
es un problema crítico que sí debe bloquear la respuesta; un correo que
no salió es una degradación que se puede diagnosticar y corregir aparte
(reenviarlo a mano, revisar el log) sin poner en duda que el pedido en sí
quedó bien procesado.

**Verificado en la Fase 8** disparando un webhook real (firmado con el
mecanismo oficial de Stripe) contra un backend conectado a Mailpit de
verdad, y confirmando en la propia API de Mailpit que el correo llegó
con el destinatario, asunto, y contenido correctos.

### Un bug real encontrado: las cabeceras de correo son ASCII, no UTF-8

Al revisar el primer correo capturado en Mailpit, el asunto se veía como
"Confirmaci�n" en vez de "Confirmación". Causa: las cabeceras de un
correo (RFC 5322) son estrictamente texto ASCII de 7 bits — escribir un
acento directamente en la cabecera `Subject` no es "casi válido", es
inválido, y cada cliente de correo lo interpreta distinto (de ahí el
símbolo roto). El cuerpo del correo (con `Content-Type: text/html;
charset=UTF-8`) sí puede llevar acentos tal cual; las cabeceras no. Se
corrigió codificando el asunto con `mime.QEncoding.Encode("UTF-8", ...)`
(librería estándar de Go) antes de escribirlo — el formato estándar
`=?UTF-8?q?...?=` que cualquier cliente de correo sabe decodificar de
vuelta a texto normal.

## Qué código HTTP devolver, y por qué importa

Stripe reintenta automáticamente (con backoff, durante varios días)
cualquier entrega de webhook que no reciba una respuesta `2xx`. Eso
significa que el código de respuesta no es un detalle cosmético: le dice
a Stripe si debe insistir o no.

| Situación | Código | ¿Por qué? |
|---|---|---|
| Procesado con éxito | `200` | Recibido, no hace falta reintentar |
| Evento ya procesado antes (idempotencia) | `200` | Ya está hecho; reintentar no cambia nada |
| Tipo de evento que no nos interesa | `200` | No hay nada que hacer con él |
| Firma inválida | `400` | Reintentar jamás la va a hacer válida |
| El pedido ya no admite ese cambio de estado (ej. se pagó justo después de que su reserva venciera y se cancelara) | `200` (con alerta en el log) | Reintentar tampoco lo arregla; en un negocio real esto se resuelve con un reembolso manual |
| Fallo interno inesperado (ej. la base de datos no respondió) | `500` | Puede ser transitorio — para el próximo reintento, ya podría estar resuelto |

Verificado en la Fase 6 contra el servidor real: firma inválida → `400`;
sin cabecera `Stripe-Signature` → `400`; firma válida sobre un evento que
referencia un pago inexistente (un caso que no debería pasar nunca en la
práctica, ya que el `Pago` siempre se crea en el checkout antes de que
Stripe pueda mandar cualquier webhook sobre él) → `500`, correctamente
tratado como fallo inesperado.

### 4. Las claves secretas viven en variables de entorno

`STRIPE_SECRET_KEY` y `STRIPE_WEBHOOK_SECRET` viven en `backend/.env`
(ver `backend/.env.example`), nunca en el código fuente ni en el
frontend. `STRIPE_SECRET_KEY` en particular NUNCA debe llegar al
navegador: con esa clave se puede cobrar, reembolsar, y ver el historial
completo de transacciones de la cuenta de Stripe. Lo único que el
frontend recibe es el `ClienteSecreto` de un PaymentIntent concreto (ver
más abajo) — un token de un solo uso, acotado a un único cobro, que no
sirve para nada más.

### 5. Los montos se guardan como enteros en centavos, nunca como float

Ya implementado desde la Fase 2 (`entidades.Centavos`, un `int64`).
**Por qué los decimales flotantes son un desastre con dinero:** un
`float64` no puede representar exactamente casi ningún número decimal
—internamente los guarda en base 2, y 0.1 en base 2 es una fracción
periódica, igual que 1/3 en base 10—, así que operaciones aparentemente
inocentes como sumar precios acumulan pequeños errores de redondeo. Con
suficientes sumas, "$10.00" puede terminar almacenado como
"9.999999999998" o "10.000000000002". En un sistema de cobros reales
eso no es un detalle estético: es dinero mal contado, y puede significar
cobrar de más, de menos, o que un total no cuadre con la suma de sus
líneas. Los enteros no tienen ese problema — sumar centavos siempre da un
resultado exacto, sin sorpresas.

## El flujo completo de Stripe, paso a paso

### Qué es un PaymentIntent

Un **PaymentIntent** es el objeto que Stripe usa para representar "la
intención de cobrar una cantidad concreta a alguien". No es un cobro en
sí mismo: es un seguimiento del proceso completo, desde que se crea hasta
que se confirma (o falla, o se cancela). Un mismo PaymentIntent puede
pasar por varios intentos de pago (si la primera tarjeta se rechaza, el
cliente puede probar otra sin que el backend tenga que crear un
PaymentIntent nuevo).

### Qué es el "client secret"

Al crear un PaymentIntent, Stripe devuelve dos cosas: un **ID**
(`pi_...`, lo que este proyecto guarda como `ReferenciaProveedor` en la
entidad `Pago`) y un **client secret** (`pi_..._secret_...`). El client
secret es una credencial de un solo uso, acotada exactamente a ESE
PaymentIntent: con él, el navegador del cliente puede completar el pago
directamente contra los servidores de Stripe, pero no puede hacer nada
más (no puede leer otros pagos, no puede cambiar el monto, no puede
cancelar otra cosa). Es seguro devolverlo al frontend —de hecho, hace
falta hacerlo, es la pieza que permite el paso siguiente— mientras que la
`STRIPE_SECRET_KEY` que lo generó jamás sale del servidor.

### El flujo completo, servidor y navegador

```
 NAVEGADOR                          BACKEND (este proyecto)              STRIPE
     │                                     │                                │
     │  1. Cliente hace clic en           │                                │
     │     "Pagar"                        │                                │
     │────────────────────────────────────▶                                │
     │        POST /api/checkout          │                                │
     │                                     │  2. Recalcula el total desde   │
     │                                     │     la base de datos, crea el  │
     │                                     │     Pedido (pendiente), reserva│
     │                                     │     el stock                   │
     │                                     │────────────────────────────────▶
     │                                     │   Crear PaymentIntent          │
     │                                     │   (monto = total recalculado)  │
     │                                     │◀────────────────────────────────
     │                                     │   PaymentIntent ID +           │
     │                                     │   client secret                │
     │◀────────────────────────────────────│                                │
     │   { pedido, cliente_secreto }       │                                │
     │                                     │                                │
     │  3. Stripe Elements (Fase 7) usa    │                                │
     │     el client secret para mostrar   │                                │
     │     el formulario de tarjeta        │                                │
     │────────────────────────────────────┼───────────────────────────────▶│
     │        stripe.confirmPayment()      │                                │
     │        (tarjeta va DIRECTO a Stripe,│                                │
     │         nunca pasa por el backend)  │                                │
     │◀────────────────────────────────────┼────────────────────────────────
     │      resultado del pago            │                                │
     │                                     │                                │
     │  4. Se redirige a la página de      │                                │
     │     confirmación                    │                                │
     │────────────────────────────────────▶│                                │
     │   GET /api/pedidos/{id}             │                                │
     │   (consulta el estado REAL,         │                                │
     │    no asume nada)                   │                                │
     │                                     │                                │
     │                                     │◀────────────────────────────────
     │                                     │   Webhook: payment_intent      │
     │                                     │   .succeeded (Fase 6)          │
     │                                     │   → AQUÍ, y solo aquí, el      │
     │                                     │     pedido pasa a "pagado"     │
```

Puntos clave de este diagrama:

- **El número de la tarjeta nunca pasa por el backend de este proyecto.**
  El navegador se lo manda directo a Stripe usando el client secret.
  Esto es importante también para la seguridad del propio proyecto: si
  los datos de tarjeta nunca tocan el servidor, el servidor nunca tiene
  que cumplir con PCI-DSS (el estándar de seguridad para quien procesa
  tarjetas) — es Stripe quien carga con esa responsabilidad.
- **El backend recalcula el total ANTES de pedirle nada a Stripe** (paso
  2) — el monto del PaymentIntent sale de la base de datos, no de lo que
  mandó el checkout.
- **El paso 4 (confirmar que se pagó) todavía no está conectado a nada
  real.** El webhook (flecha de abajo) es la Fase 6. Hasta que se
  implemente, un pedido creado en la Fase 5 se queda en "pendiente" para
  siempre (o hasta que expire su reserva) — el sistema es honesto sobre
  no confirmar pagos que no puede verificar todavía.

## Qué existe hoy (Fase 5) y qué falta (Fase 6+)

| Pieza | Estado |
|---|---|
| Recalcular el total desde la base de datos | ✅ Fase 5 |
| Reservar stock atómicamente al iniciar checkout | ✅ Fase 5 (con la base de la Fase 3) |
| Crear el PaymentIntent con el monto real | ✅ Fase 5 |
| Registrar el intento de pago (`Pago`, estado `pendiente`) | ✅ Fase 5 |
| Recibir y verificar la firma del webhook | ✅ Fase 6 |
| Marcar el pedido como `pagado` (solo desde el webhook) | ✅ Fase 6 |
| Idempotencia (Stripe reintenta webhooks) | ✅ Fase 6 |
| Manejo de pago fallido (el pedido sigue pendiente) | ✅ Fase 6 |
| Manejo de reembolso (`refund.created`) | ✅ Fase 6 |
| Liberar stock de pedidos pendientes vencidos (job en segundo plano) | ✅ Fase 6 |
| Prueba real con `stripe listen --forward-to` | ⏳ Pendiente — requiere una cuenta real de Stripe (`stripe login`), ver nota abajo |
| Correo de confirmación disparado desde el webhook | ✅ Fase 8 |

### Nota sobre `stripe listen` y cuentas reales de Stripe

La Stripe CLI ya está instalada (Fase 6). `stripe login` requiere
autenticarse de verdad contra una cuenta de Stripe (abre el navegador
para autorizar el acceso) — es un paso interactivo que solo tú puedes
hacer. Mientras tanto, este proyecto verificó TODO el flujo de webhooks
—firma, idempotencia, los tres tipos de evento, el job de liberación—
usando `webhook.GenerateTestSignedPayload` del SDK oficial de Stripe:
genera una firma HMAC real, con el mismo algoritmo que usa Stripe de
verdad, sin necesitar red ni una cuenta. Es una verificación tan
rigurosa como la firma en sí misma (la parte criptográfica es idéntica);
lo único que no se ha probado todavía es la entrega real por red desde
los servidores de Stripe.

Cuando quieras probarlo con una cuenta real:

```bash
stripe login
stripe listen --forward-to localhost:8080/api/webhooks/stripe
```

El comando `stripe listen` imprime un `whsec_...` — cópialo a
`STRIPE_WEBHOOK_SECRET` en `backend/.env` (reemplaza el placeholder
`whsec_reemplazar`). Desde otra terminal, `stripe trigger
payment_intent.succeeded` dispara un evento de prueba real.

## Modo de pago simulado (mientras no haya cuenta real de Stripe)

Pedido explícito tuyo: mientras el proyecto no tenga una cuenta de
Stripe con claves reales, poder probar el sistema COMPLETO de todas
formas — carrito, checkout, confirmación, correo, "buscar pedido" — sin
quedarse bloqueado en el paso de la tarjeta.

**Cómo se activa (solo):** `composicion.ConstruirRouter` revisa
`STRIPE_SECRET_KEY` al arrancar. Si está vacía o todavía tiene el valor
de ejemplo (`sk_test_reemplazar`), usa
`infraestructura/pagos/simulada.go` (`pagos.Simulada`) en vez del
adaptador real de Stripe, e imprime un aviso bien visible en el log:
`AVISO: sin clave real de Stripe configurada — los pagos se SIMULAN`. En
cuanto `STRIPE_SECRET_KEY` tenga una clave real, esto se apaga solo —
nadie tiene que acordarse de quitar ninguna bandera a mano.

**Qué hace, sin romper la regla #2 de este documento.** La regla de
que "nunca se marca un pedido como pagado desde el checkout, solo el
webhook lo hace" SIGUE siendo cierta con el pago simulado: lo que cambia
es quién dispara el webhook. `handlers.CheckoutHandler.Iniciar`, cuando
está en modo simulado, construye el mismo tipo de evento
("pago exitoso") que mandaría Stripe, y lo pasa por el MISMO caso de uso
`aplicacion.ProcesarWebhookPago` que procesaría un webhook real — todo
en el mismo POST /api/checkout, así que el pedido responde ya como
"pagado". Es exactamente la misma lógica de negocio (transición de
estado, descuento de stock reservado, correo de confirmación); lo único
que no pasa es una llamada de red real a Stripe.

**Cómo se ve desde el frontend.** El `cliente_secreto` que devuelve el
checkout simulado empieza con `"simulado_"` — `CheckoutPage.tsx` lo
detecta y se salta el formulario de tarjeta de Stripe Elements por
completo, llevando directo a la página de confirmación. Se muestra un
aviso claro en el formulario de datos de envío explicando que el pago
está simulado.

**Por qué es seguro que esto exista en el código de producción.** No es
una bandera que haya que recordar quitar antes de desplegar: se
autodesactiva en cuanto hay una clave real de Stripe configurada — que
es, por definición, un requisito para cobrar de verdad. Un despliegue en
producción sin `STRIPE_SECRET_KEY` real simplemente no podría cobrar
nada (ni de verdad ni simulado tendría sentido ahí), así que no hay
ningún escenario realista en el que el modo simulado se active sin que
alguien lo haya notado primero.
