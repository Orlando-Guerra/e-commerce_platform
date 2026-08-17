package handlers

import (
	"net/http"

	"ecommerce/backend/internal/api/dto"
	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio/entidades"
)

// AdminCategoriasHandler agrupa el CRUD de categorías del panel de
// administración.
type AdminCategoriasHandler struct {
	CasoCrear      aplicacion.CrearCategoria
	CasoActualizar aplicacion.ActualizarCategoria
	CasoEliminar   aplicacion.EliminarCategoria
}

// Crear atiende POST /api/admin/categorias.
func (h AdminCategoriasHandler) Crear(w http.ResponseWriter, r *http.Request) {
	var peticion dto.CategoriaRequest
	if !decodificarJSON(w, r, &peticion) {
		return
	}

	categoria, err := h.CasoCrear.Ejecutar(r.Context(), aplicacion.CrearCategoriaEntrada{
		Nombre:      peticion.Nombre,
		Slug:        peticion.Slug,
		Descripcion: peticion.Descripcion,
	})
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusCreated, dto.DesdeCategoria(*categoria))
}

// Actualizar atiende PUT /api/admin/categorias/{id}.
func (h AdminCategoriasHandler) Actualizar(w http.ResponseWriter, r *http.Request) {
	id := entidades.CategoriaID(r.PathValue("id"))

	var peticion dto.CategoriaRequest
	if !decodificarJSON(w, r, &peticion) {
		return
	}

	categoria, err := h.CasoActualizar.Ejecutar(r.Context(), aplicacion.ActualizarCategoriaEntrada{
		ID:          id,
		Nombre:      peticion.Nombre,
		Slug:        peticion.Slug,
		Descripcion: peticion.Descripcion,
	})
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.DesdeCategoria(*categoria))
}

// Eliminar atiende DELETE /api/admin/categorias/{id}.
func (h AdminCategoriasHandler) Eliminar(w http.ResponseWriter, r *http.Request) {
	id := entidades.CategoriaID(r.PathValue("id"))

	if err := h.CasoEliminar.Ejecutar(r.Context(), id); err != nil {
		manejarError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
