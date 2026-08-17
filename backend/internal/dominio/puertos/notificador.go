package puertos

import (
	"context"

	"ecommerce/backend/internal/dominio/entidades"
)

// Notificador envía comunicaciones al cliente. La implementación real
// (Fase 8) manda un correo a través de Mailpit en desarrollo; en los tests
// se usa un doble de prueba que solo registra qué se habría enviado, sin
// mandar nada de verdad.
type Notificador interface {
	// NotificarPedidoConfirmado se llama SIEMPRE desde el manejador del
	// webhook de pago exitoso (Fase 6/8), nunca desde el checkout — un
	// pedido no está confirmado hasta que Stripe confirma el pago. Ver
	// docs/PAGOS.md.
	NotificarPedidoConfirmado(ctx context.Context, pedido entidades.Pedido) error
}
