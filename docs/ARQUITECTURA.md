# Arquitectura

Este proyecto usa **arquitectura hexagonal** (también llamada "puertos y
adaptadores") en el backend. Este documento explica qué significa eso en la
práctica, con las carpetas reales de este repo.

## La idea central

El **dominio** (las reglas de negocio: qué es un pedido, qué transiciones de
estado son válidas, cómo se calcula un total) no debe saber nada sobre:

- que la base de datos es Postgres,
- que la pasarela de pago es Stripe,
- que la API se expone por HTTP,
- que las contraseñas se verifican con bcrypt.

Esos son **detalles de infraestructura**, y los detalles cambian más seguido
que las reglas de negocio. Si el dominio depende de Postgres, cambiar a otra
base de datos (o simplemente escribir un test) obliga a tocar las reglas de
negocio. Si el dominio solo depende de una **interfaz** que el propio
dominio define ("necesito algo que guarde un Pedido"), la implementación
concreta (Postgres, un mapa en memoria para tests, lo que sea) se puede
cambiar sin tocar una sola línea de las reglas de negocio.

A esa interfaz que el dominio define y que la infraestructura implementa se
le llama **puerto**. La implementación concreta se le llama **adaptador**.

## Las capas de este proyecto

```
backend/internal/
├── dominio/           # el núcleo. Solo librería estándar de Go.
│   ├── entidades/      # structs: Producto, Pedido, Usuario...
│   ├── puertos/         # interfaces: RepositorioPedidos, PasarelaPago...
│   └── errores.go       # errores de negocio (ErrStockInsuficiente, etc.)
│
├── aplicacion/         # casos de uso: orquestan el dominio.
│                        # Ej.: "IniciarCheckout" usa el puerto de
│                        # repositorio y el puerto de pasarela de pago,
│                        # pero no sabe qué hay detrás de esos puertos.
│
├── infraestructura/    # los adaptadores: implementaciones concretas
│   │                    # de los puertos.
│   ├── postgres/        # implementa los puertos de repositorio con pgx
│   ├── seguridad/        # bcrypt, JWT
│   └── pagos/            # implementa el puerto PasarelaPago con Stripe
│
└── api/                # el adaptador de entrada: HTTP.
    ├── handlers/         # traduce peticiones HTTP a llamadas a casos de uso
    ├── middleware/        # CORS, autenticación, logging
    └── dto/                # structs para (de)serializar JSON
```

**Regla de dependencia:** las flechas de importación solo pueden apuntar
hacia adentro.

```
   api/handlers  ──▶  aplicacion  ──▶  dominio
                          ▲
infraestructura/postgres ─┘
infraestructura/pagos ────┘
```

`dominio` no importa nada del proyecto. `aplicacion` importa `dominio`.
`infraestructura` importa `dominio` (para implementar sus puertos) pero
`dominio` jamás importa `infraestructura`. `api` importa `aplicacion` para
ejecutar casos de uso.

## Por qué esto importa para este proyecto en concreto

El ejemplo más claro es el puerto `PasarelaPago` (lo construimos en la
Fase 2, lo implementamos con Stripe en la Fase 5). El caso de uso
"completar una compra" solo conoce una interfaz con un método como
`CrearIntentoDePago(monto int) (IntentoPago, error)`. Eso permite:

1. **Testear todo el flujo de checkout sin llamar nunca a Stripe de
   verdad** — en los tests, le pasamos al caso de uso una implementación
   falsa del puerto que devuelve una respuesta fija al instante. Sin red,
   sin claves de API, sin cuenta de Stripe, sin lentitud.
2. **Aislar el riesgo:** si algún día cambiamos de pasarela, se escribe un
   adaptador nuevo (`infraestructura/pagos/mercadopago`, por ejemplo) que
   implemente el mismo puerto, y el dominio y los casos de uso no se tocan.

## Cuándo esta regla se puede romper (y cuándo no)

La regla dura del proyecto es: **el dominio no importa nada fuera de la
librería estándar de Go.** Si en algún momento propongo romperla, me
detengo y te explico por qué antes de escribir el código — no debería
pasar salvo un caso muy justificado.

## Nota sobre `infraestructura/config`

El árbol de carpetas original listaba `infraestructura/{postgres,
seguridad, pagos}`. Añadí `infraestructura/config/` (Fase 1) porque leer
variables de entorno es exactamente el tipo de detalle que vive en
infraestructura: es "cómo se configura el proceso al arrancar", no una
regla de negocio, y no encajaba en ninguna de las tres subcarpetas
existentes. No es una desviación de la regla dura, es una carpeta más
dentro de infraestructura.
