package handlers

import (
	"log"
	"net/http"

	"ecommerce/backend/internal/api/dto"
	"ecommerce/backend/internal/api/middleware"
	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
	"ecommerce/backend/internal/infraestructura/pagos"
)

// CheckoutHandler agrupa el endpoint de iniciar checkout y la consulta de
// pedidos.
type CheckoutHandler struct {
	CasoIniciar        aplicacion.IniciarCheckout
	CasoObtenerPedido  aplicacion.ObtenerPedido
	CasoBuscarInvitado aplicacion.BuscarPedidoInvitado
	// CasoListarMisPedidos reutiliza el MISMO caso de uso que el listado
	// de administración (aplicacion.ListarPedidos) — la diferencia entre
	// "todos los pedidos" (admin) y "solo los míos" (este handler) es
	// solo el filtro que se le pasa, nunca el código que ejecuta la
	// consulta. Ver MisPedidos más abajo.
	CasoListarMisPedidos aplicacion.ListarPedidos

	// CasoProcesarWebhook y Simulado solo se usan cuando no hay una cuenta
	// real de Stripe configurada (ver composicion.ConstruirRouter): en vez
	// de esperar un webhook real que nunca va a llegar, este mismo handler
	// sintetiza uno y lo procesa con el MISMO caso de uso que usaría un
	// webhook de verdad — así el pedido llega a "pagado" siguiendo
	// exactamente la misma lógica de negocio (incluida la notificación por
	// correo), sin duplicar nada. Con Stripe real configurado, Simulado
	// queda en false y este campo ni se usa.
	CasoProcesarWebhook aplicacion.ProcesarWebhookPago
	Simulado            bool
}

// Iniciar atiende POST /api/checkout. Exige sesión iniciada (ver
// middleware.Autenticacion en composicion.ConstruirRouter) — el pedido
// siempre se asocia al usuario autenticado; comprar como invitado no está
// permitido.
func (h CheckoutHandler) Iniciar(w http.ResponseWriter, r *http.Request) {
	var peticion dto.IniciarCheckoutRequest
	if !decodificarJSON(w, r, &peticion) {
		return
	}

	var usuarioID *entidades.UsuarioID
	if claims, ok := middleware.ClaimsDesdeContexto(r.Context()); ok {
		usuarioID = &claims.UsuarioID
	}

	salida, err := h.CasoIniciar.Ejecutar(r.Context(), aplicacion.IniciarCheckoutEntrada{
		CarritoID:      entidades.CarritoID(peticion.CarritoID),
		UsuarioID:      usuarioID,
		EmailContacto:  peticion.EmailContacto,
		DireccionEnvio: peticion.DireccionEnvio.AEntidad(),
	})
	if err != nil {
		manejarError(w, err)
		return
	}

	pedido := salida.Pedido

	if h.Simulado {
		// Se busca la referencia del intento de pago recién creado por su
		// propio Pago (no por salida.ClienteSecreto, que es solo del
		// cliente y nunca se guarda) — ObtenerPedido más abajo ya trae el
		// pedido actualizado; la referencia se reconstruye igual que la
		// arma pagos.Simulada.CrearIntentoDePago.
		referencia := "pi_simulado_" + string(pedido.ID)
		payload := pagos.ConstruirPayloadSimulado(referencia)
		if err := h.CasoProcesarWebhook.Ejecutar(r.Context(), payload, ""); err != nil {
			// No se hace fallar la respuesta por esto: el pedido ya se
			// creó y quedó "pendiente" con su reserva de stock intacta —
			// el cliente puede seguir viéndolo y reintentando. Se registra
			// para poder diagnosticarlo (ej. si el pedido venció justo en
			// ese instante).
			log.Printf("pago simulado: no se pudo procesar el pedido %s: %v", pedido.NumeroPedido, err)
		} else if actualizado, err := h.CasoObtenerPedido.Ejecutar(r.Context(), pedido.ID); err == nil {
			pedido = *actualizado
		}
	}

	escribirJSON(w, http.StatusCreated, dto.IniciarCheckoutResponse{
		Pedido:         dto.DesdePedido(pedido),
		ClienteSecreto: salida.ClienteSecreto,
	})
}

// ObtenerPedido atiende GET /api/pedidos/{id}.
func (h CheckoutHandler) ObtenerPedido(w http.ResponseWriter, r *http.Request) {
	id := entidades.PedidoID(r.PathValue("id"))

	pedido, err := h.CasoObtenerPedido.Ejecutar(r.Context(), id)
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.DesdePedido(*pedido))
}

// MisPedidos atiende GET /api/mis-pedidos. Exige sesión iniciada (ver
// middleware.Autenticacion en composicion.ConstruirRouter) — el usuario
// SIEMPRE sale de las claims del JWT, nunca de un parámetro de la
// petición: así nadie puede pedir "los pedidos del usuario X" cambiando
// un query string, solo puede ver los suyos.
func (h CheckoutHandler) MisPedidos(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsDesdeContexto(r.Context())
	if !ok {
		escribirError(w, http.StatusUnauthorized, "falta el token de autenticación")
		return
	}

	pagina, err := h.CasoListarMisPedidos.Ejecutar(r.Context(), puertos.FiltroPedidos{
		UsuarioID: &claims.UsuarioID,
		Limite:    50,
	})
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.DesdePaginaPedidos(pagina))
}

// BuscarInvitado atiende GET /api/pedidos/buscar?numero=...&email=...: la
// forma en que un comprador sin cuenta consulta su pedido (decisión de la
// Fase 0).
func (h CheckoutHandler) BuscarInvitado(w http.ResponseWriter, r *http.Request) {
	numero := r.URL.Query().Get("numero")
	email := r.URL.Query().Get("email")

	pedido, err := h.CasoBuscarInvitado.Ejecutar(r.Context(), aplicacion.BuscarPedidoInvitadoEntrada{
		NumeroPedido: numero,
		Email:        email,
	})
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.DesdePedido(*pedido))
}
