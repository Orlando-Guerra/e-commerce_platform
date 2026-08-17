package composicion_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce/backend/internal/api/composicion"
	"ecommerce/backend/internal/api/dto"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
	"ecommerce/backend/internal/infraestructura/config"
	"ecommerce/backend/internal/infraestructura/postgres"
	"ecommerce/backend/internal/infraestructura/seguridad"
)

// Estas son las PRUEBAS DE INTEGRACIÓN del proyecto (ver docs/PRUEBAS.md):
// a diferencia de los tests con dobles en memoria de internal/aplicacion,
// aquí SÍ hay una base de datos Postgres real de por medio (la misma que
// levanta docker-compose para desarrollo) y se llama a los endpoints HTTP
// reales con un cliente HTTP real — lo único que se sustituye es Stripe y
// el SMTP, con los dobles definidos abajo, porque estas pruebas verifican
// que el CABLEADO (router + middlewares + Postgres real) funciona, no que
// Stripe funcione (eso no se puede probar sin red y sin cuenta real).
//
// Requieren Postgres corriendo (docker compose up -d) y un backend/.env
// con DATABASE_URL apuntando a él. Si no hay base de datos disponible, se
// saltan automáticamente (ver nuevoEntornoIntegracion, que llama a
// t.Skip si no logra conectar).

// pasarelaFalsa es un doble mínimo de PasarelaPago para estas pruebas:
// crea intentos de pago sin llamar a Stripe, y su VerificarWebhook se
// configura por test según el evento que se quiera simular.
type pasarelaFalsa struct {
	evento puertos.EventoPago
}

func (p pasarelaFalsa) CrearIntentoDePago(ctx context.Context, monto entidades.Centavos, pedidoID entidades.PedidoID) (puertos.IntentoPago, error) {
	return puertos.IntentoPago{
		ReferenciaProveedor: "pi_integ_" + string(pedidoID),
		ClienteSecreto:      "secreto_falso",
	}, nil
}
func (p pasarelaFalsa) Reembolsar(ctx context.Context, referencia string) error { return nil }
func (p pasarelaFalsa) VerificarWebhook(payload []byte, firma string) (puertos.EventoPago, error) {
	return p.evento, nil
}

// notificadorFalso no manda correos de verdad — estas pruebas verifican
// el flujo HTTP + Postgres, no el envío de correo (eso ya lo prueba
// notificaciones/correo_test.go contra Mailpit, Fase 8).
type notificadorFalso struct{}

func (notificadorFalso) NotificarPedidoConfirmado(ctx context.Context, pedido entidades.Pedido) error {
	return nil
}

// entornoIntegracion agrupa lo que cada test necesita: config real,
// conexión a Postgres real, y un servidor httptest sirviendo el router
// completo de producción (composicion.ConstruirRouter).
type entornoIntegracion struct {
	t      *testing.T
	cfg    config.Config
	pool   *pgxpool.Pool
	server *httptest.Server
}

func nuevoEntornoIntegracion(t *testing.T, pasarela puertos.PasarelaPago) *entornoIntegracion {
	t.Helper()

	cfg, err := config.Cargar("../../../.env")
	if err != nil {
		t.Fatalf("cargar config: %v", err)
	}
	pool, err := postgres.NuevoPool(context.Background(), cfg.DatabaseURL)
	if err != nil {
		t.Skipf("Postgres no disponible, se salta la prueba de integración: %v", err)
	}
	t.Cleanup(pool.Close)

	if pasarela == nil {
		pasarela = pasarelaFalsa{}
	}
	tokens := seguridad.NuevoJWT(cfg.JWTSecret, 24*time.Hour)
	mux := composicion.ConstruirRouter(composicion.Dependencias{
		Pool: pool, Cfg: cfg, Tokens: tokens,
		Pasarela: pasarela, Notificador: notificadorFalso{},
	})
	manejador := composicion.ConManejadorGlobal(mux, cfg.CORSAllowedOrigins)
	server := httptest.NewServer(manejador)
	t.Cleanup(server.Close)

	return &entornoIntegracion{t: t, cfg: cfg, pool: pool, server: server}
}

