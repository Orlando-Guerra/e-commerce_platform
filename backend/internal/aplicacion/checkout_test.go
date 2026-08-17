package aplicacion_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
)

// entornoCheckout agrupa los dobles necesarios para probar IniciarCheckout
// sin ninguna infraestructura real.
type entornoCheckout struct {
	productos  *repoProductosFalso
	carritos   *repoCarritosFalso
	pedidos    *repoPedidosFalso
	pagos      *repoPagosFalso
	inventario *repoInventarioFalso
}

func nuevoEntornoCheckout() entornoCheckout {
	return entornoCheckout{
		productos:  nuevoRepoProductosFalso(),
		carritos:   nuevoRepoCarritosFalso(),
		pedidos:    nuevoRepoPedidosFalso(),
		pagos:      nuevoRepoPagosFalso(),
		inventario: nuevoRepoInventarioFalso(),
	}
}

func (e entornoCheckout) caso() aplicacion.IniciarCheckout {
	return aplicacion.IniciarCheckout{
		Carritos: e.carritos, Productos: e.productos, Pedidos: e.pedidos,
		Pagos: e.pagos, Inventario: e.inventario,
		Pasarela: pasarelaDeCheckout{}, Reloj: relojFijo{ahora: time.Now()},
	}
}

// crearVarianteConStock monta un producto de un solo uso con una variante
// y el stock inicial indicado, todo en los dobles en memoria.
func (e entornoCheckout) crearVarianteConStock(t *testing.T, precio entidades.Centavos, stock int) *entidades.Variante {
	t.Helper()
	ctx := context.Background()

	prod, err := entidades.NuevoProducto("cat-1", "Producto de prueba", "desc", "")
	if err != nil {
		t.Fatal(err)
	}
	variante, err := entidades.NuevaVariante(prod.ID, "SKU-"+string(entidades.NuevoVarianteID()), "M", "Azul", precio)
	if err != nil {
		t.Fatal(err)
	}
	prod.AgregarVariante(*variante)
	if err := e.productos.Guardar(ctx, prod); err != nil {
		t.Fatal(err)
	}
	e.inventario.establecerStock(variante.ID, stock)
	return variante
}

