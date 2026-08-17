package aplicacion_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// pasarelaWebhookFalsa es un doble de PasarelaPago pensado para probar
// ProcesarWebhookPago: VerificarWebhook devuelve directamente el
// EventoPago que el test le indique, sin firmar nada de verdad (la
// verificación de firma REAL ya se prueba a fondo en
// procesar_webhook_test.go, contra el adaptador real de Stripe — este
// archivo prueba la LÓGICA DE NEGOCIO posterior a la firma, no la firma
// en sí).
type pasarelaWebhookFalsa struct {
	evento puertos.EventoPago
}

func (p pasarelaWebhookFalsa) CrearIntentoDePago(ctx context.Context, monto entidades.Centavos, pedidoID entidades.PedidoID) (puertos.IntentoPago, error) {
	return puertos.IntentoPago{}, nil
}
func (p pasarelaWebhookFalsa) Reembolsar(ctx context.Context, referencia string) error { return nil }
func (p pasarelaWebhookFalsa) VerificarWebhook(payload []byte, firma string) (puertos.EventoPago, error) {
	return p.evento, nil
}

// entornoWebhook monta un pedido "pendiente" con un Pago "pendiente" ya
// asociado — el estado exacto en el que queda un checkout recién hecho,
// antes de que llegue cualquier webhook.
type entornoWebhook struct {
	pedidos    *repoPedidosFalso
	pagos      *repoPagosFalso
	inventario *repoInventarioFalso
	eventos    *repoEventosFalso
	pedido     entidades.Pedido
	referencia string
}

func nuevoEntornoWebhook(t *testing.T, stockInicial int) entornoWebhook {
	t.Helper()
	ctx := context.Background()

	e := entornoWebhook{
		pedidos:    nuevoRepoPedidosFalso(),
		pagos:      nuevoRepoPagosFalso(),
		inventario: nuevoRepoInventarioFalso(),
		eventos:    nuevoRepoEventosFalso(),
		referencia: "pi_prueba_1",
	}

	varianteID := entidades.NuevoVarianteID()
	e.inventario.establecerStock(varianteID, stockInicial)

	pedidoID := entidades.NuevoPedidoID()
	// Reservar de verdad (vía el propio repositorio) para que el estado
	// de "disponible/reservado" sea consistente con lo que produciría un
	// checkout real, no un atajo que deje el doble en un estado
	// imposible.
	if err := e.inventario.RegistrarMovimiento(ctx, &entidades.MovimientoInventario{
		ID: entidades.NuevoMovimientoID(), VarianteID: varianteID,
		Tipo: entidades.MovimientoReserva, Cantidad: -2, PedidoID: &pedidoID,
	}); err != nil {
		t.Fatal(err)
	}

	expira := time.Now().Add(15 * time.Minute)
	e.pedido = entidades.Pedido{
		ID: pedidoID, NumeroPedido: "PED-2026-TEST", Estado: entidades.PedidoPendiente,
		EmailContacto:   "cliente@example.com",
		Lineas:          []entidades.LineaPedido{{VarianteID: varianteID, NombreProducto: "Producto", Cantidad: 2, PrecioUnitario: 1000}},
		Total:           2000,
		ReservaExpiraEn: &expira,
	}
	if err := e.pedidos.Guardar(ctx, &e.pedido); err != nil {
		t.Fatal(err)
	}

	pago := entidades.Pago{
		ID: entidades.NuevoPagoID(), PedidoID: pedidoID, ReferenciaProveedor: e.referencia,
		Monto: 2000, Estado: entidades.PagoPendiente,
	}
	if err := e.pagos.Guardar(ctx, &pago); err != nil {
		t.Fatal(err)
	}

	return e
}

func (e entornoWebhook) caso(evento puertos.EventoPago) aplicacion.ProcesarWebhookPago {
	return aplicacion.ProcesarWebhookPago{
		Pasarela: pasarelaWebhookFalsa{evento: evento}, Eventos: e.eventos,
		Pagos: e.pagos, Pedidos: e.pedidos, Inventario: e.inventario,
		Notificador: notificadorFalso{},
	}
}

func TestProcesarWebhook_PagoExitoso_MarcaPedidoPagadoYDescuentaStockReservado(t *testing.T) {
	e := nuevoEntornoWebhook(t, 5) // 5 totales, 2 reservadas al preparar el entorno -> disponible=3, reservado=2
	ctx := context.Background()

	evento := puertos.EventoPago{ID: "evt-1", Tipo: puertos.EventoPagoExitoso, ReferenciaProveedor: e.referencia}
	if err := e.caso(evento).Ejecutar(ctx, nil, ""); err != nil {
		t.Fatal(err)
	}

	pedido, _ := e.pedidos.ObtenerPorID(ctx, e.pedido.ID)
	if pedido.Estado != entidades.PedidoPagado {
		t.Fatalf("estado esperado pagado, obtuve %s", pedido.Estado)
	}

	pago, _ := e.pagos.ObtenerPorReferenciaProveedor(ctx, e.referencia)
	if pago.Estado != entidades.PagoExitoso {
		t.Fatalf("estado de pago esperado exitoso, obtuve %s", pago.Estado)
	}

	varianteID := e.pedido.Lineas[0].VarianteID
	disp, _ := e.inventario.StockDisponible(ctx, varianteID)
	if disp != 3 {
		t.Fatalf("disponible no debía cambiar (ya se descontó al reservar), esperado 3, obtuve %d", disp)
	}
	s := e.inventario.stock[varianteID]
	if s.reservado != 0 {
		t.Fatalf("reservado esperado 0 (las 2 unidades ya salieron del inventario), obtuve %d", s.reservado)
	}
}

