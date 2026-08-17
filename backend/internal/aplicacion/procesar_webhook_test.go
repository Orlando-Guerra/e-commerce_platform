package aplicacion_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stripe/stripe-go/v82/webhook"

	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
	"ecommerce/backend/internal/infraestructura/config"
	"ecommerce/backend/internal/infraestructura/pagos"
	"ecommerce/backend/internal/infraestructura/postgres"
)

// secretoWebhookDePrueba es el secreto compartido que este test usa tanto
// para FIRMAR el evento falso (haciendo de "Stripe") como para
// VERIFICARLO (usando el adaptador real, haciendo de "nuestro backend").
// En producción cada lado lo conoce por su cuenta: Stripe porque lo
// generó, el backend porque está en STRIPE_WEBHOOK_SECRET.
const secretoWebhookDePrueba = "whsec_de_prueba_no_es_secreto_de_verdad"

// pasarelaDeCheckout crea el PaymentIntent sin llamar a Stripe de verdad
// (mismo doble de prueba que en la Fase 5) — este test no necesita red
// para la parte de checkout, solo para demostrar la idempotencia del
// webhook.
type pasarelaDeCheckout struct{}

func (pasarelaDeCheckout) CrearIntentoDePago(ctx context.Context, monto entidades.Centavos, pedidoID entidades.PedidoID) (puertos.IntentoPago, error) {
	return puertos.IntentoPago{
		ReferenciaProveedor: "pi_prueba_" + string(pedidoID),
		ClienteSecreto:      "secreto_falso",
	}, nil
}
func (pasarelaDeCheckout) Reembolsar(ctx context.Context, referencia string) error { return nil }
func (pasarelaDeCheckout) VerificarWebhook(payload []byte, firma string) (puertos.EventoPago, error) {
	return puertos.EventoPago{}, fmt.Errorf("no usado en este test")
}

type relojFijo struct{ ahora time.Time }

func (r relojFijo) Ahora() time.Time { return r.ahora }

// notificadorFalso implementa puertos.Notificador sin mandar ningún
// correo de verdad (Fase 8) — este archivo prueba idempotencia, no
// notificaciones, así que no hace falta un Mailpit real corriendo para
// que este test funcione.
type notificadorFalso struct{}

func (notificadorFalso) NotificarPedidoConfirmado(ctx context.Context, pedido entidades.Pedido) error {
	return nil
}