// crearCategoriaProductoVariante monta un catálogo mínimo directamente en
// Postgres (con los repositorios reales, no con SQL a mano) y devuelve la
// variante creada, con stock. Registra la limpieza correspondiente.
func (e *entornoIntegracion) crearCategoriaProductoVariante(stock int) *entidades.Variante {
	e.t.Helper()
	ctx := context.Background()

	repoCategorias := postgres.NuevoRepositorioCategorias(e.pool)
	repoProductos := postgres.NuevoRepositorioProductos(e.pool)
	repoInventario := postgres.NuevoRepositorioInventario(e.pool)

	cat, err := entidades.NuevaCategoria("Cat integ "+string(entidades.NuevoCategoriaID()), "slug-"+string(entidades.NuevoCategoriaID()), "")
	if err != nil {
		e.t.Fatal(err)
	}
	if err := repoCategorias.Guardar(ctx, cat); err != nil {
		e.t.Fatal(err)
	}

	prod, err := entidades.NuevoProducto(cat.ID, "Producto integ", "desc", "")
	if err != nil {
		e.t.Fatal(err)
	}
	variante, err := entidades.NuevaVariante(prod.ID, "SKU-"+string(entidades.NuevoVarianteID()), "M", "Azul", 1500)
	if err != nil {
		e.t.Fatal(err)
	}
	prod.AgregarVariante(*variante)
	if err := repoProductos.Guardar(ctx, prod); err != nil {
		e.t.Fatal(err)
	}
	if err := repoInventario.RegistrarMovimiento(ctx, &entidades.MovimientoInventario{
		ID: entidades.NuevoMovimientoID(), VarianteID: variante.ID,
		Tipo: entidades.MovimientoEntrada, Cantidad: stock, Motivo: "stock de prueba de integración",
	}); err != nil {
		e.t.Fatal(err)
	}

	e.t.Cleanup(func() {
		bg := context.Background()
		e.pool.Exec(bg, `DELETE FROM movimientos_inventario WHERE variante_id=$1`, variante.ID)
		e.pool.Exec(bg, `DELETE FROM productos WHERE categoria_id=$1`, cat.ID)
		e.pool.Exec(bg, `DELETE FROM categorias WHERE id=$1`, cat.ID)
	})

	return variante
}