func TestProcesarWebhook_PagoFallido_PedidoSiguePendiente(t *testing.T) {
	e := nuevoEntornoWebhook(t, 5)
	ctx := context.Background()

	evento := puertos.EventoPago{ID: "evt-1", Tipo: puertos.EventoPagoFallido, ReferenciaProveedor: e.referencia}
	if err := e.caso(evento).Ejecutar(ctx, nil, ""); err != nil {
		t.Fatal(err)
	}

	pedido, _ := e.pedidos.ObtenerPorID(ctx, e.pedido.ID)
	if pedido.Estado != entidades.PedidoPendiente {
		t.Fatalf("un pago fallido NO debe cambiar el estado del pedido; esperado pendiente, obtuve %s", pedido.Estado)
	}

	pago, _ := e.pagos.ObtenerPorReferenciaProveedor(ctx, e.referencia)
	if pago.Estado != entidades.PagoFallido {
		t.Fatalf("estado de pago esperado fallido, obtuve %s", pago.Estado)
	}
}

func TestProcesarWebhook_Reembolso_CambiaPedidoYPago(t *testing.T) {
	e := nuevoEntornoWebhook(t, 5)
	ctx := context.Background()

	// Primero el pago exitoso (un reembolso solo tiene sentido después).
	if err := e.caso(puertos.EventoPago{ID: "evt-1", Tipo: puertos.EventoPagoExitoso, ReferenciaProveedor: e.referencia}).
		Ejecutar(ctx, nil, ""); err != nil {
		t.Fatal(err)
	}

	if err := e.caso(puertos.EventoPago{ID: "evt-2", Tipo: puertos.EventoReembolso, ReferenciaProveedor: e.referencia}).
		Ejecutar(ctx, nil, ""); err != nil {
		t.Fatal(err)
	}

	pedido, _ := e.pedidos.ObtenerPorID(ctx, e.pedido.ID)
	if pedido.Estado != entidades.PedidoReembolsado {
		t.Fatalf("estado esperado reembolsado, obtuve %s", pedido.Estado)
	}
	pago, _ := e.pagos.ObtenerPorReferenciaProveedor(ctx, e.referencia)
	if pago.Estado != entidades.PagoReembolsado {
		t.Fatalf("estado de pago esperado reembolsado, obtuve %s", pago.Estado)
	}
}

func TestProcesarWebhook_EventoIgnorado_NoCambiaNada(t *testing.T) {
	e := nuevoEntornoWebhook(t, 5)
	ctx := context.Background()

	evento := puertos.EventoPago{ID: "evt-1", Tipo: puertos.EventoIgnorado}
	if err := e.caso(evento).Ejecutar(ctx, nil, ""); err != nil {
		t.Fatal(err)
	}

	pedido, _ := e.pedidos.ObtenerPorID(ctx, e.pedido.ID)
	if pedido.Estado != entidades.PedidoPendiente {
		t.Fatalf("un evento ignorado no debe cambiar nada; estado esperado pendiente, obtuve %s", pedido.Estado)
	}
}

func TestProcesarWebhook_NotificadorQueFalla_NoRompeElWebhook(t *testing.T) {
	e := nuevoEntornoWebhook(t, 5)
	ctx := context.Background()

	caso := aplicacion.ProcesarWebhookPago{
		Pasarela: pasarelaWebhookFalsa{evento: puertos.EventoPago{ID: "evt-1", Tipo: puertos.EventoPagoExitoso, ReferenciaProveedor: e.referencia}},
		Eventos:  e.eventos, Pagos: e.pagos, Pedidos: e.pedidos, Inventario: e.inventario,
		Notificador: notificadorQueFalla{},
	}

	// Ver docs/PAGOS.md: un correo que no sale no debe hacer fallar el
	// webhook — lo crítico (pago, pedido, stock) ya se guardó para
	// cuando se intenta notificar.
	if err := caso.Ejecutar(ctx, nil, ""); err != nil {
		t.Fatalf("un fallo del notificador no debería propagarse como error del webhook: %v", err)
	}

	pedido, _ := e.pedidos.ObtenerPorID(ctx, e.pedido.ID)
	if pedido.Estado != entidades.PedidoPagado {
		t.Fatalf("el pedido debía quedar pagado aunque el correo fallara, quedó %s", pedido.Estado)
	}
}

type notificadorQueFalla struct{}

func (notificadorQueFalla) NotificarPedidoConfirmado(ctx context.Context, pedido entidades.Pedido) error {
	return errors.New("el servidor SMTP de prueba está caído")
}
