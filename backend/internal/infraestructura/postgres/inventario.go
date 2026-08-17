package postgres

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
)

// RepositorioInventario implementa puertos.RepositorioInventario con
// Postgres. Es donde se resuelve el problema clásico de "dos personas
// comprando la última unidad a la vez" — ver RegistrarMovimiento.
type RepositorioInventario struct {
	pool *pgxpool.Pool
}

func NuevoRepositorioInventario(pool *pgxpool.Pool) *RepositorioInventario {
	return &RepositorioInventario{pool: pool}
}

// RegistrarMovimiento aplica un movimiento de inventario de forma atómica
// y segura ante concurrencia.
//
// EL PROBLEMA (retomado del proyecto de reservas): supón que queda 1
// unidad disponible de una variante, y dos clientes distintos, en dos
// peticiones HTTP simultáneas, intentan reservarla al iniciar su checkout.
// Sin ninguna protección, ambas peticiones podrían:
//  1. Leer "disponible = 1" (las dos, al mismo tiempo, antes de que
//     ninguna haya escrito nada todavía).
//  2. Las dos concluir "hay suficiente stock, puedo reservar".
//  3. Las dos escribir su reserva.
//
// Resultado: se vendió la misma unidad dos veces. Esto se llama una
// "condición de carrera" (race condition): el resultado depende de en qué
// orden exacto el sistema operativo decide ejecutar cada paso de cada
// petición, algo que NUNCA se debe dejar al azar cuando hay dinero o
// inventario de por medio.
//
// LA SOLUCIÓN: "SELECT ... FOR UPDATE" le pide a Postgres que, al leer la
// fila de stock_variantes de esta variante, la BLOQUEE hasta que la
// transacción actual termine (con COMMIT o ROLLBACK). Si otra transacción
// intenta leer esa misma fila con FOR UPDATE mientras tanto, Postgres la
// hace ESPERAR — no lee un valor "viejo", literalmente se detiene hasta
// que la primera transacción libera el bloqueo.
//
// Con esto, la secuencia real para el ejemplo de arriba es:
//  1. La petición A hace BEGIN, SELECT ... FOR UPDATE (obtiene el bloqueo,
//     lee disponible=1).
//  2. La petición B hace BEGIN, SELECT ... FOR UPDATE — Postgres la
//     BLOQUEA aquí, esperando a que A suelte la fila.
//  3. A decide "sí hay stock", resta 1, hace UPDATE y COMMIT. El bloqueo
//     se libera.
//  4. Solo AHORA se desbloquea B, que lee disponible=0 (el valor que A
//     acaba de escribir, no el de antes) y decide correctamente "no hay
//     stock", sin reservar nada.
//
// Por qué no basta con "verificar antes de escribir" en el código Go: un
// chequeo como "if stockDisponible(id) >= cantidad { reservar() }" hecho
// con dos consultas SQL separadas (una de lectura, otra de escritura) NO
// es atómico — exactamente el mismo problema puede colarse entre esas dos
// consultas. El bloqueo FOR UPDATE solo funciona porque la lectura Y la
// decisión Y la escritura ocurren dentro de la misma transacción, sobre la
// misma fila bloqueada.
//
// Alternativa considerada y descartada: aislamiento SERIALIZABLE con
// reintentos automáticos ante conflictos. Es más "declarativo" (no hay que
// escribir el FOR UPDATE a mano), pero obliga a programar un bucle de
// reintento en cada operación que pueda chocar, y esos reintentos son más
// difíciles de razonar y probar en un proyecto de aprendizaje que un
// bloqueo explícito sobre una fila conocida.
func (r *RepositorioInventario) RegistrarMovimiento(ctx context.Context, m *entidades.MovimientoInventario) error {
	return conTransaccion(ctx, r.pool, func(tx pgx.Tx) error {
		return aplicarYRegistrarMovimiento(ctx, tx, m)
	})
}

// RegistrarMovimientos aplica varios movimientos como una sola transacción
// ("todo o nada"): si cualquiera de ellos deja a alguna variante con stock
// insuficiente, TODOS se revierten — nunca queda un checkout con solo
// algunos de sus productos reservados.
//
// Los movimientos se ordenan por VarianteID ANTES de bloquear ninguna fila.
// Esto evita un interbloqueo (deadlock): si un checkout reserva las
// variantes A y B, y bloqueara A y luego B, mientras que otro checkout
// concurrente reserva las mismas dos variantes pero bloqueara B y luego A,
// cada transacción podría terminar esperando a que la otra suelte una fila
// que la otra también está esperando — las dos se quedan esperando para
// siempre. Si TODAS las transacciones bloquean las filas siempre en el
// mismo orden (aquí, por ID de variante), esa situación es imposible: la
// que llega segunda siempre espera a la primera en la misma fila, nunca al
// revés.
func (r *RepositorioInventario) RegistrarMovimientos(ctx context.Context, movimientos []entidades.MovimientoInventario) error {
	if len(movimientos) == 0 {
		return nil
	}

	ordenados := make([]entidades.MovimientoInventario, len(movimientos))
	copy(ordenados, movimientos)
	sort.Slice(ordenados, func(i, j int) bool {
		return ordenados[i].VarianteID < ordenados[j].VarianteID
	})

	return conTransaccion(ctx, r.pool, func(tx pgx.Tx) error {
		for i := range ordenados {
			if err := aplicarYRegistrarMovimiento(ctx, tx, &ordenados[i]); err != nil {
				return err
			}
		}
		return nil
	})
}

