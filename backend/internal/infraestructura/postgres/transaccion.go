package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// conTransaccion ejecuta fn dentro de una transacción de Postgres: si fn
// devuelve error, la transacción se revierte (rollback) y ese error se
// propaga; si fn termina bien, la transacción se confirma (commit).
//
// Se usa en cualquier operación que tenga que escribir en más de una
// tabla de forma atómica — por ejemplo, guardar un Producto junto con
// todas sus Variantes, o registrar un movimiento de inventario a la vez
// que se actualiza el contador de stock_variantes (ver inventario.go,
// donde además se usa una transacción con un bloqueo de fila explícito
// para resolver la concurrencia al reservar stock).
func conTransaccion(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres: no se pudo iniciar la transacción: %w", err)
	}
	// Si fn ya hizo commit, este Rollback no hace nada (pgx lo ignora sobre
	// una tx ya finalizada). Es la red de seguridad para cualquier salida
	// anticipada (error o panic) que no haya llegado al Commit.
	defer tx.Rollback(ctx)

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres: no se pudo confirmar la transacción: %w", err)
	}
	return nil
}
