// Package postgres implementa los puertos del dominio
// (puertos.RepositorioProductos, RepositorioPedidos, etc.) usando
// PostgreSQL a través de pgx/v5. Es un adaptador: el dominio no sabe que
// este paquete existe, solo conoce las interfaces en dominio/puertos.
package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NuevoPool abre un pool de conexiones a Postgres y comprueba que
// responde (Ping) antes de devolverlo, para fallar rápido al arrancar si
// la base de datos no está disponible en vez de fallar más tarde, en la
// primera petición HTTP que la necesite.
func NuevoPool(ctx context.Context, urlConexion string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, urlConexion)
	if err != nil {
		return nil, fmt.Errorf("postgres: no se pudo crear el pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres: no se pudo conectar: %w", err)
	}

	return pool, nil
}
