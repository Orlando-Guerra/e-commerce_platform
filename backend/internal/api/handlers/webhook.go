package handlers

import (
	"errors"
	"io"
	"log"
	"net/http"

	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio"
)

// WebhookHandler atiende los webhooks de la pasarela de pago.
type WebhookHandler struct {
	CasoProcesar aplicacion.ProcesarWebhookPago
}

// Stripe atiende POST /api/webhooks/stripe.
//
// A propósito NO usa decodificarJSON como el resto de handlers: la
// verificación de firma (dentro de CasoProcesar) necesita los BYTES
// exactos, sin tocar, tal como Stripe los firmó — decodificar el JSON
// primero y volver a serializarlo después podría cambiar espacios o el
// orden de las claves, y eso invalidaría la firma.
//
// Los códigos de respuesta le dicen a Stripe qué hacer con esta entrega:
// Stripe reintenta automáticamente (con backoff, durante varios días)
// cualquier entrega que NO reciba un 2xx. Eso es justo lo que conviene
// ante un fallo transitorio propio (la base de datos estuvo caída un
// instante) — pero NO tiene sentido pedir un reintento de algo que jamás
// va a cambiar de resultado, como una firma inválida.
func (h WebhookHandler) Stripe(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	firma := r.Header.Get("Stripe-Signature")
	err = h.CasoProcesar.Ejecutar(r.Context(), payload, firma)

	switch {
	case err == nil:
		// Procesado con éxito, o ya se había procesado antes
		// (idempotencia) — en los dos casos, 200 significa "recibido, no
		// hace falta reintentar".
		w.WriteHeader(http.StatusOK)

	case errors.Is(err, dominio.ErrFirmaWebhookInvalida):
		// Reintentar jamás va a hacer válida una firma inválida: puede
		// ser un error de configuración (secreto equivocado) o un
		// intento de colar un webhook falso. 400 le dice a Stripe que no
		// reintente esta entrega.
		log.Printf("webhook con firma inválida: %v", err)
		w.WriteHeader(http.StatusBadRequest)

	case errors.Is(err, dominio.ErrTransicionInvalida):
		// Caso límite real: el pago se confirmó después de que la
		// reserva del pedido ya había vencido y se canceló (el job de
		// liberación de reservas llegó primero). Reintentar tampoco
		// arregla esto — el pedido no va a "descancelarse" solo. Se
		// acepta la entrega (200) para que Stripe deje de reintentar,
		// pero se deja un rastro claro en el log: en un negocio real,
		// esta situación normalmente termina en un reembolso manual.
		log.Printf("ALERTA: pago confirmado para un pedido que ya no admite ese cambio de estado: %v", err)
		w.WriteHeader(http.StatusOK)

	default:
		// Fallo inesperado (ej. la base de datos no respondió). 500 le
		// pide a Stripe que reintente más tarde — para entonces, el
		// problema transitorio puede haberse resuelto solo.
		log.Printf("error procesando webhook: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
	}
}