// aplicarYRegistrarMovimiento contiene la lógica compartida por
// RegistrarMovimiento y RegistrarMovimientos: bloquear la fila de stock de
// la variante, calcular el nuevo (disponible, reservado), actualizarla, y
// dejar constancia del movimiento en el historial. Se explica el porqué
// del bloqueo "SELECT ... FOR UPDATE" —el problema real que resuelve— con
// el ejemplo completo de la última unidad concurrente, documentado en
// RegistrarMovimiento.
func aplicarYRegistrarMovimiento(ctx context.Context, tx pgx.Tx, m *entidades.MovimientoInventario) error {
	var disponible, reservado int
	err := tx.QueryRow(ctx,
		`SELECT disponible, reservado FROM stock_variantes WHERE variante_id = $1 FOR UPDATE`,
		m.VarianteID,
	).Scan(&disponible, &reservado)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("variante %s: %w", m.VarianteID, dominio.ErrNoEncontrado)
	}
	if err != nil {
		return fmt.Errorf("bloquear stock de la variante %s: %w", m.VarianteID, err)
	}

	nuevoDisponible, nuevoReservado, err := aplicarMovimiento(m.Tipo, m.Cantidad, disponible, reservado)
	if err != nil {
		return err
	}

	const actualizarStock = `
		UPDATE stock_variantes SET disponible = $1, reservado = $2
		WHERE variante_id = $3
	`
	if _, err := tx.Exec(ctx, actualizarStock, nuevoDisponible, nuevoReservado, m.VarianteID); err != nil {
		return fmt.Errorf("actualizar stock de la variante %s: %w", m.VarianteID, err)
	}

	const insertarMovimiento = `
		INSERT INTO movimientos_inventario (id, variante_id, tipo, cantidad, pedido_id, motivo)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err = tx.Exec(ctx, insertarMovimiento, m.ID, m.VarianteID, m.Tipo, m.Cantidad, m.PedidoID, m.Motivo)
	if err != nil {
		return fmt.Errorf("registrar movimiento de la variante %s: %w", m.VarianteID, err)
	}

	return nil
}

// aplicarMovimiento calcula el nuevo (disponible, reservado) según el tipo
// de movimiento, siguiendo la tabla documentada en
// entidades.TipoMovimientoInventario, y rechaza el movimiento si dejaría
// cualquiera de las dos bolsas en negativo.
func aplicarMovimiento(tipo entidades.TipoMovimientoInventario, cantidad, disponible, reservado int) (nuevoDisponible, nuevoReservado int, err error) {
	switch tipo {
	case entidades.MovimientoEntrada, entidades.MovimientoAjuste:
		disponible += cantidad
	case entidades.MovimientoReserva, entidades.MovimientoLiberacion:
		disponible += cantidad
		reservado -= cantidad
	case entidades.MovimientoSalidaPorVenta:
		reservado += cantidad
	default:
		return 0, 0, fmt.Errorf("tipo de movimiento de inventario desconocido: %q", tipo)
	}

	if disponible < 0 || reservado < 0 {
		return 0, 0, fmt.Errorf(
			"%w: quedarían %d disponibles y %d reservadas",
			dominio.ErrStockInsuficiente, disponible, reservado,
		)
	}
	return disponible, reservado, nil
}

// StockDisponible lee el stock disponible actual de una variante. No
// necesita bloqueo: es una lectura de un solo valor para mostrar en el
// catálogo, no el primer paso de una operación de escritura — el bloqueo
// solo hace falta cuando, dentro de la MISMA transacción, se va a decidir
// y escribir algo basado en lo leído (como en RegistrarMovimiento).
func (r *RepositorioInventario) StockDisponible(ctx context.Context, varianteID entidades.VarianteID) (int, error) {
	var disponible int
	err := r.pool.QueryRow(ctx,
		`SELECT disponible FROM stock_variantes WHERE variante_id = $1`,
		varianteID,
	).Scan(&disponible)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("variante %s: %w", varianteID, dominio.ErrNoEncontrado)
	}
	if err != nil {
		return 0, fmt.Errorf("postgres: obtener stock de la variante %s: %w", varianteID, err)
	}
	return disponible, nil
}
