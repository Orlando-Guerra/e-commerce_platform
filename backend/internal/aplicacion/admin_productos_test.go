package aplicacion_test

import (
	"context"
	"errors"
	"testing"

	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
)

func TestCrearProducto_ConVariantesExito(t *testing.T) {
	repo := nuevoRepoProductosFalso()
	caso := aplicacion.CrearProducto{Productos: repo}

	producto, err := caso.Ejecutar(context.Background(), aplicacion.CrearProductoEntrada{
		CategoriaID: "cat-1", Nombre: "Camiseta", Descripcion: "desc",
		Variantes: []aplicacion.VarianteEntrada{
			{SKU: "SKU-1", Talla: "M", Color: "Azul", PrecioCentavos: 1999},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(producto.Variantes) != 1 {
		t.Fatalf("esperaba 1 variante, obtuve %d", len(producto.Variantes))
	}
	if producto.Variantes[0].ID == "" {
		t.Fatal("la variante creada debería tener un ID asignado")
	}
}

func TestCrearProducto_NombreVacioRechazado(t *testing.T) {
	repo := nuevoRepoProductosFalso()
	caso := aplicacion.CrearProducto{Productos: repo}

	_, err := caso.Ejecutar(context.Background(), aplicacion.CrearProductoEntrada{
		CategoriaID: "cat-1", Nombre: "  ",
	})
	if !errors.Is(err, dominio.ErrDatoInvalido) {
		t.Fatalf("esperaba ErrDatoInvalido, obtuve: %v", err)
	}
}

// TestActualizarProducto_MezclaVariantes es la prueba central de este
// archivo: comprueba las tres ramas de la lógica de "reemplazar el
// agregado completo" documentada en admin_productos.go — variantes con ID
// reconocido se ACTUALIZAN conservando su ID (y por tanto su historial de
// stock), las de ID vacío se CREAN con un ID nuevo, y las que existían
// pero no vienen en la lista se BORRAN.
func TestActualizarProducto_MezclaVariantes(t *testing.T) {
	repo := nuevoRepoProductosFalso()
	ctx := context.Background()

	producto, err := aplicacion.CrearProducto{Productos: repo}.Ejecutar(ctx, aplicacion.CrearProductoEntrada{
		CategoriaID: "cat-1", Nombre: "Camiseta",
		Variantes: []aplicacion.VarianteEntrada{
			{SKU: "SKU-CONSERVAR", Talla: "S", Color: "Rojo", PrecioCentavos: 1000},
			{SKU: "SKU-BORRAR", Talla: "L", Color: "Verde", PrecioCentavos: 1500},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	idConservar := producto.Variantes[0].ID
	idBorrar := producto.Variantes[1].ID

	caso := aplicacion.ActualizarProducto{Productos: repo}
	actualizado, err := caso.Ejecutar(ctx, aplicacion.ActualizarProductoEntrada{
		ID: producto.ID, CategoriaID: "cat-1", Nombre: "Camiseta",
		Variantes: []aplicacion.VarianteEntrada{
			// La existente, con el precio cambiado — debe conservar su ID.
			{ID: idConservar, SKU: "SKU-CONSERVAR", Talla: "S", Color: "Rojo", PrecioCentavos: 1200},
			// Una nueva — ID vacío.
			{SKU: "SKU-NUEVA", Talla: "XL", Color: "Negro", PrecioCentavos: 2000},
			// SKU-BORRAR se omite a propósito: debe desaparecer.
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(actualizado.Variantes) != 2 {
		t.Fatalf("esperaba 2 variantes tras actualizar, obtuve %d", len(actualizado.Variantes))
	}

	var vistaConservada, vistaNueva *entidades.Variante
	for i := range actualizado.Variantes {
		v := &actualizado.Variantes[i]
		switch v.ID {
		case idConservar:
			vistaConservada = v
		case idBorrar:
			t.Fatal("la variante omitida (SKU-BORRAR) no debería seguir presente")
		default:
			vistaNueva = v
		}
	}

	if vistaConservada == nil {
		t.Fatal("la variante conservada debería seguir teniendo el mismo ID")
	}
	if vistaConservada.PrecioCentavos != 1200 {
		t.Fatalf("el precio de la variante conservada debía actualizarse a 1200, quedó %d", vistaConservada.PrecioCentavos)
	}

	if vistaNueva == nil {
		t.Fatal("debería existir una variante nueva")
	}
	if vistaNueva.ID == "" || vistaNueva.ID == idConservar || vistaNueva.ID == idBorrar {
		t.Fatalf("la variante nueva debería tener un ID propio y distinto, obtuve %q", vistaNueva.ID)
	}
	if vistaNueva.SKU != "SKU-NUEVA" {
		t.Fatalf("SKU de la variante nueva incorrecto: %q", vistaNueva.SKU)
	}
}

func TestActualizarProducto_NoExisteDevuelveErrNoEncontrado(t *testing.T) {
	repo := nuevoRepoProductosFalso()
	caso := aplicacion.ActualizarProducto{Productos: repo}

	_, err := caso.Ejecutar(context.Background(), aplicacion.ActualizarProductoEntrada{
		ID: "no-existe", Nombre: "X", CategoriaID: "cat-1",
	})
	if !errors.Is(err, dominio.ErrNoEncontrado) {
		t.Fatalf("esperaba ErrNoEncontrado, obtuve: %v", err)
	}
}

func TestEliminarProducto_Exito(t *testing.T) {
	repo := nuevoRepoProductosFalso()
	ctx := context.Background()
	producto, err := aplicacion.CrearProducto{Productos: repo}.Ejecutar(ctx, aplicacion.CrearProductoEntrada{
		CategoriaID: "cat-1", Nombre: "Camiseta",
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := (aplicacion.EliminarProducto{Productos: repo}).Ejecutar(ctx, producto.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ObtenerPorID(ctx, producto.ID); !errors.Is(err, dominio.ErrNoEncontrado) {
		t.Fatalf("el producto debería haber desaparecido, obtuve: %v", err)
	}
}
