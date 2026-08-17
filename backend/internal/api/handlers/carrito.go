package handlers

import (
	"net/http"

	"ecommerce/backend/internal/api/dto"
	"ecommerce/backend/internal/api/middleware"
	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio/entidades"
)

// CarritoHandler agrupa los endpoints del carrito. Exigen sesión iniciada
// (ver middleware.Autenticacion en composicion.ConstruirRouter) — comprar
// como invitado, sin cuenta, no está permitido; el carrito nuevo siempre
// se asocia al usuario autenticado.
type CarritoHandler struct {
	CasoCrear              aplicacion.CrearCarrito
	CasoObtener            aplicacion.ObtenerCarrito
	CasoAgregarItem        aplicacion.AgregarItemCarrito
	CasoActualizarCantidad aplicacion.ActualizarCantidadCarrito
	CasoQuitarItem         aplicacion.QuitarItemCarrito
}

// Crear atiende POST /api/carrito.
func (h CarritoHandler) Crear(w http.ResponseWriter, r *http.Request) {
	var usuarioID *entidades.UsuarioID
	if claims, ok := middleware.ClaimsDesdeContexto(r.Context()); ok {
		usuarioID = &claims.UsuarioID
	}

	carrito, err := h.CasoCrear.Ejecutar(r.Context(), usuarioID)
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusCreated, dto.DesdeCarrito(*carrito))
}

// Obtener atiende GET /api/carrito/{id}.
func (h CarritoHandler) Obtener(w http.ResponseWriter, r *http.Request) {
	id := entidades.CarritoID(r.PathValue("id"))

	carrito, err := h.CasoObtener.Ejecutar(r.Context(), id)
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.DesdeCarrito(*carrito))
}

// AgregarItem atiende POST /api/carrito/{id}/items.
func (h CarritoHandler) AgregarItem(w http.ResponseWriter, r *http.Request) {
	id := entidades.CarritoID(r.PathValue("id"))

	var peticion dto.AgregarItemRequest
	if !decodificarJSON(w, r, &peticion) {
		return
	}

	carrito, err := h.CasoAgregarItem.Ejecutar(r.Context(), aplicacion.AgregarItemCarritoEntrada{
		CarritoID:  id,
		VarianteID: entidades.VarianteID(peticion.VarianteID),
		Cantidad:   peticion.Cantidad,
	})
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.DesdeCarrito(*carrito))
}

// ActualizarCantidad atiende PUT /api/carrito/{id}/items/{varianteId}.
func (h CarritoHandler) ActualizarCantidad(w http.ResponseWriter, r *http.Request) {
	id := entidades.CarritoID(r.PathValue("id"))
	varianteID := entidades.VarianteID(r.PathValue("varianteId"))

	var peticion dto.ActualizarCantidadRequest
	if !decodificarJSON(w, r, &peticion) {
		return
	}

	carrito, err := h.CasoActualizarCantidad.Ejecutar(r.Context(), aplicacion.ActualizarCantidadCarritoEntrada{
		CarritoID:  id,
		VarianteID: varianteID,
		Cantidad:   peticion.Cantidad,
	})
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.DesdeCarrito(*carrito))
}

// QuitarItem atiende DELETE /api/carrito/{id}/items/{varianteId}.
func (h CarritoHandler) QuitarItem(w http.ResponseWriter, r *http.Request) {
	id := entidades.CarritoID(r.PathValue("id"))
	varianteID := entidades.VarianteID(r.PathValue("varianteId"))

	carrito, err := h.CasoQuitarItem.Ejecutar(r.Context(), aplicacion.QuitarItemCarritoEntrada{
		CarritoID:  id,
		VarianteID: varianteID,
	})
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.DesdeCarrito(*carrito))
}