func (e *entornoIntegracion) peticionJSON(metodo, ruta string, cuerpo any, token string) *http.Response {
	e.t.Helper()
	var lector *bytes.Reader
	if cuerpo != nil {
		b, err := json.Marshal(cuerpo)
		if err != nil {
			e.t.Fatal(err)
		}
		lector = bytes.NewReader(b)
	} else {
		lector = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(metodo, e.server.URL+ruta, lector)
	if err != nil {
		e.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	return resp
}

// registrarYIniciarSesion crea una cuenta de cliente normal (no
// administrador) por las rutas públicas reales y devuelve su token —
// desde que carrito y checkout exigen sesión iniciada, es lo primero que
// necesita casi cualquier prueba de este archivo. Registra su propia
// limpieza.
func (e *entornoIntegracion) registrarYIniciarSesion(email string) dto.LoginResponse {
	e.t.Helper()
	respRegistro := e.peticionJSON(http.MethodPost, "/api/auth/registro", dto.RegistroRequest{
		Nombre: "Cliente de prueba", Email: email, Contrasena: "claveSegura123",
	}, "")
	if respRegistro.StatusCode != http.StatusCreated {
		e.t.Fatalf("registro: esperaba 201, obtuve %d", respRegistro.StatusCode)
	}
	respRegistro.Body.Close()
	e.t.Cleanup(func() {
		e.pool.Exec(context.Background(), `DELETE FROM usuarios WHERE email=$1`, email)
	})

	respLogin := e.peticionJSON(http.MethodPost, "/api/auth/login", dto.LoginRequest{
		Email: email, Contrasena: "claveSegura123",
	}, "")
	if respLogin.StatusCode != http.StatusOK {
		e.t.Fatalf("login: esperaba 200, obtuve %d", respLogin.StatusCode)
	}
	return decodificar[dto.LoginResponse](e.t, respLogin)
}

func decodificar[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	defer resp.Body.Close()
	var v T
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		t.Fatalf("decodificar respuesta: %v", err)
	}
	return v
}

// TestRouter_CatalogoCarritoYCheckout recorre, a través de HTTP real y
// Postgres real, el mismo camino feliz que ya se probó con dobles en
// aplicacion/checkout_test.go — la diferencia es que aquí se comprueba
// que el router, los handlers, la (de)serialización JSON y el SQL real
// encajan entre sí, no solo la lógica del caso de uso.
func TestRouter_CatalogoCarritoYCheckout(t *testing.T) {
	e := nuevoEntornoIntegracion(t, nil)
	variante := e.crearCategoriaProductoVariante(10)
	sufijo := string(entidades.NuevoUsuarioID())
	login := e.registrarYIniciarSesion("catalogo-carrito-" + sufijo + "@example.com")

	respCategorias := e.peticionJSON(http.MethodGet, "/api/categorias", nil, "")
	if respCategorias.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/categorias: esperaba 200, obtuve %d", respCategorias.StatusCode)
	}
	respCategorias.Body.Close()

	respCarrito := e.peticionJSON(http.MethodPost, "/api/carrito", nil, login.Token)
	if respCarrito.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/carrito: esperaba 201, obtuve %d", respCarrito.StatusCode)
	}
	carrito := decodificar[dto.CarritoResponse](t, respCarrito)

	respItem := e.peticionJSON(http.MethodPost, "/api/carrito/"+carrito.ID+"/items",
		dto.AgregarItemRequest{VarianteID: string(variante.ID), Cantidad: 3}, login.Token)
	if respItem.StatusCode != http.StatusOK {
		t.Fatalf("POST items: esperaba 200, obtuve %d", respItem.StatusCode)
	}
	respItem.Body.Close()

	respCheckout := e.peticionJSON(http.MethodPost, "/api/checkout", dto.IniciarCheckoutRequest{
		CarritoID: carrito.ID, EmailContacto: "integracion@example.com",
		DireccionEnvio: dto.DireccionEnvioDTO{NombreDestinatario: "Cliente", Linea1: "Calle 1", Ciudad: "X", Pais: "US"},
	}, login.Token)
	if respCheckout.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/checkout: esperaba 201, obtuve %d", respCheckout.StatusCode)
	}
	salida := decodificar[dto.IniciarCheckoutResponse](t, respCheckout)

	if salida.Pedido.TotalCentavos != 4500 { // 1500 * 3
		t.Fatalf("total esperado 4500, obtuve %d", salida.Pedido.TotalCentavos)
	}
	if salida.Pedido.Estado != "pendiente" {
		t.Fatalf("estado esperado pendiente, obtuve %q", salida.Pedido.Estado)
	}
	if salida.ClienteSecreto == "" {
		t.Fatal("se esperaba un cliente secreto no vacío")
	}

	t.Cleanup(func() {
		bg := context.Background()
		e.pool.Exec(bg, `DELETE FROM pagos WHERE pedido_id=$1`, salida.Pedido.ID)
		e.pool.Exec(bg, `DELETE FROM movimientos_inventario WHERE pedido_id=$1`, salida.Pedido.ID)
		e.pool.Exec(bg, `DELETE FROM pedidos WHERE id=$1`, salida.Pedido.ID)
		e.pool.Exec(bg, `DELETE FROM items_carrito WHERE carrito_id=$1`, carrito.ID)
		e.pool.Exec(bg, `DELETE FROM carritos WHERE id=$1`, carrito.ID)
	})
}

