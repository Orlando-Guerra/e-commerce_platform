// Comando e2eseed crea un pedido "pagado" completo (categoría, producto,
// variante con stock, carrito, checkout y webhook de pago exitoso) usando
// los MISMOS casos de uso y repositorios reales que usa la aplicación —
// solo se sustituye la pasarela de pago por un doble que no llama a
// Stripe de verdad, exactamente igual que en las pruebas de integración
// del backend (ver internal/aplicacion/procesar_webhook_mock_test.go).
//
// Existe porque el proyecto todavía no tiene claves reales de Stripe (ver
// docs/PRUEBAS.md): sin esto, la prueba end-to-end del panel de
// administración (Fase 9, escenario 5 — "el admin ve el pedido nuevo y le
// cambia el estado") no tendría ningún pedido en estado "pagado" para
// mostrar, porque ese estado normalmente solo lo pone el webhook real de
// Stripe tras un cobro real. Genera datos de prueba usando la lógica de
// negocio real (no INSERTs a mano), así que el pedido resultante es
// indistinguible, en la base de datos, de uno pagado de verdad.
//
// Imprime en stdout una sola línea JSON con los IDs creados, para que el
// test de Playwright que lo invoca pueda usarlos y, al terminar, borrarlos.
//
// Solo pensado para desarrollo/pruebas: nunca se usaría en producción.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
	"ecommerce/backend/internal/infraestructura/config"
	"ecommerce/backend/internal/infraestructura/postgres"
	"ecommerce/backend/internal/infraestructura/reloj"
)

// pasarelaDeCheckoutFalsa crea intentos de pago sin llamar a Stripe, y
// VerificarWebhook nunca se usa (el evento de "pago exitoso" se construye
// directamente más abajo) — mismo doble que ya usan los tests de
// aplicacion, reescrito aquí porque este comando no puede importar un
// archivo _test.go.
type pasarelaDeCheckoutFalsa struct{}

func (pasarelaDeCheckoutFalsa) CrearIntentoDePago(ctx context.Context, monto entidades.Centavos, pedidoID entidades.PedidoID) (puertos.IntentoPago, error) {
	return puertos.IntentoPago{
		ReferenciaProveedor: "pi_e2e_" + string(pedidoID),
		ClienteSecreto:      "secreto_falso_e2e",
	}, nil
}
func (pasarelaDeCheckoutFalsa) Reembolsar(ctx context.Context, referencia string) error { return nil }
func (pasarelaDeCheckoutFalsa) VerificarWebhook(payload []byte, firma string) (puertos.EventoPago, error) {
	return puertos.EventoPago{}, fmt.Errorf("no usado por e2eseed")
}

type notificadorSilencioso struct{}

func (notificadorSilencioso) NotificarPedidoConfirmado(ctx context.Context, pedido entidades.Pedido) error {
	return nil
}

// salida es lo único que este comando imprime en stdout — todo lo demás
// (logs de progreso) va a stderr, para que el test de Playwright pueda
// parsear stdout como JSON sin que un log se cuele en medio.
type salida struct {
	CategoriaID  string `json:"categoriaId"`
	ProductoID   string `json:"productoId"`
	VarianteID   string `json:"varianteId"`
	CarritoID    string `json:"carritoId,omitempty"`
	PedidoID     string `json:"pedidoId,omitempty"`
	NumeroPedido string `json:"numeroPedido,omitempty"`
	Email        string `json:"email,omitempty"`
}