func (e entornoCheckout) crearCarritoCon(t *testing.T, items ...struct {
	varianteID entidades.VarianteID
	cantidad   int
}) *entidades.Carrito {
	t.Helper()
	c := entidades.NuevoCarrito(nil)
	for _, item := range items {
		if err := c.AgregarItem(item.varianteID, item.cantidad); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.carritos.Guardar(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestIniciarCheckout_RecalculaTotalDesdeElCatalogo(t *testing.T) {
	e := nuevoEntornoCheckout()
	v1 := e.crearVarianteConStock(t, 1999, 10)
	v2 := e.crearVarianteConStock(t, 500, 10)

	carrito := e.crearCarritoCon(t,
		struct {
			varianteID entidades.VarianteID
			cantidad   int
		}{v1.ID, 2},
		struct {
			varianteID entidades.VarianteID
			cantidad   int
		}{v2.ID, 3},
	)

	salida, err := e.caso().Ejecutar(context.Background(), aplicacion.IniciarCheckoutEntrada{
		CarritoID: carrito.ID, EmailContacto: "cliente@example.com",
		DireccionEnvio: entidades.DireccionEnvio{NombreDestinatario: "C", Linea1: "L1", Ciudad: "X", Pais: "US"},
	})
	if err != nil {
		t.Fatal(err)
	}

	// (1999*2) + (500*3) = 3998 + 1500 = 5498 — el total sale del
	// catálogo (los dobles), nunca de nada que la entrada al caso de uso
	// pudiera "sugerir" (de hecho, IniciarCheckoutEntrada ni siquiera
	// tiene un campo de precio o total).
	if salida.Pedido.Total != 5498 {
		t.Fatalf("total esperado 5498, obtuve %d", salida.Pedido.Total)
	}
	if salida.Pedido.Estado != entidades.PedidoPendiente {
		t.Fatalf("estado esperado pendiente, obtuve %s", salida.Pedido.Estado)
	}
	if salida.ClienteSecreto == "" {
		t.Fatal("se esperaba un cliente secreto no vacío")
	}
}

func TestIniciarCheckout_ReservaStockAtomicamente(t *testing.T) {
	e := nuevoEntornoCheckout()
	v1 := e.crearVarianteConStock(t, 1000, 10)
	v2 := e.crearVarianteConStock(t, 2000, 10)

	carrito := e.crearCarritoCon(t,
		struct {
			varianteID entidades.VarianteID
			cantidad   int
		}{v1.ID, 3},
		struct {
			varianteID entidades.VarianteID
			cantidad   int
		}{v2.ID, 1},
	)

	_, err := e.caso().Ejecutar(context.Background(), aplicacion.IniciarCheckoutEntrada{
		CarritoID: carrito.ID, EmailContacto: "cliente@example.com",
	})
	if err != nil {
		t.Fatal(err)
	}

	disp1, _ := e.inventario.StockDisponible(context.Background(), v1.ID)
	disp2, _ := e.inventario.StockDisponible(context.Background(), v2.ID)
	if disp1 != 7 {
		t.Fatalf("stock de v1 esperado 7, obtuve %d", disp1)
	}
	if disp2 != 9 {
		t.Fatalf("stock de v2 esperado 9, obtuve %d", disp2)
	}
}

func TestIniciarCheckout_CarritoVacioRechazado(t *testing.T) {
	e := nuevoEntornoCheckout()
	carrito := e.crearCarritoCon(t)

	_, err := e.caso().Ejecutar(context.Background(), aplicacion.IniciarCheckoutEntrada{
		CarritoID: carrito.ID, EmailContacto: "cliente@example.com",
	})
	if !errors.Is(err, dominio.ErrCarritoVacio) {
		t.Fatalf("esperaba ErrCarritoVacio, obtuve: %v", err)
	}
}

func TestIniciarCheckout_StockInsuficienteNoDejaHuellas(t *testing.T) {
	e := nuevoEntornoCheckout()
	v1 := e.crearVarianteConStock(t, 1000, 2) // solo 2 unidades

	carrito := e.crearCarritoCon(t, struct {
		varianteID entidades.VarianteID
		cantidad   int
	}{v1.ID, 5}) // pide 5

	_, err := e.caso().Ejecutar(context.Background(), aplicacion.IniciarCheckoutEntrada{
		CarritoID: carrito.ID, EmailContacto: "cliente@example.com",
	})
	if !errors.Is(err, dominio.ErrStockInsuficiente) {
		t.Fatalf("esperaba ErrStockInsuficiente, obtuve: %v", err)
	}

	disp, _ := e.inventario.StockDisponible(context.Background(), v1.ID)
	if disp != 2 {
		t.Fatalf("el stock no debía cambiar, esperado 2, obtuve %d", disp)
	}
	if len(e.pedidos.pedidos) != 0 {
		t.Fatalf("no debería haberse creado ningún pedido, hay %d", len(e.pedidos.pedidos))
	}
}

// TestIniciarCheckout_DosClientesCompitenPorLaUltimaUnidad repite, con
// dobles en memoria (mismo escenario ya probado contra Postgres real en
// las Fases 3 y 5), el caso central del proyecto: dos checkouts
// concurrentes por la última unidad de una variante.
func TestIniciarCheckout_DosClientesCompitenPorLaUltimaUnidad(t *testing.T) {
	e := nuevoEntornoCheckout()
	v1 := e.crearVarianteConStock(t, 1000, 1) // 1 sola unidad

	crear := func() *entidades.Carrito {
		return e.crearCarritoCon(t, struct {
			varianteID entidades.VarianteID
			cantidad   int
		}{v1.ID, 1})
	}
	carritoA := crear()
	carritoB := crear()

	caso := e.caso()
	resultados := make([]error, 2)
	var wg sync.WaitGroup
	wg.Add(2)
	for i, c := range []*entidades.Carrito{carritoA, carritoB} {
		go func(i int, carritoID entidades.CarritoID) {
			defer wg.Done()
			_, err := caso.Ejecutar(context.Background(), aplicacion.IniciarCheckoutEntrada{
				CarritoID: carritoID, EmailContacto: "cliente@example.com",
			})
			resultados[i] = err
		}(i, c.ID)
	}
	wg.Wait()

	exitos, fallos := 0, 0
	for _, err := range resultados {
		switch {
		case err == nil:
			exitos++
		case errors.Is(err, dominio.ErrStockInsuficiente):
			fallos++
		default:
			t.Fatalf("error inesperado: %v", err)
		}
	}
	if exitos != 1 || fallos != 1 {
		t.Fatalf("esperaba 1 éxito y 1 fallo, hubo %d éxitos y %d fallos", exitos, fallos)
	}
}
