package puertos

import (
	"context"

	"ecommerce/backend/internal/dominio/entidades"
)

// IntentoPago es lo que devuelve la pasarela al crear un intento de cobro.
//
// ClienteSecreto es un token de un solo uso que el FRONTEND usa para
// completar el pago directamente con Stripe desde el navegador del
// cliente (Fase 7, con Stripe Elements) — nuestro backend lo genera al
// pedir el intento de pago, pero nunca lo guarda ni lo vuelve a usar. Se
// explica a fondo el flujo completo en la Fase 5.
type IntentoPago struct {
	ReferenciaProveedor string
	ClienteSecreto      string
}

// PasarelaPago es el puerto que aísla al dominio y a los casos de uso de
// cualquier detalle concreto de Stripe (o de cualquier otra pasarela). El
// caso de uso "completar una compra" (Fase 5) solo conoce esta interfaz.
//
// Por qué esto permite testear todo el flujo de compra sin llamar nunca a
// Stripe: en producción, esta interfaz la implementa un adaptador que sí
// llama a la API de Stripe (infraestructura/pagos, Fase 5). En los tests
// del caso de uso, se le pasa en su lugar un "doble de prueba" — un struct
// que también implementa PasarelaPago, pero que simplemente devuelve una
// respuesta fija al instante, sin red, sin claves de API, sin depender de
// que Stripe esté disponible ni de la lentitud de una llamada externa. El
// caso de uso ejecuta exactamente el mismo código en ambos casos: no sabe
// ni le importa si "quien responde" es Stripe de verdad o el doble de
// prueba. Eso es lo que hace posible probar toda la lógica de negocio del
// checkout (validar stock, recalcular el total, crear el pedido, reservar
// inventario) de forma rápida, determinista y gratuita.
type PasarelaPago interface {
	CrearIntentoDePago(ctx context.Context, monto entidades.Centavos, pedidoID entidades.PedidoID) (IntentoPago, error)
	Reembolsar(ctx context.Context, referenciaProveedor string) error

	// VerificarWebhook comprueba que payload realmente lo firmó la
	// pasarela de pago (ver docs/PAGOS.md, regla 3) y lo traduce a un
	// EventoPago genérico. Si la firma no es válida, devuelve un error —
	// nunca un EventoPago, ni siquiera parcial: un payload sin firma
	// correcta no es de fiar en absoluto, así que no se interpreta nada
	// de su contenido.
	VerificarWebhook(payload []byte, firmaCabecera string) (EventoPago, error)
}

// TipoEventoPago clasifica qué pasó con un pago, en términos que el
// dominio entiende — sin ningún vocabulario específico de Stripe.
type TipoEventoPago string

const (
	EventoPagoExitoso TipoEventoPago = "pago_exitoso"
	EventoPagoFallido TipoEventoPago = "pago_fallido"
	EventoReembolso   TipoEventoPago = "reembolso"
	// EventoIgnorado representa cualquier tipo de evento de Stripe que
	// este proyecto no necesita procesar (Stripe manda muchísimos tipos
	// de evento distintos; solo unos pocos importan aquí). Se sigue
	// devolviendo el ID del evento para poder registrarlo como "ya visto"
	// y no volver a evaluarlo si Stripe lo reenvía.
	EventoIgnorado TipoEventoPago = "ignorado"
)

// EventoPago es la traducción, ya verificada y ya normalizada, de un
// evento de la pasarela de pago — lo único que el resto del proyecto
// necesita saber, sin importarle el formato específico de Stripe.
type EventoPago struct {
	// ID es el identificador único que la pasarela le da a ESTE evento
	// (no al pago, ni al pedido) — la clave de la idempotencia (Fase 6):
	// Stripe puede mandar el mismo evento más de una vez, y este ID es
	// siempre el mismo entre reintentos del mismo evento.
	ID                  string
	Tipo                TipoEventoPago
	ReferenciaProveedor string
}
