package entidades_test

import (
	"errors"
	"testing"

	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
)

func TestNuevaCategoria_Valida(t *testing.T) {
	c, err := entidades.NuevaCategoria("Ropa", "ropa", "Categoría de ropa")
	if err != nil {
		t.Fatal(err)
	}
	if c.ID == "" {
		t.Fatal("se esperaba un ID generado")
	}
	if c.Nombre != "Ropa" || c.Slug != "ropa" || c.Descripcion != "Categoría de ropa" {
		t.Fatalf("campos no asignados correctamente: %+v", c)
	}
}

func TestNuevaCategoria_RecortaEspacios(t *testing.T) {
	c, err := entidades.NuevaCategoria("  Ropa  ", "  ropa  ", "  desc  ")
	if err != nil {
		t.Fatal(err)
	}
	if c.Nombre != "Ropa" || c.Slug != "ropa" || c.Descripcion != "desc" {
		t.Fatalf("los espacios no se recortaron: %+v", c)
	}
}

func TestNuevaCategoria_NombreVacioRechazado(t *testing.T) {
	_, err := entidades.NuevaCategoria("   ", "ropa", "")
	if !errors.Is(err, dominio.ErrDatoInvalido) {
		t.Fatalf("esperaba ErrDatoInvalido, obtuve: %v", err)
	}
}

func TestNuevaCategoria_SlugVacioRechazado(t *testing.T) {
	_, err := entidades.NuevaCategoria("Ropa", "   ", "")
	if !errors.Is(err, dominio.ErrDatoInvalido) {
		t.Fatalf("esperaba ErrDatoInvalido, obtuve: %v", err)
	}
}

func TestCategoria_ActualizarDatos_ConservaID(t *testing.T) {
	c, err := entidades.NuevaCategoria("Ropa", "ropa", "")
	if err != nil {
		t.Fatal(err)
	}
	idOriginal := c.ID

	if err := c.ActualizarDatos("Ropa y Accesorios", "ropa-accesorios", "nueva desc"); err != nil {
		t.Fatal(err)
	}
	if c.ID != idOriginal {
		t.Fatal("ActualizarDatos no debe cambiar el ID")
	}
	if c.Nombre != "Ropa y Accesorios" || c.Slug != "ropa-accesorios" {
		t.Fatalf("datos no actualizados: %+v", c)
	}
}
