package pagos

import (
	"context"
	"encoding/json"
	"fmt"

	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// Simulada implementa puertos.PasarelaPago sin llamar a Stripe. Existe
// para poder probar el flujo COMPLETO de compra (carrito → checkout →
// "pago" → confirmación → correo) en desarrollo, antes de tener una
// cuenta real de Stripe configurada — ver composicion.ConstruirRouter,
// que es el ÚNICO lugar que decide si se usa.
//
// A diferencia de Stripe real, aquí no hay ningún webhook que llegue
// desde fuera: el propio handler de checkout (api/handlers/checkout.go)
// construye el "webhook" con ConstruirPayloadSimulado y lo procesa él
// mismo, en el mismo instante — así que VerificarWebhook no verifica
// ninguna firma real, porque no hay nada externo de lo que desconfiar.
//
// Importante: esto NUNCA marca un pedido como pagado directamente desde
// el checkout (eso seguiría rompiendo la regla de docs/PAGOS.md, regla
// 2). Lo que hace es sintetizar el EVENTO, y ese evento sigue pasando
// por el mismo aplicacion.ProcesarWebhookPago que procesaría un webhook
// real — la única diferencia es quién lo dispara.
type Simulada struct{}

type payloadSimulado struct {
	ReferenciaProveedor string `json:"referencia_proveedor"`
}

func (Simulada) CrearIntentoDePago(ctx context.Context, monto entidades.Centavos, pedidoID entidades.PedidoID) (puertos.IntentoPago, error) {
	referencia := "pi_simulado_" + string(pedidoID)
	return puertos.IntentoPago{
		ReferenciaProveedor: referencia,
		// El prefijo "simulado_" es lo que el frontend usa para saber que
		// no hace falta mostrar el formulario de tarjeta de Stripe Elements
		// — ver hooks/useCheckout.ts y paginas/CheckoutPage.tsx.
		ClienteSecreto: "simulado_" + referencia,
	}, nil
}

func (Simulada) Reembolsar(ctx context.Context, referenciaProveedor string) error {
	return nil
}

func (Simulada) VerificarWebhook(payload []byte, firmaCabecera string) (puertos.EventoPago, error) {
	var datos payloadSimulado
	if err := json.Unmarshal(payload, &datos); err != nil {
		return puertos.EventoPago{}, fmt.Errorf("pago simulado: payload inválido: %w", err)
	}
	return puertos.EventoPago{
		ID:                  "evt_simulado_" + datos.ReferenciaProveedor,
		Tipo:                puertos.EventoPagoExitoso,
		ReferenciaProveedor: datos.ReferenciaProveedor,
	}, nil
}

// ConstruirPayloadSimulado arma el "webhook" (un JSON mínimo, no un
// evento real de Stripe) que representa "este intento de pago se
// completó". Vive aquí, junto al resto del adaptador simulado, para que
// el handler HTTP no necesite conocer el formato interno que
// VerificarWebhook espera.
func ConstruirPayloadSimulado(referenciaProveedor string) []byte {
	datos, _ := json.Marshal(payloadSimulado{ReferenciaProveedor: referenciaProveedor})
	return datos
}

var _ puertos.PasarelaPago = Simulada{}
