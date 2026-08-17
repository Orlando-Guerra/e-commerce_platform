package entidades

import "time"

// EstadoPago es el estado de un intento de cobro individual. Es una
// máquina de estados más pequeña y separada de EstadoPedido: un Pedido
// puede tener varios Pago (si el primer intento de tarjeta falla y el
// cliente reintenta con otra), pero el Pedido en sí solo pasa a "pagado"
// cuando ALGÚN Pago de esa lista llega a PagoExitoso.
type EstadoPago string

const (
	PagoPendiente   EstadoPago = "pendiente"
	PagoExitoso     EstadoPago = "exitoso"
	PagoFallido     EstadoPago = "fallido"
	PagoReembolsado EstadoPago = "reembolsado"
)

// Pago registra un intento de cobro contra la pasarela (Stripe), asociado
// a un Pedido. Se crea uno nuevo cada vez que el caso de uso "iniciar
// checkout" pide un intento de pago a través del puerto PasarelaPago
// (Fase 5); se actualiza cuando llega el webhook correspondiente
// (Fase 6) — nunca antes, porque el webhook firmado es la única fuente de
// verdad de si el pago realmente se completó (ver docs/PAGOS.md).
type Pago struct {
	ID       PagoID
	PedidoID PedidoID

	// ReferenciaProveedor es el ID que Stripe le da a este intento de pago
	// (el PaymentIntent ID). Es lo que se usa para cruzar el webhook que
	// llega de Stripe con este registro local.
	ReferenciaProveedor string

	Monto  Centavos
	Estado EstadoPago

	CreadoEn      time.Time
	ActualizadoEn time.Time
}
