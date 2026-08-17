package entidades

import (
	"fmt"

	"ecommerce/backend/internal/dominio"
)

// transicionesValidas es la ÚNICA fuente de verdad sobre qué cambios de
// estado de un pedido están permitidos. Mapea cada estado al conjunto de
// estados a los que se puede pasar DIRECTAMENTE desde ahí.
//
//	pendiente ──pago exitoso──▶ pagado ──admin──▶ preparando ──admin──▶ enviado ──admin──▶ entregado
//	    │                          │                   │                   │                   │
//	    └──reserva vencida──▶ cancelado            └──────────────────reembolso──────────────────┘
//	                          (terminal)                                                     (terminal)
//
// Reglas de negocio codificadas en esta tabla:
//   - Un pedido solo puede cancelarse ANTES de pagar (pendiente→cancelado).
//     Una vez que hay dinero de por medio, deshacer la compra es un
//     reembolso, no una cancelación — son operaciones distintas con
//     distintas implicaciones contables y distinto flujo con Stripe.
//   - Un pedido puede reembolsarse desde CUALQUIER estado posterior al
//     pago (pagado, preparando, enviado, o incluso ya entregado — las
//     devoluciones después de la entrega son normales en un e-commerce).
//   - "cancelado" y "reembolsado" son estados TERMINALES: no tienen
//     transiciones de salida. Un pedido cancelado o reembolsado no vuelve
//     a cambiar de estado nunca.
//   - No existe transición directa de "pendiente" a "preparando",
//     "enviado" o "entregado": es IMPOSIBLE saltarse el paso de pago.
var transicionesValidas = map[EstadoPedido][]EstadoPedido{
	PedidoPendiente:   {PedidoPagado, PedidoCancelado},
	PedidoPagado:      {PedidoPreparando, PedidoReembolsado},
	PedidoPreparando:  {PedidoEnviado, PedidoReembolsado},
	PedidoEnviado:     {PedidoEntregado, PedidoReembolsado},
	PedidoEntregado:   {PedidoReembolsado},
	PedidoCancelado:   {},
	PedidoReembolsado: {},
}

// ErrorTransicionEstado se devuelve cuando se intenta un cambio de estado
// no permitido. Guarda el estado de origen y el de destino para que quien
// reciba el error pueda mostrar un mensaje útil ("no se puede marcar como
// enviado un pedido que sigue pendiente de pago").
//
// Implementa Unwrap() para poder comprobar la categoría del error con
// errors.Is(err, dominio.ErrTransicionInvalida), sin perder el detalle de
// qué transición exacta falló (que se recupera con errors.As si hace
// falta).
type ErrorTransicionEstado struct {
	Desde EstadoPedido
	Hacia EstadoPedido
}

func (e *ErrorTransicionEstado) Error() string {
	return fmt.Sprintf("no se puede pasar de %q a %q", e.Desde, e.Hacia)
}

func (e *ErrorTransicionEstado) Unwrap() error {
	return dominio.ErrTransicionInvalida
}

// PuedeCambiarA indica si la transición sería válida, SIN ejecutarla. Sirve,
// por ejemplo, para que el panel de administración (Fase 7) decida qué
// botones de cambio de estado mostrarle al admin, sin intentar el cambio
// primero y tener que deshacerlo si falla.
func (p Pedido) PuedeCambiarA(nuevo EstadoPedido) bool {
	for _, permitido := range transicionesValidas[p.Estado] {
		if permitido == nuevo {
			return true
		}
	}
	return false
}

// CambiarEstado mueve el pedido a "nuevo" si la transición es válida desde
// su estado actual. Si no lo es, el pedido NO se modifica y se devuelve un
// *ErrorTransicionEstado.
//
// Al salir de "pendiente" hacia cualquier otro estado, se limpia
// ReservaExpiraEn: la reserva de stock solo tiene sentido mientras el
// pedido sigue pendiente de pago.
func (p *Pedido) CambiarEstado(nuevo EstadoPedido) error {
	if !p.PuedeCambiarA(nuevo) {
		return &ErrorTransicionEstado{Desde: p.Estado, Hacia: nuevo}
	}

	p.Estado = nuevo
	if nuevo != PedidoPendiente {
		p.ReservaExpiraEn = nil
	}
	return nil
}