// TestWebhookEsIdempotente dispara EL MISMO webhook de "pago exitoso"
// cinco veces seguidas —exactamente lo que Stripe puede hacer de verdad
// si nuestro servidor tarda en responder, o si la respuesta se pierde en
// la red— y demuestra que el pedido solo se procesa la primera vez.
//
// Sin la idempotencia de la Fase 6, esto fallaría de dos formas visibles:
// el stock quedaría descontado 5 veces en vez de 1 (reservado terminaría
// negativo, lo cual ni siquiera es físicamente posible), y el pedido
// intentaría la transición "pagado -> pagado" cuatro veces de más.
func TestWebhookEsIdempotente(t *testing.T) {
	// 1) Preparar el entorno: conexión real a Postgres (mismo patrón que
	// las demás pruebas de integración de este proyecto).
	cfg, err := config.Cargar("../../.env")
	if err != nil {
		t.Fatalf("cargar config: %v", err)
	}
	pool, err := postgres.NuevoPool(context.Background(), cfg.DatabaseURL)
	if err != nil {
		t.Fatalf("conectar a Postgres: %v", err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()

	repoCategorias := postgres.NuevoRepositorioCategorias(pool)
	repoProductos := postgres.NuevoRepositorioProductos(pool)
	repoCarritos := postgres.NuevoRepositorioCarritos(pool)
	repoPedidos := postgres.NuevoRepositorioPedidos(pool)
	repoPagos := postgres.NuevoRepositorioPagos(pool)
	repoInventario := postgres.NuevoRepositorioInventario(pool)
	repoEventos := postgres.NuevoRepositorioEventosWebhook(pool)

	// Limpieza al terminar: este test escribe filas reales en Postgres
	// (no una base de datos de prueba aislada), así que se borra todo lo
	// que crea, en el orden correcto para no chocar con las llaves
	// foráneas — mismo cuidado que se tuvo manualmente al cerrar cada
	// fase anterior.
	var categoriaID entidades.CategoriaID
	var carritoID entidades.CarritoID
	var pedidoID entidades.PedidoID
	var idEvento string
	t.Cleanup(func() {
		if pedidoID != "" {
			pool.Exec(context.Background(), `DELETE FROM pagos WHERE pedido_id=$1`, pedidoID)
			pool.Exec(context.Background(), `DELETE FROM movimientos_inventario WHERE pedido_id=$1`, pedidoID)
			pool.Exec(context.Background(), `DELETE FROM pedidos WHERE id=$1`, pedidoID)
		}
		if carritoID != "" {
			// Antes de borrar productos/variantes: items_carrito tiene
			// una FK a variantes sin cascada (no es un dato histórico,
			// pero tampoco vale la pena una cascada solo para esto), así
			// que hay que vaciarlo primero.
			pool.Exec(context.Background(), `DELETE FROM items_carrito WHERE carrito_id=$1`, carritoID)
			pool.Exec(context.Background(), `DELETE FROM carritos WHERE id=$1`, carritoID)
		}
		if categoriaID != "" {
			pool.Exec(context.Background(), `DELETE FROM productos WHERE categoria_id=$1`, categoriaID)
			pool.Exec(context.Background(), `DELETE FROM categorias WHERE id=$1`, categoriaID)
		}
		if idEvento != "" {
			pool.Exec(context.Background(), `DELETE FROM eventos_webhook WHERE id=$1`, idEvento)
		}
	})

	// 2) Crear una categoría, un producto y una variante con 5 unidades
	// de stock — usando los mismos constructores y repositorios reales
	// que usa toda la aplicación, no atajos de test.
	cat, err := entidades.NuevaCategoria("Cat webhook "+string(entidades.NuevoCategoriaID()), "slug-"+string(entidades.NuevoCategoriaID()), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := repoCategorias.Guardar(ctx, cat); err != nil {
		t.Fatal(err)
	}
	categoriaID = cat.ID
	prod, err := entidades.NuevoProducto(cat.ID, "Producto webhook", "desc", "")
	if err != nil {
		t.Fatal(err)
	}
	variante, err := entidades.NuevaVariante(prod.ID, "SKU-"+string(entidades.NuevoVarianteID()), "M", "Azul", 2500)
	if err != nil {
		t.Fatal(err)
	}
	prod.AgregarVariante(*variante)
	if err := repoProductos.Guardar(ctx, prod); err != nil {
		t.Fatal(err)
	}
	if err := repoInventario.RegistrarMovimiento(ctx, &entidades.MovimientoInventario{
		ID: entidades.NuevoMovimientoID(), VarianteID: variante.ID,
		Tipo: entidades.MovimientoEntrada, Cantidad: 5, Motivo: "stock de prueba",
	}); err != nil {
		t.Fatal(err)
	}

	// 3) Un carrito con 1 unidad, y un checkout real (con el doble de
	// pasarela para no llamar a Stripe) que deja el pedido "pendiente"
	// con su stock reservado y un Pago "pendiente" ya guardado.
	carrito := entidades.NuevoCarrito(nil)
	if err := carrito.AgregarItem(variante.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := repoCarritos.Guardar(ctx, carrito); err != nil {
		t.Fatal(err)
	}
	carritoID = carrito.ID

	casoCheckout := aplicacion.IniciarCheckout{
		Carritos: repoCarritos, Productos: repoProductos, Pedidos: repoPedidos,
		Pagos: repoPagos, Inventario: repoInventario,
		Pasarela: pasarelaDeCheckout{}, Reloj: relojFijo{ahora: time.Now()},
	}
	salidaCheckout, err := casoCheckout.Ejecutar(ctx, aplicacion.IniciarCheckoutEntrada{
		CarritoID: carrito.ID, EmailContacto: "cliente@example.com",
		DireccionEnvio: entidades.DireccionEnvio{NombreDestinatario: "Cliente", Linea1: "Calle 1", Ciudad: "X", Pais: "US"},
	})
	if err != nil {
		t.Fatalf("checkout falló: %v", err)
	}
	pedidoID = salidaCheckout.Pedido.ID
	referenciaProveedor := "pi_prueba_" + string(salidaCheckout.Pedido.ID)

	// 4) Construir el payload EXACTO que Stripe mandaría para
	// "payment_intent.succeeded", y firmarlo con webhook.GenerateTestSignedPayload
	// — la misma función del SDK oficial que Stripe usa internamente,
	// así que la firma resultante es indistinguible de una real.
	//
	// El ID del evento tiene que ser único en cada corrida del test (como
	// lo sería un ID real de Stripe): eventos_webhook es una tabla real
	// en Postgres que persiste entre corridas, así que un ID fijo haría
	// que la SEGUNDA vez que se corra este test, la tabla YA tuviera esa
	// fila de una corrida anterior — y entonces la idempotencia (¡bien
	// implementada!) lo trataría como "ya procesado" y no haría nada,
	// haciendo fallar el test por una razón completamente distinta a la
	// que se quiere probar aquí.
	idEvento = "evt_prueba_" + string(entidades.NuevoPedidoID())
	eventoJSON, err := json.Marshal(map[string]any{
		"id":     idEvento,
		"object": "event",
		"type":   "payment_intent.succeeded",
		"data": map[string]any{
			"object": map[string]any{
				"id":     referenciaProveedor,
				"object": "payment_intent",
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	firmado := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{
		Payload: eventoJSON,
		Secret:  secretoWebhookDePrueba,
	})

	// 5) El caso de uso que procesa el webhook, con el adaptador REAL de
	// Stripe para VerificarWebhook (verificación de firma de verdad, sin
	// red — es criptografía local) y los repositorios reales para todo
	// lo demás.
	casoWebhook := aplicacion.ProcesarWebhookPago{
		Pasarela:    pagos.NuevoStripe("sk_test_no_usada_en_este_test", secretoWebhookDePrueba),
		Eventos:     repoEventos,
		Pagos:       repoPagos,
		Pedidos:     repoPedidos,
		Inventario:  repoInventario,
		Notificador: notificadorFalso{},
	}

	// 6) Disparar el MISMO webhook 5 veces — igual que Stripe podría
	// hacer de verdad si la respuesta se perdiera en la red o el
	// servidor tardara demasiado en responder.
	for i := 1; i <= 5; i++ {
		if err := casoWebhook.Ejecutar(ctx, firmado.Payload, firmado.Header); err != nil {
			t.Fatalf("intento %d: el webhook no debería fallar (ni siquiera repetido): %v", i, err)
		}
	}

	// 7) Comprobar que solo se procesó UNA vez.

	// 7a) El pedido pasó a "pagado" — y solo una vez: si se hubiera
	// intentado la transición 5 veces, las 4 últimas habrían fallado con
	// ErrTransicionInvalida ("pagado" -> "pagado" no es una transición
	// válida, ver la Fase 2) — pero eso ni siquiera llegó a intentarse,
	// porque la idempotencia cortó antes.
	pedidoFinal, err := repoPedidos.ObtenerPorID(ctx, salidaCheckout.Pedido.ID)
	if err != nil {
		t.Fatal(err)
	}
	if pedidoFinal.Estado != entidades.PedidoPagado {
		t.Fatalf("estado esperado 'pagado', obtuve %q", pedidoFinal.Estado)
	}

	// 7b) El stock se descontó UNA sola vez, no cinco. Si la idempotencia
	// hubiera fallado, "reservado" habría terminado en -4 en el segundo
	// intento (imposible: hay un CHECK >= 0 en la base de datos) y el
	// test habría fallado mucho antes, en el bucle del paso 6.
	var disponible, reservado int
	err = pool.QueryRow(ctx, `SELECT disponible, reservado FROM stock_variantes WHERE variante_id=$1`, variante.ID).
		Scan(&disponible, &reservado)
	if err != nil {
		t.Fatal(err)
	}
	if disponible != 4 || reservado != 0 {
		t.Fatalf("stock esperado disponible=4 reservado=0, obtuve disponible=%d reservado=%d", disponible, reservado)
	}

	// 7c) Solo existe UN movimiento de "salida_por_venta" para este
	// pedido, no cinco.
	var movimientosVenta int
	err = pool.QueryRow(ctx,
		`SELECT count(*) FROM movimientos_inventario WHERE pedido_id=$1 AND tipo='salida_por_venta'`,
		salidaCheckout.Pedido.ID,
	).Scan(&movimientosVenta)
	if err != nil {
		t.Fatal(err)
	}
	if movimientosVenta != 1 {
		t.Fatalf("se esperaba exactamente 1 movimiento de salida_por_venta, hubo %d", movimientosVenta)
	}

	// 7d) La tabla de idempotencia tiene UNA fila para este evento, sin
	// importar que se haya disparado 5 veces — es la restricción UNIQUE
	// sobre el ID del evento (migración 000009) la que lo garantiza.
	var vecesRegistrado int
	err = pool.QueryRow(ctx, `SELECT count(*) FROM eventos_webhook WHERE id=$1`, idEvento).
		Scan(&vecesRegistrado)
	if err != nil {
		t.Fatal(err)
	}
	if vecesRegistrado != 1 {
		t.Fatalf("se esperaba 1 fila en eventos_webhook, hay %d", vecesRegistrado)
	}

	pagoFinal, err := repoPagos.ObtenerPorReferenciaProveedor(ctx, referenciaProveedor)
	if err != nil {
		t.Fatal(err)
	}
	if pagoFinal.Estado != entidades.PagoExitoso {
		t.Fatalf("estado de pago esperado 'exitoso', obtuve %q", pagoFinal.Estado)
	}
}
