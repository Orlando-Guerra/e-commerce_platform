package entidades_test

import (
	"errors"
	"testing"

	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
)

func TestNuevoProducto_Valido(t *testing.T) {
	p, err := entidades.NuevoProducto("cat-1", "Camiseta", "descripción", "https://ejemplo.com/img.png")
	if err != nil {
		t.Fatal(err)
	}
	if p.ID == "" {
		t.Fatal("se esperaba un ID generado")
	}
	if p.Nombre != "Camiseta" || p.CategoriaID != "cat-1" || p.ImagenURL != "https://ejemplo.com/img.png" {
		t.Fatalf("campos no asignados correctamente: %+v", p)
	}
	if len(p.Variantes) != 0 {
		t.Fatal("un producto nuevo debe empezar sin variantes")
	}
}

func TestNuevoProducto_NombreVacioRechazado(t *testing.T) {
	_, err := entidades.NuevoProducto("cat-1", "   ", "desc", "")
	if !errors.Is(err, dominio.ErrDatoInvalido) {
		t.Fatalf("esperaba ErrDatoInvalido, obtuve: %v", err)
	}
}

func TestNuevoProducto_SinCategoriaRechazado(t *testing.T) {
	_, err := entidades.NuevoProducto("", "Camiseta", "desc", "")
	if !errors.Is(err, dominio.ErrDatoInvalido) {
		t.Fatalf("esperaba ErrDatoInvalido, obtuve: %v", err)
	}
}

func TestProducto_ActualizarDatos_ConservaID(t *testing.T) {
	p, err := entidades.NuevoProducto("cat-1", "Camiseta", "desc", "")
	if err != nil {
		t.Fatal(err)
	}
	idOriginal := p.ID

	if err := p.ActualizarDatos("cat-2", "Camiseta Premium", "nueva desc", "img.png"); err != nil {
		t.Fatal(err)
	}

	if p.ID != idOriginal {
		t.Fatal("ActualizarDatos no debe cambiar el ID")
	}
	if p.Nombre != "Camiseta Premium" || p.CategoriaID != "cat-2" {
		t.Fatalf("datos no actualizados: %+v", p)
	}
}

func TestProducto_ActualizarDatos_RechazaNombreVacio(t *testing.T) {
	p, _ := entidades.NuevoProducto("cat-1", "Camiseta", "desc", "")
	err := p.ActualizarDatos("cat-1", "", "desc", "")
	if !errors.Is(err, dominio.ErrDatoInvalido) {
		t.Fatalf("esperaba ErrDatoInvalido, obtuve: %v", err)
	}
	// Y no debe haber modificado el producto a medias.
	if p.Nombre != "Camiseta" {
		t.Fatalf("una actualización rechazada no debe modificar el producto, quedó: %+v", p)
	}
}

func TestNuevaVariante_Valida(t *testing.T) {
	v, err := entidades.NuevaVariante("prod-1", "SKU-1", "M", "Azul", 1999)
	if err != nil {
		t.Fatal(err)
	}
	if v.ID == "" {
		t.Fatal("se esperaba un ID generado")
	}
	if v.SKU != "SKU-1" || v.Talla != "M" || v.Color != "Azul" || v.PrecioCentavos != 1999 {
		t.Fatalf("campos no asignados correctamente: %+v", v)
	}
}

func TestNuevaVariante_SKUVacioRechazado(t *testing.T) {
	_, err := entidades.NuevaVariante("prod-1", "  ", "M", "Azul", 1999)
	if !errors.Is(err, dominio.ErrDatoInvalido) {
		t.Fatalf("esperaba ErrDatoInvalido, obtuve: %v", err)
	}
}

func TestNuevaVariante_PrecioNoPositivoRechazado(t *testing.T) {
	casos := []entidades.Centavos{0, -100}
	for _, precio := range casos {
		_, err := entidades.NuevaVariante("prod-1", "SKU-1", "M", "Azul", precio)
		if !errors.Is(err, dominio.ErrDatoInvalido) {
			t.Errorf("precio %d: esperaba ErrDatoInvalido, obtuve: %v", precio, err)
		}
	}
}

func TestVariante_ActualizarDatos_ConservaID(t *testing.T) {
	v, err := entidades.NuevaVariante("prod-1", "SKU-1", "M", "Azul", 1999)
	if err != nil {
		t.Fatal(err)
	}
	idOriginal := v.ID

	if err := v.ActualizarDatos("SKU-2", "L", "Rojo", 2500); err != nil {
		t.Fatal(err)
	}

	if v.ID != idOriginal {
		t.Fatal("ActualizarDatos no debe cambiar el ID — así conserva su historial de stock (ver Fase 4)")
	}
	if v.SKU != "SKU-2" || v.Talla != "L" || v.Color != "Rojo" || v.PrecioCentavos != 2500 {
		t.Fatalf("datos no actualizados: %+v", v)
	}
}

func TestVariante_PrecioTotal(t *testing.T) {
	v := entidades.Variante{PrecioCentavos: 1999}
	if got := v.PrecioTotal(3); got != 5997 {
		t.Fatalf("esperaba 5997, obtuve %d", got)
	}
}

func TestProducto_AgregarVariante(t *testing.T) {
	p, _ := entidades.NuevoProducto("cat-1", "Camiseta", "desc", "")
	v1, _ := entidades.NuevaVariante(p.ID, "SKU-1", "M", "Azul", 1999)
	v2, _ := entidades.NuevaVariante(p.ID, "SKU-2", "L", "Rojo", 2199)

	p.AgregarVariante(*v1)
	p.AgregarVariante(*v2)

	if len(p.Variantes) != 2 {
		t.Fatalf("esperaba 2 variantes, obtuve %d", len(p.Variantes))
	}
}
