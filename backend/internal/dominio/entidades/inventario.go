package entidades

import "time"

// TipoMovimientoInventario clasifica por qué cambió el stock de una
// variante.
//
// El stock de cada variante vive en DOS "bolsas", no en un solo número:
//
//   - disponible: lo que se puede vender ahora mismo (lo que se muestra en
//     el catálogo, lo que un nuevo checkout puede reservar).
//   - reservado: lo que está apartado para pedidos "pendientes" que
//     todavía no han pagado, pero cuya reserva sigue vigente.
//
// El total físico de unidades es siempre disponible + reservado. Cantidad
// (el campo del struct de abajo) es SIEMPRE un delta con signo — positivo
// suma, negativo resta — y cada tipo de movimiento decide a qué bolsa (o
// bolsas) se aplica ese delta:
//
//	entrada, ajuste     disponible += cantidad
//	reserva, liberacion disponible += cantidad   Y   reservado -= cantidad
//	salida_por_venta    reservado  += cantidad   (disponible NO se toca)
//
// Para "reserva" cantidad es negativa (ej. -2): resta 2 de disponible y,
// con el mismo "-cantidad", SUMA 2 a reservado — esas 2 unidades pasan de
// una bolsa a la otra. Para "liberacion" cantidad es positiva (ej. +2): al
// revés, suma a disponible y resta de reservado. Para "salida_por_venta"
// cantidad es negativa: solo resta de reservado, disponible no se toca,
// porque esas unidades ya se habían descontado de disponible al reservar.
//
// Esto es importante: "reserva" y "salida_por_venta" NO restan las dos de
// "disponible" — si lo hicieran, una compra pagada descontaría el doble
// (una vez al iniciar el checkout, otra vez al confirmarse el pago). Se
// explica con el código SQL que lo aplica de forma atómica, y con el
// problema de concurrencia que resuelve, en la Fase 3.
type TipoMovimientoInventario string

const (
	// MovimientoEntrada: llega mercancía nueva al almacén.
	MovimientoEntrada TipoMovimientoInventario = "entrada"
	// MovimientoAjuste: corrección manual del admin sobre lo disponible,
	// ej. tras un conteo físico.
	MovimientoAjuste TipoMovimientoInventario = "ajuste"
	// MovimientoReserva: se aparta stock al iniciar un checkout, antes de
	// que se confirme el pago. Pasa unidades de disponible a reservado.
	MovimientoReserva TipoMovimientoInventario = "reserva"
	// MovimientoLiberacion: se libera una reserva cuyo pedido nunca se
	// pagó a tiempo (o se canceló). Pasa unidades de reservado a
	// disponible, revirtiendo la reserva.
	MovimientoLiberacion TipoMovimientoInventario = "liberacion"
	// MovimientoSalidaPorVenta: el pago de una reserva se confirma y esas
	// unidades salen del inventario para siempre. Solo descuenta de
	// reservado, no de disponible.
	MovimientoSalidaPorVenta TipoMovimientoInventario = "salida_por_venta"
)

// MovimientoInventario es un registro INMUTABLE de un cambio de stock:
// nunca se edita ni se borra un movimiento ya guardado, solo se agregan
// movimientos nuevos. El historial completo de movimientos de una
// variante es la fuente de verdad de cómo llegó a su stock actual; el par
// (disponible, reservado) que mantiene la infraestructura es solo una
// cifra derivada y cacheada de ese historial, para no tener que sumarlo
// entero cada vez que hace falta saber "¿cuánto queda?".
type MovimientoInventario struct {
	ID         MovimientoID
	VarianteID VarianteID
	Tipo       TipoMovimientoInventario

	// Cantidad es la variación de stock que produjo este movimiento:
	// positiva para entradas/liberaciones, negativa para
	// reservas/salidas por venta/ajustes a la baja.
	Cantidad int

	// PedidoID referencia el pedido que originó el movimiento (reserva,
	// liberación, salida por venta). nil para entradas y ajustes
	// manuales, que no están atados a ningún pedido.
	PedidoID *PedidoID

	Motivo   string
	CreadoEn time.Time
}
