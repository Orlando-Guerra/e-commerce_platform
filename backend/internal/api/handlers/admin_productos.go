package handlers

import (
	"net/http"

	"ecommerce/backend/internal/api/dto"
	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio/entidades"
)

// AdminProductosHandler agrupa el CRUD de productos del panel de
// administración. Todas las rutas que lo usan van protegidas por los
// middlewares Autenticacion + RequerirAdmin (ver main.go).
//
// Los campos se llaman "Caso*" (y no, por ejemplo, "Crear") porque en Go
// un método y un campo del mismo struct no pueden compartir nombre — y
// los métodos de abajo sí se llaman Crear, Actualizar, Eliminar.
type AdminProductosHandler struct {
	CasoCrear      aplicacion.CrearProducto
	CasoActualizar aplicacion.ActualizarProducto
	CasoEliminar   aplicacion.EliminarProducto
}

// Crear atiende POST /api/admin/productos.
func (h AdminProductosHandler) Crear(w http.ResponseWriter, r *http.Request) {
	var peticion dto.ProductoRequest
	if !decodificarJSON(w, r, &peticion) {
		return
	}

	producto, err := h.CasoCrear.Ejecutar(r.Context(), aplicacion.CrearProductoEntrada{
		CategoriaID: entidades.CategoriaID(peticion.CategoriaID),
		Nombre:      peticion.Nombre,
		Descripcion: peticion.Descripcion,
		ImagenURL:   peticion.ImagenURL,
		Variantes:   aVariantesEntrada(peticion.Variantes),
	})
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusCreated, dto.DesdeProducto(*producto))
}

// Actualizar atiende PUT /api/admin/productos/{id}.
func (h AdminProductosHandler) Actualizar(w http.ResponseWriter, r *http.Request) {
	id := entidades.ProductoID(r.PathValue("id"))

	var peticion dto.ProductoRequest
	if !decodificarJSON(w, r, &peticion) {
		return
	}

	producto, err := h.CasoActualizar.Ejecutar(r.Context(), aplicacion.ActualizarProductoEntrada{
		ID:          id,
		CategoriaID: entidades.CategoriaID(peticion.CategoriaID),
		Nombre:      peticion.Nombre,
		Descripcion: peticion.Descripcion,
		ImagenURL:   peticion.ImagenURL,
		Variantes:   aVariantesEntrada(peticion.Variantes),
	})
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.DesdeProducto(*producto))
}

// Eliminar atiende DELETE /api/admin/productos/{id}.
func (h AdminProductosHandler) Eliminar(w http.ResponseWriter, r *http.Request) {
	id := entidades.ProductoID(r.PathValue("id"))

	if err := h.CasoEliminar.Ejecutar(r.Context(), id); err != nil {
		manejarError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func aVariantesEntrada(variantes []dto.VarianteRequest) []aplicacion.VarianteEntrada {
	resultado := make([]aplicacion.VarianteEntrada, len(variantes))
	for i, v := range variantes {
		resultado[i] = aplicacion.VarianteEntrada{
			ID:             entidades.VarianteID(v.ID),
			SKU:            v.SKU,
			Talla:          v.Talla,
			Color:          v.Color,
			PrecioCentavos: entidades.Centavos(v.PrecioCentavos),
		}
	}
	return resultado
}
