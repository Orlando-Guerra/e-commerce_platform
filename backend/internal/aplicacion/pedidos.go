package aplicacion

import (
	"context"
	"strings"

	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// ObtenerPedido consulta un pedido por su ID.
type ObtenerPedido struct {
	Pedidos puertos.RepositorioPedidos
}

func (c ObtenerPedido) Ejecutar(ctx context.Context, id entidades.PedidoID) (*entidades.Pedido, error) {
	return c.Pedidos.ObtenerPorID(ctx, id)
}

// BuscarPedidoInvitado consulta un pedido por número de pedido + email de
// contacto — la forma en que un comprador SIN cuenta (invitado, decisión
// de la Fase 0) puede ver el estado de su compra sin haber iniciado
// sesión nunca.
type BuscarPedidoInvitado struct {
	Pedidos puertos.RepositorioPedidos
}

type BuscarPedidoInvitadoEntrada struct {
	NumeroPedido string
	Email        string
}

func (c BuscarPedidoInvitado) Ejecutar(ctx context.Context, entrada BuscarPedidoInvitadoEntrada) (*entidades.Pedido, error) {
	numero := strings.TrimSpace(entrada.NumeroPedido)
	email := strings.TrimSpace(entrada.Email)
	return c.Pedidos.ObtenerPorNumeroYEmail(ctx, numero, email)
}
