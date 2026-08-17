package handlers

import (
	"net/http"
	"strconv"
	"time"

	"ecommerce/backend/internal/api/dto"
	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// AdminPedidosHandler agrupa el listado y el cambio de estado de pedidos
// del panel de administración.
type AdminPedidosHandler struct {
	CasoListar        aplicacion.ListarPedidos
	CasoCambiarEstado aplicacion.CambiarEstadoPedido
}

// Listar atiende GET /api/admin/pedidos, con filtros opcionales por query
// string: ?estado=...&desde=2026-01-01&hasta=2026-12-31&cursor=...&limite=...
func (h AdminPedidosHandler) Listar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	filtro := puertos.FiltroPedidos{Cursor: q.Get("cursor")}

	if v := q.Get("estado"); v != "" {
		estado := entidades.EstadoPedido(v)
		filtro.Estado = &estado
	}
	if v := q.Get("desde"); v != "" {
		desde, err := time.Parse("2006-01-02", v)
		if err != nil {
			escribirError(w, http.StatusBadRequest, "desde debe tener el formato AAAA-MM-DD")
			return
		}
		filtro.Desde = &desde
	}
	if v := q.Get("hasta"); v != "" {
		hasta, err := time.Parse("2006-01-02", v)
		if err != nil {
			escribirError(w, http.StatusBadRequest, "hasta debe tener el formato AAAA-MM-DD")
			return
		}
		// Se interpreta "hasta" como el final de ese día: sin esto,
		// "hasta=2026-03-05" excluiría todos los pedidos creados durante
		// ese mismo día (medianoche es el único instante que cumpliría
		// "<= 2026-03-05T00:00:00").
		finDelDia := hasta.Add(24*time.Hour - time.Nanosecond)
		filtro.Hasta = &finDelDia
	}
	if v := q.Get("limite"); v != "" {
		if limite, err := strconv.Atoi(v); err == nil {
			filtro.Limite = limite
		}
	}

	pagina, err := h.CasoListar.Ejecutar(r.Context(), filtro)
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.DesdePaginaPedidos(pagina))
}

// CambiarEstado atiende PUT /api/admin/pedidos/{id}/estado.
func (h AdminPedidosHandler) CambiarEstado(w http.ResponseWriter, r *http.Request) {
	id := entidades.PedidoID(r.PathValue("id"))

	var peticion dto.CambiarEstadoRequest
	if !decodificarJSON(w, r, &peticion) {
		return
	}

	pedido, err := h.CasoCambiarEstado.Ejecutar(r.Context(), aplicacion.CambiarEstadoPedidoEntrada{
		ID:          id,
		NuevoEstado: entidades.EstadoPedido(peticion.Estado),
	})
	if err != nil {
		manejarError(w, err)
		return
	}

	escribirJSON(w, http.StatusOK, dto.DesdePedido(*pedido))
}
