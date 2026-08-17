package aplicacion

import (
	"context"
	"log"

	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// LiberarReservasVencidas es el caso de uso detrás del job en segundo
// plano de la Fase 6: busca pedidos "pendiente" cuya reserva de stock ya
// venció (el cliente nunca completó el pago dentro de los 15 minutos,
// ver aplicacion/checkout.go), los cancela, y libera su stock reservado
// de vuelta a "disponible".
//
// Sin este job, cada carrito abandonado dejaría su stock reservado PARA
// SIEMPRE — el "disponible" del catálogo iría bajando con cada checkout
// que alguien empieza y no termina, aunque nunca se haya cobrado nada,
// hasta que en algún momento parecería que no queda stock de productos
// que en realidad nadie compró.
type LiberarReservasVencidas struct {
	Pedidos    puertos.RepositorioPedidos
	Inventario puertos.RepositorioInventario
	Reloj      puertos.Reloj
}

// Ejecutar procesa todos los pedidos vencidos encontrados en esta pasada,
// y devuelve cuántos se liberaron con éxito. Un error al procesar UN
// pedido no aborta el resto — el job sigue con los demás y los reintenta
// en la siguiente pasada (se ejecuta periódicamente, ver main.go).
func (c LiberarReservasVencidas) Ejecutar(ctx context.Context) (int, error) {
	pedidosVencidos, err := c.Pedidos.ObtenerPendientesVencidos(ctx, c.Reloj.Ahora())
	if err != nil {
		return 0, err
	}

	var liberados int
	for _, pedido := range pedidosVencidos {
		movimientos := make([]entidades.MovimientoInventario, 0, len(pedido.Lineas))
		for _, linea := range pedido.Lineas {
			movimientos = append(movimientos, entidades.MovimientoInventario{
				ID: entidades.NuevoMovimientoID(), VarianteID: linea.VarianteID,
				Tipo: entidades.MovimientoLiberacion, Cantidad: linea.Cantidad,
				PedidoID: &pedido.ID, Motivo: "liberación por reserva vencida",
			})
		}

		if err := c.Inventario.RegistrarMovimientos(ctx, movimientos); err != nil {
			log.Printf("liberar reservas: no se pudo liberar stock del pedido %s: %v", pedido.ID, err)
			continue
		}

		if err := pedido.CambiarEstado(entidades.PedidoCancelado); err != nil {
			log.Printf("liberar reservas: no se pudo cancelar el pedido %s: %v", pedido.ID, err)
			continue
		}

		if err := c.Pedidos.Guardar(ctx, &pedido); err != nil {
			log.Printf("liberar reservas: no se pudo guardar el pedido %s: %v", pedido.ID, err)
			continue
		}

		liberados++
	}

	return liberados, nil
}
