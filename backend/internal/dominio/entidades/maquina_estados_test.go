package entidades_test

import (
	"errors"
	"testing"
	"time"

	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
)

// todosLosEstados enumera los 7 estados posibles de un pedido, para poder
// recorrer sistemáticamente TODAS las combinaciones (desde, hacia) en vez
// de probar transiciones sueltas a mano — así, si alguien agrega un
// estado nuevo sin actualizar este archivo, el test lo hace evidente.
var todosLosEstados = []entidades.EstadoPedido{
	entidades.PedidoPendiente,
	entidades.PedidoPagado,
	entidades.PedidoPreparando,
	entidades.PedidoEnviado,
	entidades.PedidoEntregado,
	entidades.PedidoCancelado,
	entidades.PedidoReembolsado,
}

// transicionesPermitidas es la MISMA tabla documentada en
// maquina_estados.go, copiada aquí a propósito: el test no debe importar
// la tabla interna del paquete (eso solo probaría que la tabla es igual a
// sí misma) — debe describir, de forma independiente, cuáles son las
// reglas de negocio esperadas, y comprobar que el código las cumple.
var transicionesPermitidas = map[entidades.EstadoPedido]map[entidades.EstadoPedido]bool{
	entidades.PedidoPendiente:   {entidades.PedidoPagado: true, entidades.PedidoCancelado: true},
	entidades.PedidoPagado:      {entidades.PedidoPreparando: true, entidades.PedidoReembolsado: true},
	entidades.PedidoPreparando:  {entidades.PedidoEnviado: true, entidades.PedidoReembolsado: true},
	entidades.PedidoEnviado:     {entidades.PedidoEntregado: true, entidades.PedidoReembolsado: true},
	entidades.PedidoEntregado:   {entidades.PedidoReembolsado: true},
	entidades.PedidoCancelado:   {},
	entidades.PedidoReembolsado: {},
}

// TestMaquinaEstados_TodasLasCombinaciones recorre las 7×7 = 49
// combinaciones posibles de (estado actual, estado destino) y comprueba
// que CambiarEstado acepta exactamente las permitidas y rechaza todas las
// demás — incluyendo, explícitamente, que es IMPOSIBLE saltarse el pago
// (pendiente -> preparando/enviado/entregado) y que los estados
// terminales (cancelado, reembolsado) no tienen ninguna salida.
func TestMaquinaEstados_TodasLasCombinaciones(t *testing.T) {
	for _, desde := range todosLosEstados {
		for _, hacia := range todosLosEstados {
			desde, hacia := desde, hacia
			nombre := string(desde) + "_a_" + string(hacia)
			t.Run(nombre, func(t *testing.T) {
				pedido := &entidades.Pedido{Estado: desde}
				debePermitirse := transicionesPermitidas[desde][hacia]

				puede := pedido.PuedeCambiarA(hacia)
				if puede != debePermitirse {
					t.Errorf("PuedeCambiarA(%s -> %s) = %v, se esperaba %v", desde, hacia, puede, debePermitirse)
				}

				err := pedido.CambiarEstado(hacia)
				if debePermitirse {
					if err != nil {
						t.Errorf("CambiarEstado(%s -> %s) falló: %v", desde, hacia, err)
					}
					if pedido.Estado != hacia {
						t.Errorf("estado final esperado %s, obtuve %s", hacia, pedido.Estado)
					}
				} else {
					if err == nil {
						t.Errorf("CambiarEstado(%s -> %s) debía fallar y no falló", desde, hacia)
					}
					if pedido.Estado != desde {
						t.Errorf("una transición inválida no debe modificar el estado: quedó en %s, no en %s", pedido.Estado, desde)
					}
				}
			})
		}
	}
}

func TestMaquinaEstados_ErrorEnvuelveErrTransicionInvalida(t *testing.T) {
	pedido := &entidades.Pedido{Estado: entidades.PedidoPendiente}

	err := pedido.CambiarEstado(entidades.PedidoEnviado)
	if err == nil {
		t.Fatal("se esperaba un error")
	}
	if !errors.Is(err, dominio.ErrTransicionInvalida) {
		t.Fatalf("el error debería envolver dominio.ErrTransicionInvalida, obtuve: %v", err)
	}

	var errTransicion *entidades.ErrorTransicionEstado
	if !errors.As(err, &errTransicion) {
		t.Fatal("el error debería poder extraerse como *ErrorTransicionEstado")
	}
	if errTransicion.Desde != entidades.PedidoPendiente || errTransicion.Hacia != entidades.PedidoEnviado {
		t.Fatalf("detalle de la transición incorrecto: %+v", errTransicion)
	}
}

// TestMaquinaEstados_ReservaSeLimpiaAlSalirDePendiente comprueba una regla
// que no es solo "qué transición es válida", sino un EFECTO SECUNDARIO
// de cambiar de estado: ver docs/APRENDIZAJE.md (Fase 2).
func TestMaquinaEstados_ReservaSeLimpiaAlSalirDePendiente(t *testing.T) {
	ahora := time.Now()
	pedido := &entidades.Pedido{Estado: entidades.PedidoPendiente, ReservaExpiraEn: &ahora}

	if err := pedido.CambiarEstado(entidades.PedidoPagado); err != nil {
		t.Fatal(err)
	}
	if pedido.ReservaExpiraEn != nil {
		t.Fatal("ReservaExpiraEn debería limpiarse al salir de 'pendiente'")
	}
}

// TestMaquinaEstados_CaminoFelizCompleto recorre la secuencia normal de un
// pedido, de punta a punta, verificando el estado en cada paso.
func TestMaquinaEstados_CaminoFelizCompleto(t *testing.T) {
	pedido := &entidades.Pedido{Estado: entidades.PedidoPendiente}
	secuencia := []entidades.EstadoPedido{
		entidades.PedidoPagado,
		entidades.PedidoPreparando,
		entidades.PedidoEnviado,
		entidades.PedidoEntregado,
	}
	for _, siguiente := range secuencia {
		if err := pedido.CambiarEstado(siguiente); err != nil {
			t.Fatalf("transición a %s falló: %v", siguiente, err)
		}
	}
	if pedido.Estado != entidades.PedidoEntregado {
		t.Fatalf("estado final esperado 'entregado', obtuve %s", pedido.Estado)
	}
}

// TestMaquinaEstados_ReembolsoDesdeCualquierEstadoPagado comprueba
// explícitamente la regla de negocio "un reembolso es posible desde
// cualquier estado posterior al pago, incluso ya entregado" — una regla
// fácil de romper por accidente si alguien "simplifica" la tabla pensando
// que el reembolso solo debería aplicar a pedidos recién pagados.
func TestMaquinaEstados_ReembolsoDesdeCualquierEstadoPagado(t *testing.T) {
	estadosConReembolsoPosible := []entidades.EstadoPedido{
		entidades.PedidoPagado,
		entidades.PedidoPreparando,
		entidades.PedidoEnviado,
		entidades.PedidoEntregado,
	}
	for _, estado := range estadosConReembolsoPosible {
		pedido := &entidades.Pedido{Estado: estado}
		if err := pedido.CambiarEstado(entidades.PedidoReembolsado); err != nil {
			t.Errorf("reembolso desde %s debería ser válido, falló: %v", estado, err)
		}
	}
}
