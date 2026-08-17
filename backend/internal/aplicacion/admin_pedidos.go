package aplicacion

import (
	"context"
	"fmt"

	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// ListarPedidos es el caso de uso del listado de pedidos del panel de
// administración, con filtros por estado y fecha (paginado por cursor).
type ListarPedidos struct {
	Pedidos puertos.RepositorioPedidos
}

func (c ListarPedidos) Ejecutar(ctx context.Context, filtro puertos.FiltroPedidos) (puertos.PaginaPedidos, error) {
	return c.Pedidos.Listar(ctx, filtro)
}

// estadosCambiablesManualmente son los ÚNICOS estados a los que un
// administrador puede mover un pedido a mano, desde el panel. No incluye
// "pagado" ni "reembolsado" A PROPÓSITO: esos dos estados son
// responsabilidad exclusiva del webhook de Stripe (ver docs/PAGOS.md,
// regla 2) — permitir que un admin los marque a mano desde la interfaz
// abriría una puerta trasera para "confirmar" pagos que nunca ocurrieron
// de verdad. Tampoco incluye "cancelado": esa transición la dispara el
// propio cliente (antes de pagar) o el job de reservas vencidas (Fase 6),
// no una decisión manual del panel.
var estadosCambiablesManualmente = map[entidades.EstadoPedido]bool{
	entidades.PedidoPreparando: true,
	entidades.PedidoEnviado:    true,
	entidades.PedidoEntregado:  true,
}

// CambiarEstadoPedido es el caso de uso detrás de "marcar como enviado",
// etc. en el panel de administración.
type CambiarEstadoPedido struct {
	Pedidos puertos.RepositorioPedidos
}

type CambiarEstadoPedidoEntrada struct {
	ID          entidades.PedidoID
	NuevoEstado entidades.EstadoPedido
}

func (c CambiarEstadoPedido) Ejecutar(ctx context.Context, entrada CambiarEstadoPedidoEntrada) (*entidades.Pedido, error) {
	if !estadosCambiablesManualmente[entrada.NuevoEstado] {
		return nil, fmt.Errorf("un administrador no puede cambiar manualmente un pedido a %q: %w",
			entrada.NuevoEstado, dominio.ErrTransicionInvalida)
	}

	pedido, err := c.Pedidos.ObtenerPorID(ctx, entrada.ID)
	if err != nil {
		return nil, err
	}

	// CambiarEstado (Fase 2) sigue siendo quien decide si la transición
	// es válida desde el estado ACTUAL del pedido (ej. no se puede pasar
	// a "enviado" si todavía está "pendiente") — esta lista solo acota
	// A QUÉ estados puede apuntar un admin, no valida el origen.
	if err := pedido.CambiarEstado(entrada.NuevoEstado); err != nil {
		return nil, err
	}

	if err := c.Pedidos.Guardar(ctx, pedido); err != nil {
		return nil, err
	}
	return pedido, nil
}
