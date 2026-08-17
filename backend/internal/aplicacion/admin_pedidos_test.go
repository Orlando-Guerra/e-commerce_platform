package aplicacion_test

import (
	"context"
	"errors"
	"testing"

	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

func TestCambiarEstadoPedido_TransicionValidaSePermite(t *testing.T) {
	repo := nuevoRepoPedidosFalso()
	ctx := context.Background()
	pedido := entidades.Pedido{ID: entidades.NuevoPedidoID(), Estado: entidades.PedidoPagado}
	if err := repo.Guardar(ctx, &pedido); err != nil {
		t.Fatal(err)
	}

	caso := aplicacion.CambiarEstadoPedido{Pedidos: repo}
	actualizado, err := caso.Ejecutar(ctx, aplicacion.CambiarEstadoPedidoEntrada{
		ID: pedido.ID, NuevoEstado: entidades.PedidoPreparando,
	})
	if err != nil {
		t.Fatal(err)
	}
	if actualizado.Estado != entidades.PedidoPreparando {
		t.Fatalf("estado esperado preparando, obtuve %s", actualizado.Estado)
	}
}

// TestCambiarEstadoPedido_NoPuedeMarcarPagadoNiReembolsado es la prueba
// de la regla de seguridad más importante de este caso de uso (ver
// docs/PAGOS.md): un administrador jamás puede fabricar un pago o un
// reembolso a mano desde el panel — esos dos estados son EXCLUSIVOS del
// webhook de Stripe.
func TestCambiarEstadoPedido_NoPuedeMarcarPagadoNiReembolsado(t *testing.T) {
	prohibidos := []entidades.EstadoPedido{entidades.PedidoPagado, entidades.PedidoReembolsado}

	for _, estadoProhibido := range prohibidos {
		repo := nuevoRepoPedidosFalso()
		ctx := context.Background()
		// Estado de origen elegido para que, si la restricción de
		// "quién puede pedirlo" no existiera, la transición SÍ sería
		// válida según la máquina de estados — así la prueba realmente
		// verifica la restricción del caso de uso, no una transición que
		// de todas formas sería inválida por otra razón.
		origen := entidades.PedidoPendiente
		if estadoProhibido == entidades.PedidoReembolsado {
			origen = entidades.PedidoPagado
		}
		pedido := entidades.Pedido{ID: entidades.NuevoPedidoID(), Estado: origen}
		if err := repo.Guardar(ctx, &pedido); err != nil {
			t.Fatal(err)
		}

		caso := aplicacion.CambiarEstadoPedido{Pedidos: repo}
		_, err := caso.Ejecutar(ctx, aplicacion.CambiarEstadoPedidoEntrada{
			ID: pedido.ID, NuevoEstado: estadoProhibido,
		})
		if !errors.Is(err, dominio.ErrTransicionInvalida) {
			t.Errorf("marcar %q a mano debería rechazarse con ErrTransicionInvalida, obtuve: %v", estadoProhibido, err)
		}

		// Y el pedido no debe haber cambiado.
		sinCambios, _ := repo.ObtenerPorID(ctx, pedido.ID)
		if sinCambios.Estado != origen {
			t.Errorf("el pedido no debía cambiar, quedó en %q en vez de %q", sinCambios.Estado, origen)
		}
	}
}

func TestCambiarEstadoPedido_TampocoPuedeCancelar(t *testing.T) {
	repo := nuevoRepoPedidosFalso()
	ctx := context.Background()
	pedido := entidades.Pedido{ID: entidades.NuevoPedidoID(), Estado: entidades.PedidoPendiente}
	if err := repo.Guardar(ctx, &pedido); err != nil {
		t.Fatal(err)
	}

	caso := aplicacion.CambiarEstadoPedido{Pedidos: repo}
	_, err := caso.Ejecutar(ctx, aplicacion.CambiarEstadoPedidoEntrada{
		ID: pedido.ID, NuevoEstado: entidades.PedidoCancelado,
	})
	if !errors.Is(err, dominio.ErrTransicionInvalida) {
		t.Fatalf("cancelar a mano debería rechazarse, obtuve: %v", err)
	}
}

func TestListarPedidos_FiltraPorEstado(t *testing.T) {
	repo := nuevoRepoPedidosFalso()
	ctx := context.Background()
	for _, estado := range []entidades.EstadoPedido{entidades.PedidoPendiente, entidades.PedidoPagado, entidades.PedidoPagado} {
		p := entidades.Pedido{ID: entidades.NuevoPedidoID(), Estado: estado}
		if err := repo.Guardar(ctx, &p); err != nil {
			t.Fatal(err)
		}
	}

	caso := aplicacion.ListarPedidos{Pedidos: repo}
	estadoPagado := entidades.PedidoPagado
	pagina, err := caso.Ejecutar(ctx, puertos.FiltroPedidos{Estado: &estadoPagado})
	if err != nil {
		t.Fatal(err)
	}
	if len(pagina.Pedidos) != 2 {
		t.Fatalf("esperaba 2 pedidos 'pagado', obtuve %d", len(pagina.Pedidos))
	}
}

// TestListarPedidos_FiltraPorUsuario es la prueba de "Mis pedidos"
// (ver api/handlers/checkout.go, CheckoutHandler.MisPedidos): un cliente
// autenticado solo debe ver SUS pedidos, nunca los de otra cuenta, aunque
// las dos cuentas compren el mismo día con el mismo estado.
func TestListarPedidos_FiltraPorUsuario(t *testing.T) {
	repo := nuevoRepoPedidosFalso()
	ctx := context.Background()

	usuarioA := entidades.NuevoUsuarioID()
	usuarioB := entidades.NuevoUsuarioID()
	for _, uid := range []entidades.UsuarioID{usuarioA, usuarioA, usuarioB} {
		id := uid
		p := entidades.Pedido{ID: entidades.NuevoPedidoID(), Estado: entidades.PedidoPagado, UsuarioID: &id}
		if err := repo.Guardar(ctx, &p); err != nil {
			t.Fatal(err)
		}
	}
	// Un pedido de invitado (sin usuario_id) — no debería colarse en el
	// listado de nadie.
	if err := repo.Guardar(ctx, &entidades.Pedido{ID: entidades.NuevoPedidoID(), Estado: entidades.PedidoPagado}); err != nil {
		t.Fatal(err)
	}

	caso := aplicacion.ListarPedidos{Pedidos: repo}
	pagina, err := caso.Ejecutar(ctx, puertos.FiltroPedidos{UsuarioID: &usuarioA})
	if err != nil {
		t.Fatal(err)
	}
	if len(pagina.Pedidos) != 2 {
		t.Fatalf("esperaba 2 pedidos del usuario A, obtuve %d", len(pagina.Pedidos))
	}
	for _, p := range pagina.Pedidos {
		if p.UsuarioID == nil || *p.UsuarioID != usuarioA {
			t.Fatalf("se coló un pedido que no es del usuario A: %+v", p)
		}
	}
}
