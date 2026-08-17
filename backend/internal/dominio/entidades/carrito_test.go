package entidades_test

import (
	"errors"
	"testing"

	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
)

func TestNuevoCarrito_EmpiezaVacio(t *testing.T) {
	c := entidades.NuevoCarrito(nil)
	if !c.EstaVacio() {
		t.Fatal("un carrito nuevo debe estar vacío")
	}
	if c.UsuarioID != nil {
		t.Fatal("un carrito de invitado debe tener UsuarioID nil")
	}
}

func TestNuevoCarrito_ConUsuario(t *testing.T) {
	uid := entidades.UsuarioID("u-1")
	c := entidades.NuevoCarrito(&uid)
	if c.UsuarioID == nil || *c.UsuarioID != uid {
		t.Fatal("el carrito debería asociarse al usuario dado")
	}
}

func TestCarrito_AgregarItem_SumaCantidadesDeLaMismaVariante(t *testing.T) {
	c := entidades.NuevoCarrito(nil)
	if err := c.AgregarItem("v-1", 2); err != nil {
		t.Fatal(err)
	}
	if err := c.AgregarItem("v-1", 3); err != nil {
		t.Fatal(err)
	}

	if len(c.Items) != 1 {
		t.Fatalf("esperaba 1 línea (misma variante), obtuve %d", len(c.Items))
	}
	if c.Items[0].Cantidad != 5 {
		t.Fatalf("esperaba cantidad 5, obtuve %d", c.Items[0].Cantidad)
	}
}

func TestCarrito_AgregarItem_VariantesDistintasCreanLineasDistintas(t *testing.T) {
	c := entidades.NuevoCarrito(nil)
	_ = c.AgregarItem("v-1", 1)
	_ = c.AgregarItem("v-2", 1)

	if len(c.Items) != 2 {
		t.Fatalf("esperaba 2 líneas, obtuve %d", len(c.Items))
	}
}

func TestCarrito_AgregarItem_CantidadNoPositivaRechazada(t *testing.T) {
	c := entidades.NuevoCarrito(nil)
	for _, cantidad := range []int{0, -1, -100} {
		err := c.AgregarItem("v-1", cantidad)
		if !errors.Is(err, dominio.ErrCantidadInvalida) {
			t.Errorf("cantidad %d: esperaba ErrCantidadInvalida, obtuve: %v", cantidad, err)
		}
	}
	if !c.EstaVacio() {
		t.Fatal("un intento rechazado no debe dejar nada en el carrito")
	}
}

func TestCarrito_EstablecerCantidad_FijaValorExacto(t *testing.T) {
	c := entidades.NuevoCarrito(nil)
	_ = c.AgregarItem("v-1", 2)

	if err := c.EstablecerCantidad("v-1", 10); err != nil {
		t.Fatal(err)
	}
	if c.Items[0].Cantidad != 10 {
		t.Fatalf("esperaba cantidad 10 (no sumada), obtuve %d", c.Items[0].Cantidad)
	}
}

func TestCarrito_EstablecerCantidad_AgregaSiNoExiste(t *testing.T) {
	c := entidades.NuevoCarrito(nil)
	if err := c.EstablecerCantidad("v-1", 5); err != nil {
		t.Fatal(err)
	}
	if len(c.Items) != 1 || c.Items[0].Cantidad != 5 {
		t.Fatalf("esperaba una línea con cantidad 5, obtuve %+v", c.Items)
	}
}

func TestCarrito_EstablecerCantidad_CantidadNoPositivaRechazada(t *testing.T) {
	c := entidades.NuevoCarrito(nil)
	err := c.EstablecerCantidad("v-1", 0)
	if !errors.Is(err, dominio.ErrCantidadInvalida) {
		t.Fatalf("esperaba ErrCantidadInvalida, obtuve: %v", err)
	}
}

func TestCarrito_QuitarItem(t *testing.T) {
	c := entidades.NuevoCarrito(nil)
	_ = c.AgregarItem("v-1", 1)
	_ = c.AgregarItem("v-2", 1)

	c.QuitarItem("v-1")

	if len(c.Items) != 1 {
		t.Fatalf("esperaba 1 línea restante, obtuve %d", len(c.Items))
	}
	if c.Items[0].VarianteID != "v-2" {
		t.Fatalf("quedó la variante equivocada: %+v", c.Items)
	}
}

func TestCarrito_QuitarItem_VarianteInexistenteNoHaceNada(t *testing.T) {
	c := entidades.NuevoCarrito(nil)
	_ = c.AgregarItem("v-1", 1)

	c.QuitarItem("v-no-existe")

	if len(c.Items) != 1 {
		t.Fatalf("quitar una variante que no está no debería alterar el carrito, quedó: %+v", c.Items)
	}
}