// TestRouter_RutasAdminExigenAutenticacionYRolAdmin comprueba, contra el
// router real (no contra el middleware en aislamiento), la cadena
// Autenticacion + RequerirAdmin que protege /api/admin/: sin token, con
// token de un cliente normal, y con token de un administrador de verdad.
func TestRouter_RutasAdminExigenAutenticacionYRolAdmin(t *testing.T) {
	e := nuevoEntornoIntegracion(t, nil)
	sufijo := string(entidades.NuevoUsuarioID())

	// Sin token: 401.
	peticionCategoria := dto.CategoriaRequest{Nombre: "Cat admin", Slug: "cat-admin-" + sufijo}
	respSinToken := e.peticionJSON(http.MethodPost, "/api/admin/categorias", peticionCategoria, "")
	if respSinToken.StatusCode != http.StatusUnauthorized {
		t.Fatalf("sin token: esperaba 401, obtuve %d", respSinToken.StatusCode)
	}
	respSinToken.Body.Close()

	// Un cliente normal, registrado por la ruta pública: 403.
	emailCliente := "cliente-" + sufijo + "@example.com"
	respRegistro := e.peticionJSON(http.MethodPost, "/api/auth/registro", dto.RegistroRequest{
		Nombre: "Cliente Normal", Email: emailCliente, Contrasena: "claveSegura123",
	}, "")
	if respRegistro.StatusCode != http.StatusCreated {
		t.Fatalf("registro: esperaba 201, obtuve %d", respRegistro.StatusCode)
	}
	respRegistro.Body.Close()
	t.Cleanup(func() {
		e.pool.Exec(context.Background(), `DELETE FROM usuarios WHERE email=$1`, emailCliente)
	})

	respLoginCliente := e.peticionJSON(http.MethodPost, "/api/auth/login", dto.LoginRequest{
		Email: emailCliente, Contrasena: "claveSegura123",
	}, "")
	loginCliente := decodificar[dto.LoginResponse](t, respLoginCliente)

	respClienteAdmin := e.peticionJSON(http.MethodPost, "/api/admin/categorias", peticionCategoria, loginCliente.Token)
	if respClienteAdmin.StatusCode != http.StatusForbidden {
		t.Fatalf("cliente normal contra ruta admin: esperaba 403, obtuve %d", respClienteAdmin.StatusCode)
	}
	respClienteAdmin.Body.Close()

	// Un administrador de verdad: se registra igual y luego se promueve
	// directamente en la base de datos (no hay ruta HTTP para
	// autopromoverse a administrador — sería un agujero de seguridad
	// evidente). 201.
	emailAdmin := "admin-" + sufijo + "@example.com"
	respRegistroAdmin := e.peticionJSON(http.MethodPost, "/api/auth/registro", dto.RegistroRequest{
		Nombre: "Admin de Prueba", Email: emailAdmin, Contrasena: "claveSegura123",
	}, "")
	if respRegistroAdmin.StatusCode != http.StatusCreated {
		t.Fatalf("registro admin: esperaba 201, obtuve %d", respRegistroAdmin.StatusCode)
	}
	respRegistroAdmin.Body.Close()
	t.Cleanup(func() {
		e.pool.Exec(context.Background(), `DELETE FROM usuarios WHERE email=$1`, emailAdmin)
	})
	if _, err := e.pool.Exec(context.Background(),
		`UPDATE usuarios SET rol='administrador' WHERE email=$1`, emailAdmin); err != nil {
		t.Fatal(err)
	}

	respLoginAdmin := e.peticionJSON(http.MethodPost, "/api/auth/login", dto.LoginRequest{
		Email: emailAdmin, Contrasena: "claveSegura123",
	}, "")
	loginAdmin := decodificar[dto.LoginResponse](t, respLoginAdmin)
	if loginAdmin.Usuario.Rol != "administrador" {
		t.Fatalf("el usuario promovido debería iniciar sesión con rol administrador, obtuve %q", loginAdmin.Usuario.Rol)
	}

	respAdminOK := e.peticionJSON(http.MethodPost, "/api/admin/categorias", peticionCategoria, loginAdmin.Token)
	if respAdminOK.StatusCode != http.StatusCreated {
		t.Fatalf("administrador contra ruta admin: esperaba 201, obtuve %d", respAdminOK.StatusCode)
	}
	categoriaCreada := decodificar[dto.CategoriaResponse](t, respAdminOK)
	t.Cleanup(func() {
		e.pool.Exec(context.Background(), `DELETE FROM categorias WHERE id=$1`, categoriaCreada.ID)
	})
}

