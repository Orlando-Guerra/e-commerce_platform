// Paquete composicion contiene la única función que "cablea" todo el
// backend: repositorios reales de Postgres + casos de uso + handlers +
// rutas HTTP. Se separó de cmd/api/main.go en la Fase 9 para poder
// reutilizar EXACTAMENTE el mismo router en las pruebas de integración
// (ver internal/api/composicion/router_test.go y docs/PRUEBAS.md) — antes
// vivía como una función no exportada dentro de main, y un test no puede
// importar el paquete main.
package composicion

import (
	"log"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce/backend/internal/api/handlers"
	"ecommerce/backend/internal/api/middleware"
	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio/puertos"
	"ecommerce/backend/internal/infraestructura/config"
	"ecommerce/backend/internal/infraestructura/notificaciones"
	"ecommerce/backend/internal/infraestructura/pagos"
	"ecommerce/backend/internal/infraestructura/postgres"
	"ecommerce/backend/internal/infraestructura/reloj"
	"ecommerce/backend/internal/infraestructura/seguridad"
)

// Dependencias son las piezas que ConstruirRouter necesita para armar el
// servidor. Pasarela y Notificador son opcionales (nil): en producción
// (cmd/api/main.go) se deja en nil y ConstruirRouter arma el adaptador
// real de Stripe/SMTP a partir de cfg; en las pruebas de integración se
// inyecta un doble en memoria, porque esas pruebas SÍ quieren Postgres
// real pero NO quieren depender de una cuenta de Stripe ni de un
// servidor SMTP de verdad para probar el resto del sistema end-to-end.
type Dependencias struct {
	Pool        *pgxpool.Pool
	Cfg         config.Config
	Tokens      *seguridad.JWT
	Pasarela    puertos.PasarelaPago
	Notificador puertos.Notificador
}

