// Package pagos implementa el puerto puertos.PasarelaPago con la API de
// Stripe en modo test. Es el ÚNICO paquete del proyecto que sabe que la
// pasarela de pago es Stripe — el dominio y los casos de uso (Fase 5) solo
// conocen la interfaz puertos.PasarelaPago. Ver docs/PAGOS.md para la
// explicación completa del flujo de pago y las reglas de seguridad.
package pagos

import (
	"context"
	"fmt"

	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/paymentintent"
	"github.com/stripe/stripe-go/v82/refund"
	"github.com/stripe/stripe-go/v82/webhook"

	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// Stripe implementa puertos.PasarelaPago.
type Stripe struct {
	// secretoWebhook es el secreto compartido con el que se firman los
	// webhooks (STRIPE_WEBHOOK_SECRET) — distinto de la clave secreta de
	// la API (STRIPE_SECRET_KEY). Se guarda como campo, no como variable
	// global como stripe.Key, porque solo lo necesita VerificarWebhook.
	secretoWebhook string
}

// NuevoStripe configura la clave secreta de Stripe para todo el proceso.
// El SDK oficial de Stripe usa una variable global (stripe.Key) en vez de
// un cliente por instancia en su forma más simple de uso — se configura
// una sola vez, al arrancar el servidor (ver main.go), nunca en el
// frontend ni en el repositorio (viene de STRIPE_SECRET_KEY, una variable
// de entorno).
func NuevoStripe(claveSecreta, secretoWebhook string) Stripe {
	stripe.Key = claveSecreta
	return Stripe{secretoWebhook: secretoWebhook}
}

// CrearIntentoDePago crea un PaymentIntent en Stripe por el monto exacto
// que el SERVIDOR calculó (nunca uno que mande el cliente — ver
// docs/PAGOS.md). Metadata.pedido_id conecta el PaymentIntent con nuestro
// Pedido local: cuando llegue el webhook de Stripe (Fase 6), así se sabe a
// qué pedido corresponde sin tener que confiar en nada más.
func (Stripe) CrearIntentoDePago(ctx context.Context, monto entidades.Centavos, pedidoID entidades.PedidoID) (puertos.IntentoPago, error) {
	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(int64(monto)),
		Currency: stripe.String(string(stripe.CurrencyUSD)),
		// Deja que Stripe decida, según lo configurado en el dashboard de
		// la cuenta, qué métodos de pago mostrarle al cliente (tarjeta,
		// etc.) — así el backend no tiene que enumerarlos a mano.
		AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		},
		Metadata: map[string]string{"pedido_id": string(pedidoID)},
	}
	params.Context = ctx

	pi, err := paymentintent.New(params)
	if err != nil {
		return puertos.IntentoPago{}, fmt.Errorf("stripe: crear intento de pago para el pedido %s: %w", pedidoID, err)
	}

	return puertos.IntentoPago{
		ReferenciaProveedor: pi.ID,
		ClienteSecreto:      pi.ClientSecret,
	}, nil
}

// Reembolsar emite un reembolso completo del PaymentIntent indicado
// (Fase 6, cuando se implemente el endpoint de administración para
// reembolsos).
func (Stripe) Reembolsar(ctx context.Context, referenciaProveedor string) error {
	params := &stripe.RefundParams{
		PaymentIntent: stripe.String(referenciaProveedor),
	}
	params.Context = ctx

	if _, err := refund.New(params); err != nil {
		return fmt.Errorf("stripe: reembolsar %s: %w", referenciaProveedor, err)
	}
	return nil
}

// VerificarWebhook verifica la firma del payload (regla 3 de
// docs/PAGOS.md) con el SDK oficial de Stripe, y traduce el evento a un
// entidades.EventoPago genérico. Solo se traducen los tipos de evento que
// este proyecto necesita procesar (payment_intent.succeeded,
// payment_intent.payment_failed, refund.created); cualquier otro tipo de
// evento de Stripe (hay decenas) se devuelve como EventoIgnorado — igual
// se registra su ID para idempotencia, pero el caso de uso no hace nada
// más con él.
//
// Se usa ConstructEventWithOptions con IgnoreAPIVersionMismatch: true en
// vez de ConstructEvent a secas. El SDK, por defecto, rechaza un webhook
// si su "api_version" no coincide EXACTAMENTE con la versión de API para
// la que se compiló esta versión del SDK — pero la versión de API de un
// webhook la fija la configuración de la cuenta de Stripe (o del
// endpoint) en el momento en que se creó, no el SDK. Exigir que
// coincidan haría que actualizar el SDK más adelante pudiera romper la
// verificación de webhooks ya configurados, sin ningún cambio real de
// nuestra parte. Es un riesgo aceptable aquí porque este adaptador solo
// lee un puñado de campos muy estables entre versiones (el id del evento,
// el id del PaymentIntent) — ninguno de los campos que sí cambian de
// forma entre versiones de la API de Stripe.
func (s Stripe) VerificarWebhook(payload []byte, firmaCabecera string) (puertos.EventoPago, error) {
	event, err := webhook.ConstructEventWithOptions(payload, firmaCabecera, s.secretoWebhook,
		webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true})
	if err != nil {
		// Se envuelve dominio.ErrFirmaWebhookInvalida (no solo un string
		// descriptivo) para que quien llame pueda distinguir este caso
		// con errors.Is — es justo la diferencia entre "no reintentar"
		// (400) y "reintentar más tarde" (500) en el handler HTTP (ver
		// api/handlers/webhook.go).
		return puertos.EventoPago{}, fmt.Errorf("%w: %v", dominio.ErrFirmaWebhookInvalida, err)
	}

	switch event.Type {
	case stripe.EventTypePaymentIntentSucceeded:
		referencia, _ := event.Data.Object["id"].(string)
		return puertos.EventoPago{ID: event.ID, Tipo: puertos.EventoPagoExitoso, ReferenciaProveedor: referencia}, nil

	case stripe.EventTypePaymentIntentPaymentFailed:
		referencia, _ := event.Data.Object["id"].(string)
		return puertos.EventoPago{ID: event.ID, Tipo: puertos.EventoPagoFallido, ReferenciaProveedor: referencia}, nil

	case stripe.EventTypeRefundCreated:
		// El objeto Refund trae "payment_intent" como el ID del intento
		// de pago que reembolsa (no expandido: es un string, no un
		// objeto completo, salvo que se pida explícitamente expandirlo).
		referencia, _ := event.Data.Object["payment_intent"].(string)
		return puertos.EventoPago{ID: event.ID, Tipo: puertos.EventoReembolso, ReferenciaProveedor: referencia}, nil

	default:
		return puertos.EventoPago{ID: event.ID, Tipo: puertos.EventoIgnorado}, nil
	}
}

var _ puertos.PasarelaPago = Stripe{}