// TestRouter_CarritoYCheckoutExigenSesion comprueba, contra el router
// real, que comprar como invitado (sin cuenta) ya NO está permitido:
// ninguna de las rutas de carrito ni /api/checkout debería aceptar una
// petición sin un JWT válido. Es la contraparte de
// TestRouter_CatalogoCarritoYCheckout (que prueba el camino CON sesión).
func TestRouter_CarritoYCheckoutExigenSesion(t *testing.T) {
	e := nuevoEntornoIntegracion(t, nil)

	casos := []struct {
		nombre string
		metodo string
		ruta   string
		cuerpo any
	}{
		{"crear carrito", http.MethodPost, "/api/carrito", nil},
		{"obtener carrito", http.MethodGet, "/api/carrito/cualquier-id", nil},
		{"agregar item", http.MethodPost, "/api/carrito/cualquier-id/items", dto.AgregarItemRequest{}},
		{"actualizar cantidad", http.MethodPut, "/api/carrito/cualquier-id/items/cualquier-variante", dto.ActualizarCantidadRequest{}},
		{"quitar item", http.MethodDelete, "/api/carrito/cualquier-id/items/cualquier-variante", nil},
		{"iniciar checkout", http.MethodPost, "/api/checkout", dto.IniciarCheckoutRequest{}},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			resp := e.peticionJSON(c.metodo, c.ruta, c.cuerpo, "")
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("%s sin token: esperaba 401, obtuve %d", c.nombre, resp.StatusCode)
			}
		})
	}
}

// TestRouter_WebhookActualizaElPedidoAPagado dispara POST
// /api/webhooks/stripe contra el router real con la pasarela sustituida
// por un doble que simula un "pago exitoso" ya verificado, y comprueba
// que el pedido consultado por HTTP después queda "pagado" — la prueba de
// que WebhookHandler, ProcesarWebhookPago y Postgres real encajan.
func TestRouter_WebhookActualizaElPedidoAPagado(t *testing.T) {
	pasarela := &pasarelaFalsa{}
	e := nuevoEntornoIntegracion(t, pasarela)
	variante := e.crearCategoriaProductoVariante(5)
	sufijo := string(entidades.NuevoUsuarioID())
	login := e.registrarYIniciarSesion("webhook-integ-" + sufijo + "@example.com")

	respCarrito := e.peticionJSON(http.MethodPost, "/api/carrito", nil, login.Token)
	carrito := decodificar[dto.CarritoResponse](t, respCarrito)
	e.peticionJSON(http.MethodPost, "/api/carrito/"+carrito.ID+"/items",
		dto.AgregarItemRequest{VarianteID: string(variante.ID), Cantidad: 1}, login.Token).Body.Close()

	respCheckout := e.peticionJSON(http.MethodPost, "/api/checkout", dto.IniciarCheckoutRequest{
		CarritoID: carrito.ID, EmailContacto: "webhook-integ@example.com",
		DireccionEnvio: dto.DireccionEnvioDTO{NombreDestinatario: "Cliente", Linea1: "Calle 1", Ciudad: "X", Pais: "US"},
	}, login.Token)
	salida := decodificar[dto.IniciarCheckoutResponse](t, respCheckout)
	t.Cleanup(func() {
		bg := context.Background()
		e.pool.Exec(bg, `DELETE FROM pagos WHERE pedido_id=$1`, salida.Pedido.ID)
		e.pool.Exec(bg, `DELETE FROM movimientos_inventario WHERE pedido_id=$1`, salida.Pedido.ID)
		e.pool.Exec(bg, `DELETE FROM pedidos WHERE id=$1`, salida.Pedido.ID)
		e.pool.Exec(bg, `DELETE FROM items_carrito WHERE carrito_id=$1`, carrito.ID)
		e.pool.Exec(bg, `DELETE FROM carritos WHERE id=$1`, carrito.ID)
	})

	pasarela.evento = puertos.EventoPago{
		ID:   "evt_integ_" + string(entidades.NuevoPedidoID()),
		Tipo: puertos.EventoPagoExitoso, ReferenciaProveedor: "pi_integ_" + string(salida.Pedido.ID),
	}
	t.Cleanup(func() {
		e.pool.Exec(context.Background(), `DELETE FROM eventos_webhook WHERE id=$1`, pasarela.evento.ID)
	})

	respWebhook := e.peticionJSON(http.MethodPost, "/api/webhooks/stripe", struct{}{}, "")
	if respWebhook.StatusCode != http.StatusOK {
		t.Fatalf("webhook: esperaba 200, obtuve %d", respWebhook.StatusCode)
	}
	respWebhook.Body.Close()

	respPedido := e.peticionJSON(http.MethodGet, "/api/pedidos/"+salida.Pedido.ID, nil, "")
	pedidoFinal := decodificar[dto.PedidoResponse](t, respPedido)
	if pedidoFinal.Estado != "pagado" {
		t.Fatalf("estado esperado pagado tras el webhook, obtuve %q", pedidoFinal.Estado)
	}
}
