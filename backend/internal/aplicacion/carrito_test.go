package aplicacion_test

import (
	"context"
	"errors"
	"testing"

	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
)

// crearVarianteEnCatalogo monta un producto de un solo uso con una
// variante en el repositorio de productos falso, para probar los casos de
// uso de carrito sin depender de checkout_test.go.
func crearVarianteEnCatalogo(t *testing.T, repo *repoProductosFalso) *entidades.Variante {
	t.Helper()
	prod, err := entidades.NuevoProducto("cat-1", "Producto de prueba", "desc", "")
	if err != nil {
		t.Fatal(err)
	}
	variante, err := entidades.NuevaVariante(prod.ID, "SKU-1", "M", "Azul", 1500)
	if err != nil {
		t.Fatal(err)
	}
	prod.AgregarVariante(*variante)
	if err := repo.Guardar(context.Background(), prod); err != nil {
		t.Fatal(err)
	}
	return variante
}

func TestCrearCarrito_CreaCarritoVacio(t *testing.T) {
	repo := nuevoRepoCarritosFalso()
	carrito, err := (aplicacion.CrearCarrito{Carritos: repo}).Ejecutar(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(carrito.Items) != 0 {
		t.Fatalf("un carrito recién creado debería estar vacío, tiene %d items", len(carrito.Items))
	}
}

func TestAgregarItemCarrito_VarianteInexistenteRechazada(t *testing.T) {
	productos := nuevoRepoProductosFalso()
	carritos := nuevoRepoCarritosFalso()
	carrito, err := (aplicacion.CrearCarrito{Carritos: carritos}).Ejecutar(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}

	caso := aplicacion.AgregarItemCarrito{Carritos: carritos, Productos: productos}
	_, err = caso.Ejecutar(context.Background(), aplicacion.AgregarItemCarritoEntrada{
		CarritoID: carrito.ID, VarianteID: "no-existe", Cantidad: 1,
	})
	if !errors.Is(err, dominio.ErrNoEncontrado) {
		t.Fatalf("esperaba ErrNoEncontrado (la variante no existe en el catálogo), obtuve: %v", err)
	}
}

func TestAgregarItemCarrito_Exito(t *testing.T) {
	productos := nuevoRepoProductosFalso()
	carritos := nuevoRepoCarritosFalso()
	variante := crearVarianteEnCatalogo(t, productos)
	carrito, err := (aplicacion.CrearCarrito{Carritos: carritos}).Ejecutar(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}

	caso := aplicacion.AgregarItemCarrito{Carritos: carritos, Productos: productos}
	actualizado, err := caso.Ejecutar(context.Background(), aplicacion.AgregarItemCarritoEntrada{
		CarritoID: carrito.ID, VarianteID: variante.ID, Cantidad: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(actualizado.Items) != 1 || actualizado.Items[0].Cantidad != 2 {
		t.Fatalf("carrito inesperado tras agregar: %+v", actualizado.Items)
	}
}

func TestActualizarCantidadCarrito_FijaCantidadExacta(t *testing.T) {
	productos := nuevoRepoProductosFalso()
	carritos := nuevoRepoCarritosFalso()
	variante := crearVarianteEnCatalogo(t, productos)
	ctx := context.Background()
	carrito, err := (aplicacion.CrearCarrito{Carritos: carritos}).Ejecutar(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (aplicacion.AgregarItemCarrito{Carritos: carritos, Productos: productos}).Ejecutar(ctx, aplicacion.AgregarItemCarritoEntrada{
		CarritoID: carrito.ID, VarianteID: variante.ID, Cantidad: 2,
	}); err != nil {
		t.Fatal(err)
	}

	caso := aplicacion.ActualizarCantidadCarrito{Carritos: carritos}
	actualizado, err := caso.Ejecutar(ctx, aplicacion.ActualizarCantidadCarritoEntrada{
		CarritoID: carrito.ID, VarianteID: variante.ID, Cantidad: 9,
	})
	if err != nil {
		t.Fatal(err)
	}
	if actualizado.Items[0].Cantidad != 9 {
		t.Fatalf("esperaba cantidad 9, obtuve %d", actualizado.Items[0].Cantidad)
	}
}

func TestActualizarCantidadCarrito_CantidadNoPositivaRechazada(t *testing.T) {
	productos := nuevoRepoProductosFalso()
	carritos := nuevoRepoCarritosFalso()
	variante := crearVarianteEnCatalogo(t, productos)
	ctx := context.Background()
	carrito, err := (aplicacion.CrearCarrito{Carritos: carritos}).Ejecutar(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}

	caso := aplicacion.ActualizarCantidadCarrito{Carritos: carritos}
	_, err = caso.Ejecutar(ctx, aplicacion.ActualizarCantidadCarritoEntrada{
		CarritoID: carrito.ID, VarianteID: variante.ID, Cantidad: 0,
	})
	if !errors.Is(err, dominio.ErrCantidadInvalida) {
		t.Fatalf("esperaba ErrCantidadInvalida, obtuve: %v", err)
	}
}

func TestQuitarItemCarrito_QuitaElItem(t *testing.T) {
	productos := nuevoRepoProductosFalso()
	carritos := nuevoRepoCarritosFalso()
	variante := crearVarianteEnCatalogo(t, productos)
	ctx := context.Background()
	carrito, err := (aplicacion.CrearCarrito{Carritos: carritos}).Ejecutar(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (aplicacion.AgregarItemCarrito{Carritos: carritos, Productos: productos}).Ejecutar(ctx, aplicacion.AgregarItemCarritoEntrada{
		CarritoID: carrito.ID, VarianteID: variante.ID, Cantidad: 1,
	}); err != nil {
		t.Fatal(err)
	}

	caso := aplicacion.QuitarItemCarrito{Carritos: carritos}
	actualizado, err := caso.Ejecutar(ctx, aplicacion.QuitarItemCarritoEntrada{
		CarritoID: carrito.ID, VarianteID: variante.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(actualizado.Items) != 0 {
		t.Fatalf("el item debería haberse quitado, quedan %d", len(actualizado.Items))
	}
}

func TestQuitarItemCarrito_ItemAusenteNoFalla(t *testing.T) {
	carritos := nuevoRepoCarritosFalso()
	ctx := context.Background()
	carrito, err := (aplicacion.CrearCarrito{Carritos: carritos}).Ejecutar(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}

	caso := aplicacion.QuitarItemCarrito{Carritos: carritos}
	_, err = caso.Ejecutar(ctx, aplicacion.QuitarItemCarritoEntrada{
		CarritoID: carrito.ID, VarianteID: "nunca-estuvo",
	})
	if err != nil {
		t.Fatalf("quitar un item que no está no debería fallar, obtuve: %v", err)
	}
}
