package aplicacion_test

import (
	"context"
	"testing"
	"time"

	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio/entidades"
)

func TestLiberarReservasVencidas_LiberaSoloLosVencidos(t *testing.T) {
	ctx := context.Background()
	pedidos := nuevoRepoPedidosFalso()
	inventario := nuevoRepoInventarioFalso()

	varianteVencida := entidades.NuevoVarianteID()
	varianteVigente := entidades.NuevoVarianteID()
	inventario.establecerStock(varianteVencida, 10)
	inventario.establecerStock(varianteVigente, 10)

	ahora := time.Now()

	// Reservar 3 unidades de cada una, como haría un checkout real.
	pedidoVencidoID := entidades.NuevoPedidoID()
	pedidoVigenteID := entidades.NuevoPedidoID()
	if err := inventario.RegistrarMovimiento(ctx, &entidades.MovimientoInventario{
		ID: entidades.NuevoMovimientoID(), VarianteID: varianteVencida, Tipo: entidades.MovimientoReserva,
		Cantidad: -3, PedidoID: &pedidoVencidoID,
	}); err != nil {
		t.Fatal(err)
	}
	if err := inventario.RegistrarMovimiento(ctx, &entidades.MovimientoInventario{
		ID: entidades.NuevoMovimientoID(), VarianteID: varianteVigente, Tipo: entidades.MovimientoReserva,
		Cantidad: -3, PedidoID: &pedidoVigenteID,
	}); err != nil {
		t.Fatal(err)
	}

	yaVencio := ahora.Add(-1 * time.Minute)
	pedidoVencido := entidades.Pedido{
		ID: pedidoVencidoID, Estado: entidades.PedidoPendiente, ReservaExpiraEn: &yaVencio,
		Lineas: []entidades.LineaPedido{{VarianteID: varianteVencida, Cantidad: 3}},
	}
	todaviaFalta := ahora.Add(10 * time.Minute)
	pedidoVigente := entidades.Pedido{
		ID: pedidoVigenteID, Estado: entidades.PedidoPendiente, ReservaExpiraEn: &todaviaFalta,
		Lineas: []entidades.LineaPedido{{VarianteID: varianteVigente, Cantidad: 3}},
	}
	if err := pedidos.Guardar(ctx, &pedidoVencido); err != nil {
		t.Fatal(err)
	}
	if err := pedidos.Guardar(ctx, &pedidoVigente); err != nil {
		t.Fatal(err)
	}

	caso := aplicacion.LiberarReservasVencidas{Pedidos: pedidos, Inventario: inventario, Reloj: relojFijo{ahora: ahora}}
	liberados, err := caso.Ejecutar(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if liberados != 1 {
		t.Fatalf("esperaba liberar exactamente 1 pedido, se liberaron %d", liberados)
	}

	// El vencido: cancelado, y su stock vuelve a "disponible".
	vencidoDespues, _ := pedidos.ObtenerPorID(ctx, pedidoVencidoID)
	if vencidoDespues.Estado != entidades.PedidoCancelado {
		t.Fatalf("el pedido vencido debía quedar cancelado, quedó %s", vencidoDespues.Estado)
	}
	dispVencida, _ := inventario.StockDisponible(ctx, varianteVencida)
	if dispVencida != 10 {
		t.Fatalf("stock de la variante vencida esperado 10 (liberado), obtuve %d", dispVencida)
	}

	// El vigente: NO se toca — ni su estado ni su stock reservado.
	vigenteDespues, _ := pedidos.ObtenerPorID(ctx, pedidoVigenteID)
	if vigenteDespues.Estado != entidades.PedidoPendiente {
		t.Fatalf("el pedido vigente no debía tocarse, quedó %s", vigenteDespues.Estado)
	}
	dispVigente, _ := inventario.StockDisponible(ctx, varianteVigente)
	if dispVigente != 7 {
		t.Fatalf("stock de la variante vigente NO debía liberarse, esperado 7, obtuve %d", dispVigente)
	}
}

func TestLiberarReservasVencidas_SinPedidosVencidosNoHaceNada(t *testing.T) {
	ctx := context.Background()
	pedidos := nuevoRepoPedidosFalso()
	inventario := nuevoRepoInventarioFalso()

	caso := aplicacion.LiberarReservasVencidas{Pedidos: pedidos, Inventario: inventario, Reloj: relojFijo{ahora: time.Now()}}
	liberados, err := caso.Ejecutar(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if liberados != 0 {
		t.Fatalf("esperaba 0 pedidos liberados, se liberaron %d", liberados)
	}
}
