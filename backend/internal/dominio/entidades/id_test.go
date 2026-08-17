package entidades_test

import (
	"testing"

	"ecommerce/backend/internal/dominio/entidades"
)

// TestGeneradoresID_ProducenValoresUnicos genera muchos IDs seguidos y
// comprueba que ninguno se repite — la propiedad mínima indispensable de
// cualquier generador de identificadores.
func TestGeneradoresID_ProducenValoresUnicos(t *testing.T) {
	const cuantos = 1000
	vistos := make(map[string]bool, cuantos)
	for i := 0; i < cuantos; i++ {
		id := string(entidades.NuevoProductoID())
		if vistos[id] {
			t.Fatalf("ID repetido tras %d generados: %s", i, id)
		}
		vistos[id] = true
	}
}

func TestGeneradoresID_NoEstanVacios(t *testing.T) {
	generadores := map[string]func() string{
		"ProductoID":   func() string { return string(entidades.NuevoProductoID()) },
		"VarianteID":   func() string { return string(entidades.NuevoVarianteID()) },
		"CategoriaID":  func() string { return string(entidades.NuevoCategoriaID()) },
		"CarritoID":    func() string { return string(entidades.NuevoCarritoID()) },
		"PedidoID":     func() string { return string(entidades.NuevoPedidoID()) },
		"PagoID":       func() string { return string(entidades.NuevoPagoID()) },
		"MovimientoID": func() string { return string(entidades.NuevoMovimientoID()) },
		"UsuarioID":    func() string { return string(entidades.NuevoUsuarioID()) },
	}
	for nombre, generar := range generadores {
		if id := generar(); id == "" {
			t.Errorf("%s: se generó un ID vacío", nombre)
		}
	}
}