func main() {
	soloCatalogo := flag.Bool("solo-catalogo", false, "si se indica, solo crea categoría+producto+stock, sin carrito ni checkout ni pedido pagado")
	nombreProducto := flag.String("nombre", "", "nombre del producto a crear (por defecto, uno genérico con sufijo único)")
	stockInicial := flag.Int("stock", 10, "unidades de stock inicial para la variante creada")
	flag.Parse()

	logger := log.New(os.Stderr, "", log.LstdFlags)

	cfg, err := config.Cargar(".env")
	if err != nil {
		logger.Fatalf("no se pudo cargar la configuración: %v", err)
	}
	ctx := context.Background()
	pool, err := postgres.NuevoPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Fatalf("no se pudo conectar a la base de datos: %v", err)
	}
	defer pool.Close()

	repoCategorias := postgres.NuevoRepositorioCategorias(pool)
	repoProductos := postgres.NuevoRepositorioProductos(pool)
	repoCarritos := postgres.NuevoRepositorioCarritos(pool)
	repoPedidos := postgres.NuevoRepositorioPedidos(pool)
	repoPagos := postgres.NuevoRepositorioPagos(pool)
	repoInventario := postgres.NuevoRepositorioInventario(pool)
	repoEventos := postgres.NuevoRepositorioEventosWebhook(pool)

	sufijo := string(entidades.NuevoCategoriaID())
	nombre := *nombreProducto
	if nombre == "" {
		nombre = "Producto E2E " + sufijo
	}

	categoria, err := (aplicacion.CrearCategoria{Categorias: repoCategorias}).Ejecutar(ctx, aplicacion.CrearCategoriaEntrada{
		Nombre: "E2E " + sufijo, Slug: "e2e-" + sufijo,
	})
	if err != nil {
		logger.Fatalf("crear categoría: %v", err)
	}

	producto, err := (aplicacion.CrearProducto{Productos: repoProductos}).Ejecutar(ctx, aplicacion.CrearProductoEntrada{
		CategoriaID: categoria.ID, Nombre: nombre, Descripcion: "Creado por e2eseed",
		Variantes: []aplicacion.VarianteEntrada{{SKU: "SKU-E2E-" + sufijo, Talla: "M", Color: "Azul", PrecioCentavos: 2500}},
	})
	if err != nil {
		logger.Fatalf("crear producto: %v", err)
	}
	variante := producto.Variantes[0]

	if err := repoInventario.RegistrarMovimiento(ctx, &entidades.MovimientoInventario{
		ID: entidades.NuevoMovimientoID(), VarianteID: variante.ID,
		Tipo: entidades.MovimientoEntrada, Cantidad: *stockInicial, Motivo: "stock de prueba e2eseed",
	}); err != nil {
		logger.Fatalf("registrar stock: %v", err)
	}

	if *soloCatalogo {
		resultado := salida{CategoriaID: string(categoria.ID), ProductoID: string(producto.ID), VarianteID: string(variante.ID)}
		logger.Printf("catálogo de prueba creado: producto %q", nombre)
		if err := json.NewEncoder(os.Stdout).Encode(resultado); err != nil {
			logger.Fatalf("imprimir resultado: %v", err)
		}
		return
	}

	carrito := entidades.NuevoCarrito(nil)
	if err := carrito.AgregarItem(variante.ID, 1); err != nil {
		logger.Fatalf("agregar item al carrito: %v", err)
	}
	if err := repoCarritos.Guardar(ctx, carrito); err != nil {
		logger.Fatalf("guardar carrito: %v", err)
	}

	email := "e2e-" + sufijo + "@example.com"
	casoCheckout := aplicacion.IniciarCheckout{
		Carritos: repoCarritos, Productos: repoProductos, Pedidos: repoPedidos,
		Pagos: repoPagos, Inventario: repoInventario,
		Pasarela: pasarelaDeCheckoutFalsa{}, Reloj: reloj.Real{},
	}
	salidaCheckout, err := casoCheckout.Ejecutar(ctx, aplicacion.IniciarCheckoutEntrada{
		CarritoID: carrito.ID, EmailContacto: email,
		DireccionEnvio: entidades.DireccionEnvio{NombreDestinatario: "Cliente E2E", Linea1: "Calle 1", Ciudad: "Ciudad", Pais: "US"},
	})
	if err != nil {
		logger.Fatalf("iniciar checkout: %v", err)
	}
	pedido := salidaCheckout.Pedido
	referenciaProveedor := "pi_e2e_" + string(pedido.ID)

	// El evento de "pago exitoso" se entrega directamente a
	// ProcesarWebhookPago (que solo necesita el EventoPago ya
	// verificado, no la firma cruda) — se evita reimplementar la firma
	// HMAC de Stripe aquí porque este comando no necesita probarla, solo
	// necesita el EFECTO de un webhook real: el pedido pasa a "pagado".
	casoWebhook := procesarEventoDirecto{
		Eventos: repoEventos, Pagos: repoPagos, Pedidos: repoPedidos,
		Inventario: repoInventario, Notificador: notificadorSilencioso{},
	}
	if err := casoWebhook.marcarComoPagado(ctx, puertos.EventoPago{
		ID: "evt_e2eseed_" + string(pedido.ID), Tipo: puertos.EventoPagoExitoso,
		ReferenciaProveedor: referenciaProveedor,
	}); err != nil {
		logger.Fatalf("procesar webhook de pago exitoso: %v", err)
	}

	logger.Printf("pedido %s creado y marcado como pagado", pedido.NumeroPedido)

	resultado := salida{
		CategoriaID: string(categoria.ID), ProductoID: string(producto.ID), VarianteID: string(variante.ID),
		CarritoID: string(carrito.ID), PedidoID: string(pedido.ID), NumeroPedido: pedido.NumeroPedido, Email: email,
	}
	if err := json.NewEncoder(os.Stdout).Encode(resultado); err != nil {
		logger.Fatalf("imprimir resultado: %v", err)
	}
}

// procesarEventoDirecto reutiliza el mismo caso de uso ProcesarWebhookPago
// que usa el backend en producción, con una pasarela cuyo VerificarWebhook
// simplemente devuelve el evento ya construido — así el pedido termina
// "pagado" pasando por la MISMA lógica de negocio (transición de estado,
// descuento de stock reservado, idempotencia) que un webhook real de
// Stripe activaría.
type procesarEventoDirecto struct {
	Eventos     puertos.RepositorioEventosWebhook
	Pagos       puertos.RepositorioPagos
	Pedidos     puertos.RepositorioPedidos
	Inventario  puertos.RepositorioInventario
	Notificador puertos.Notificador
}

type pasarelaConEventoFijo struct{ evento puertos.EventoPago }

func (p pasarelaConEventoFijo) CrearIntentoDePago(ctx context.Context, monto entidades.Centavos, pedidoID entidades.PedidoID) (puertos.IntentoPago, error) {
	return puertos.IntentoPago{}, fmt.Errorf("no usado")
}
func (p pasarelaConEventoFijo) Reembolsar(ctx context.Context, referencia string) error { return nil }
func (p pasarelaConEventoFijo) VerificarWebhook(payload []byte, firma string) (puertos.EventoPago, error) {
	return p.evento, nil
}

func (c procesarEventoDirecto) marcarComoPagado(ctx context.Context, evento puertos.EventoPago) error {
	caso := aplicacion.ProcesarWebhookPago{
		Pasarela: pasarelaConEventoFijo{evento: evento}, Eventos: c.Eventos,
		Pagos: c.Pagos, Pedidos: c.Pedidos, Inventario: c.Inventario, Notificador: c.Notificador,
	}
	return caso.Ejecutar(ctx, nil, "")
}
