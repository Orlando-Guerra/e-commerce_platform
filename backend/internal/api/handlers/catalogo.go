package handlers

import (
	"net/http"
	"strconv"

	"ecommerce/backend/internal/api/dto"
	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// CatalogoHandler agrupa los endpoints PÚBLICOS del catálogo: nadie
// necesita iniciar sesión para consultarlos.
type CatalogoHandler struct {
	ListarProductos        aplicacion.ListarProductos
	ObtenerProducto        aplicacion.ObtenerProducto
	ListarCategorias       aplicacion.ListarCategorias
	ObtenerVarianteDetalle aplicacion.ObtenerVarianteDetalle
}

// Productos atiende GET /api/productos con filtros y paginación por
// cursor, todos opcionales, vía query string:
//
//	?categoria_id=...&precio_min=...&precio_max=...&q=...&cursor=...&limite=...
func (h CatalogoHandler) Productos(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	filtro := puertos.FiltroProductos{
		Busqueda: q.Get("q"),
		Cursor:   q.Get("cursor"),
	}

	if v := q.Get("categoria_id"); v != "" {
		id := entidades.CategoriaID(v)
		filtro.CategoriaID = &id
	}
	if v := q.Get("precio_min"); v != "" {
		centavos, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			escribirError(w, http.StatusBadRequest, "precio_min debe ser un número entero de centavos")
			return
		}
		valor := entidades.Centavos(centavos)
		filtro.PrecioMinimo = &valor
	}
	if v := q.Get("precio_max"); v != "" {
		centavos, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			escribirError(w, http.StatusBadRequest, "precio_max debe ser un número entero de centavos")
			return
		}
		valor := entidades.Centavos(centavos)
		filtro.PrecioMaximo = &valor
	}
	if v := q.Get("limite"); v != "" {
		limite, err := strconv.Atoi(v)
		if err != nil {
			escribirError(w, http.StatusBadRequest, "limite debe ser un número entero")
			return
		}
		filtro.Limite = limite
	}

	pagina, err := h.ListarProductos.Ejecutar(r.Context(), filtro)
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.DesdePagina(pagina))
}

// Producto atiende GET /api/productos/{id}.
func (h CatalogoHandler) Producto(w http.ResponseWriter, r *http.Request) {
	id := entidades.ProductoID(r.PathValue("id"))

	producto, err := h.ObtenerProducto.Ejecutar(r.Context(), id)
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.DesdeProducto(*producto))
}

// Categorias atiende GET /api/categorias.
func (h CatalogoHandler) Categorias(w http.ResponseWriter, r *http.Request) {
	categorias, err := h.ListarCategorias.Ejecutar(r.Context())
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.DesdeCategorias(categorias))
}

// VarianteDetalle atiende GET /api/variantes/{id} — lo que necesita el
// frontend para mostrar una línea del carrito con nombre, imagen y precio
// actuales (el carrito en sí no los guarda, ver entidades.Carrito).
func (h CatalogoHandler) VarianteDetalle(w http.ResponseWriter, r *http.Request) {
	id := entidades.VarianteID(r.PathValue("id"))

	detalle, err := h.ObtenerVarianteDetalle.Ejecutar(r.Context(), id)
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.DesdeVarianteDetalle(detalle.Variante, detalle.NombreProducto, detalle.ImagenURL))
}
