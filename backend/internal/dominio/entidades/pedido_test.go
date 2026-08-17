package entidades_test

import (
	"testing"

	"ecommerce/backend/internal/dominio/entidades"
)

func TestLineaPedido_Subtotal(t *testing.T) {
	l := entidades.LineaPedido{PrecioUnitario: 1999, Cantidad: 3}
	if got := l.Subtotal(); got != 5997 {
		t.Fatalf("esperaba 5997, obtuve %d", got)
	}
}

func TestPedido_CalcularTotal_SumaTodasLasLineas(t *testing.T) {
	p := entidades.Pedido{
		Lineas: []entidades.LineaPedido{
			{PrecioUnitario: 1999, Cantidad: 2}, // 3998
			{PrecioUnitario: 500, Cantidad: 1},  // 500
			{PrecioUnitario: 100, Cantidad: 5},  // 500
		},
	}
	p.CalcularTotal()
	if p.Total != 4998 {
		t.Fatalf("esperaba 4998, obtuve %d", p.Total)
	}
}

func TestPedido_CalcularTotal_SinLineasEsCero(t *testing.T) {
	p := entidades.Pedido{}
	p.CalcularTotal()
	if p.Total != 0 {
		t.Fatalf("esperaba 0, obtuve %d", p.Total)
	}
}

// TestPedido_CalcularTotal_IgnoraCualquierTotalPrevio comprueba la regla
// de seguridad más importante del proyecto (ver docs/PAGOS.md, regla 1):
// el total SIEMPRE se recalcula desde las líneas, nunca se confía en un
// valor que ya estuviera puesto de antemano — como pasaría si alguien
// intentara inyectar un total manipulado antes de llamar a esta función.
func TestPedido_CalcularTotal_IgnoraCualquierTotalPrevio(t *testing.T) {
	p := entidades.Pedido{
		Total:  1, // un total "manipulado" que no corresponde a las líneas
		Lineas: []entidades.LineaPedido{{PrecioUnitario: 1999, Cantidad: 1}},
	}
	p.CalcularTotal()
	if p.Total != 1999 {
		t.Fatalf("CalcularTotal debe sobrescribir cualquier total previo; esperaba 1999, obtuve %d", p.Total)
	}
}