// ConstruirRouter arma los repositorios, los adaptadores de seguridad, los
// casos de uso y los handlers, y registra todas las rutas HTTP.
func ConstruirRouter(d Dependencias) *http.ServeMux {
	pool := d.Pool

	// Adaptadores (infraestructura) que implementan los puertos del dominio.
	repoUsuarios := postgres.NuevoRepositorioUsuarios(pool)
	repoProductos := postgres.NuevoRepositorioProductos(pool)
	repoCategorias := postgres.NuevoRepositorioCategorias(pool)
	repoCarritos := postgres.NuevoRepositorioCarritos(pool)
	repoPedidos := postgres.NuevoRepositorioPedidos(pool)
	repoPagos := postgres.NuevoRepositorioPagos(pool)
	repoInventario := postgres.NuevoRepositorioInventario(pool)
	repoEventosWebhook := postgres.NuevoRepositorioEventosWebhook(pool)
	hasheador := seguridad.Bcrypt{}
	relojReal := reloj.Real{}
	tokens := d.Tokens

	pasarela := d.Pasarela
	simulado := false
	if pasarela == nil {
		if sinClaveRealDeStripe(d.Cfg.StripeSecretKey) {
			// Sin cuenta real de Stripe todavía: se usa la pasarela
			// simulada (ver infraestructura/pagos/simulada.go) para poder
			// probar el flujo completo de compra igual. En cuanto
			// STRIPE_SECRET_KEY tenga una clave real, esto se desactiva
			// solo — nadie tiene que acordarse de "apagar" el modo
			// simulado a mano.
			pasarela = pagos.Simulada{}
			simulado = true
			log.Print("AVISO: sin clave real de Stripe configurada — los pagos se SIMULAN (ver docs/PAGOS.md)")
		} else {
			pasarela = pagos.NuevoStripe(d.Cfg.StripeSecretKey, d.Cfg.StripeWebhookSecret)
		}
	}
	notificador := d.Notificador
	if notificador == nil {
		notificador = notificaciones.NuevoCorreo(d.Cfg.SMTPHost, d.Cfg.SMTPPort, d.Cfg.SMTPRemitente)
	}

	// Casos de uso: cada uno recibe solo los puertos que necesita.
	authHandler := handlers.AuthHandler{
		Registrar:     aplicacion.RegistrarUsuario{Usuarios: repoUsuarios, Hasheador: hasheador},
		IniciarSesion: aplicacion.IniciarSesion{Usuarios: repoUsuarios, Hasheador: hasheador, Tokens: tokens},
	}
	catalogoHandler := handlers.CatalogoHandler{
		ListarProductos:        aplicacion.ListarProductos{Productos: repoProductos},
		ObtenerProducto:        aplicacion.ObtenerProducto{Productos: repoProductos},
		ListarCategorias:       aplicacion.ListarCategorias{Categorias: repoCategorias},
		ObtenerVarianteDetalle: aplicacion.ObtenerVarianteDetalle{Productos: repoProductos},
	}
	adminProductosHandler := handlers.AdminProductosHandler{
		CasoCrear:      aplicacion.CrearProducto{Productos: repoProductos},
		CasoActualizar: aplicacion.ActualizarProducto{Productos: repoProductos},
		CasoEliminar:   aplicacion.EliminarProducto{Productos: repoProductos},
	}
	adminCategoriasHandler := handlers.AdminCategoriasHandler{
		CasoCrear:      aplicacion.CrearCategoria{Categorias: repoCategorias},
		CasoActualizar: aplicacion.ActualizarCategoria{Categorias: repoCategorias},
		CasoEliminar:   aplicacion.EliminarCategoria{Categorias: repoCategorias},
	}
	adminPedidosHandler := handlers.AdminPedidosHandler{
		CasoListar:        aplicacion.ListarPedidos{Pedidos: repoPedidos},
		CasoCambiarEstado: aplicacion.CambiarEstadoPedido{Pedidos: repoPedidos},
	}
	carritoHandler := handlers.CarritoHandler{
		CasoCrear:              aplicacion.CrearCarrito{Carritos: repoCarritos},
		CasoObtener:            aplicacion.ObtenerCarrito{Carritos: repoCarritos},
		CasoAgregarItem:        aplicacion.AgregarItemCarrito{Carritos: repoCarritos, Productos: repoProductos},
		CasoActualizarCantidad: aplicacion.ActualizarCantidadCarrito{Carritos: repoCarritos},
		CasoQuitarItem:         aplicacion.QuitarItemCarrito{Carritos: repoCarritos},
	}
	// Una sola instancia de ProcesarWebhookPago, compartida por el
	// webhook real (WebhookHandler, siempre montado, aunque con Stripe
	// real nunca reciba nada en modo simulado) y por el checkout
	// (CheckoutHandler), que la usa directamente SOLO cuando `simulado`
	// es true — ver el comentario en handlers.CheckoutHandler.
	procesarWebhookPago := aplicacion.ProcesarWebhookPago{
		Pasarela:    pasarela,
		Eventos:     repoEventosWebhook,
		Pagos:       repoPagos,
		Pedidos:     repoPedidos,
		Inventario:  repoInventario,
		Notificador: notificador,
	}

	checkoutHandler := handlers.CheckoutHandler{
		CasoIniciar: aplicacion.IniciarCheckout{
			Carritos:   repoCarritos,
			Productos:  repoProductos,
			Pedidos:    repoPedidos,
			Pagos:      repoPagos,
			Inventario: repoInventario,
			Pasarela:   pasarela,
			Reloj:      relojReal,
		},
		CasoObtenerPedido:    aplicacion.ObtenerPedido{Pedidos: repoPedidos},
		CasoBuscarInvitado:   aplicacion.BuscarPedidoInvitado{Pedidos: repoPedidos},
		CasoListarMisPedidos: aplicacion.ListarPedidos{Pedidos: repoPedidos},
		CasoProcesarWebhook:  procesarWebhookPago,
		Simulado:             simulado,
	}
	webhookHandler := handlers.WebhookHandler{
		CasoProcesar: procesarWebhookPago,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /salud", manejarSalud(pool))

	// Rutas públicas.
	mux.HandleFunc("POST /api/auth/registro", authHandler.Registro)
	mux.HandleFunc("POST /api/auth/login", authHandler.Login)
	mux.HandleFunc("GET /api/productos", catalogoHandler.Productos)
	mux.HandleFunc("GET /api/productos/{id}", catalogoHandler.Producto)
	mux.HandleFunc("GET /api/categorias", catalogoHandler.Categorias)
	mux.HandleFunc("GET /api/variantes/{id}", catalogoHandler.VarianteDetalle)

	mux.HandleFunc("GET /api/pedidos/buscar", checkoutHandler.BuscarInvitado)
	mux.HandleFunc("GET /api/pedidos/{id}", checkoutHandler.ObtenerPedido)

	// Carrito y checkout EXIGEN una sesión iniciada: comprar como invitado
	// (sin cuenta) era la decisión original de la Fase 0, pero se revirtió
	// a pedido explícito — cualquier cuenta autenticada puede usar su
	// propio carrito y pagar (no hace falta ser administrador, por eso es
	// Autenticacion sola, sin RequerirAdmin encima, a diferencia de
	// /api/admin/ más abajo). Como cada ruta tiene un patrón de path
	// distinto (no comparten un prefijo único como "/api/admin/"), se
	// envuelve cada handler por separado en vez de montar un sub-mux con
	// un solo prefijo.
	autenticado := middleware.Autenticacion(tokens)
	mux.Handle("POST /api/carrito", autenticado(http.HandlerFunc(carritoHandler.Crear)))
	mux.Handle("GET /api/carrito/{id}", autenticado(http.HandlerFunc(carritoHandler.Obtener)))
	mux.Handle("POST /api/carrito/{id}/items", autenticado(http.HandlerFunc(carritoHandler.AgregarItem)))
	mux.Handle("PUT /api/carrito/{id}/items/{varianteId}", autenticado(http.HandlerFunc(carritoHandler.ActualizarCantidad)))
	mux.Handle("DELETE /api/carrito/{id}/items/{varianteId}", autenticado(http.HandlerFunc(carritoHandler.QuitarItem)))
	mux.Handle("POST /api/checkout", autenticado(http.HandlerFunc(checkoutHandler.Iniciar)))
	mux.Handle("GET /api/mis-pedidos", autenticado(http.HandlerFunc(checkoutHandler.MisPedidos)))

	// Webhook de Stripe: pública por necesidad (Stripe la llama desde
	// fuera), pero protegida por la verificación de firma DENTRO del
	// caso de uso (ver docs/PAGOS.md, regla 3) en vez de por JWT — quien
	// llama no es un usuario con sesión, es el propio Stripe.
	mux.HandleFunc("POST /api/webhooks/stripe", webhookHandler.Stripe)

	// Rutas de administración: se registran en un mux aparte para poder
	// envolverlas TODAS de una vez con Autenticacion + RequerirAdmin, en
	// vez de repetir los dos middlewares en cada ruta una por una.
	rutasAdmin := http.NewServeMux()
	rutasAdmin.HandleFunc("POST /api/admin/productos", adminProductosHandler.Crear)
	rutasAdmin.HandleFunc("PUT /api/admin/productos/{id}", adminProductosHandler.Actualizar)
	rutasAdmin.HandleFunc("DELETE /api/admin/productos/{id}", adminProductosHandler.Eliminar)
	rutasAdmin.HandleFunc("POST /api/admin/categorias", adminCategoriasHandler.Crear)
	rutasAdmin.HandleFunc("PUT /api/admin/categorias/{id}", adminCategoriasHandler.Actualizar)
	rutasAdmin.HandleFunc("DELETE /api/admin/categorias/{id}", adminCategoriasHandler.Eliminar)
	rutasAdmin.HandleFunc("GET /api/admin/pedidos", adminPedidosHandler.Listar)
	rutasAdmin.HandleFunc("PUT /api/admin/pedidos/{id}/estado", adminPedidosHandler.CambiarEstado)

	mux.Handle("/api/admin/", middleware.Autenticacion(tokens)(middleware.RequerirAdmin(rutasAdmin)))

	return mux
}

// ConManejadorGlobal envuelve mux con los middlewares que en producción
// aplican a TODO el servidor (por ahora, solo CORS). Separado de
// ConstruirRouter porque las pruebas de integración a veces quieren
// probar el *http.ServeMux directamente, sin CORS de por medio.
//
// Ya no envuelve con AutenticacionOpcional: desde que carrito y checkout
// exigen sesión de verdad (Autenticacion estricta, ver ConstruirRouter),
// ningún handler necesita leer un token "si acaso está" — o la ruta
// exige un token válido, o no le importa en absoluto.
func ConManejadorGlobal(mux *http.ServeMux, origenesPermitidos []string) http.Handler {
	var manejador http.Handler = mux
	manejador = middleware.CORS(origenesPermitidos)(manejador)
	return manejador
}

// sinClaveRealDeStripe detecta si STRIPE_SECRET_KEY está vacía o todavía
// tiene el valor de ejemplo de backend/.env.example
// ("sk_test_reemplazar") — la misma convención que ya usan
// e2e/helpers/stripe.ts y docs/PRUEBAS.md para lo mismo.
func sinClaveRealDeStripe(clave string) bool {
	return clave == "" || strings.Contains(clave, "reemplazar")
}

// manejarSalud comprueba, además del propio servidor, que la base de datos
// responde (con un Ping al pool). Un "GET /salud" que solo dijera "el
// proceso HTTP sigue vivo" sin comprobar sus dependencias daría una falsa
// sensación de que todo funciona aunque la base de datos esté caída.
func manejarSalud(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"estado":"error","detalle":"base de datos no disponible"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"estado":"ok"}`))
	}
}
