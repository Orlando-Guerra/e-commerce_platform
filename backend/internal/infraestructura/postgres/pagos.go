package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
)

// RepositorioPagos implementa puertos.RepositorioPagos con Postgres.
type RepositorioPagos struct {
	pool *pgxpool.Pool
}

func NuevoRepositorioPagos(pool *pgxpool.Pool) *RepositorioPagos {
	return &RepositorioPagos{pool: pool}
}

func (r *RepositorioPagos) Guardar(ctx context.Context, pago *entidades.Pago) error {
	const consulta = `
		INSERT INTO pagos (id, pedido_id, referencia_proveedor, monto_centavos, estado)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			estado = EXCLUDED.estado,
			actualizado_en = now()
	`
	_, err := r.pool.Exec(ctx, consulta, pago.ID, pago.PedidoID, pago.ReferenciaProveedor, pago.Monto, pago.Estado)
	if err != nil {
		return fmt.Errorf("postgres: guardar pago %s: %w", pago.ID, err)
	}
	return nil
}

func (r *RepositorioPagos) ObtenerPorReferenciaProveedor(ctx context.Context, referencia string) (*entidades.Pago, error) {
	const consulta = `
		SELECT id, pedido_id, referencia_proveedor, monto_centavos, estado, creado_en, actualizado_en
		FROM pagos WHERE referencia_proveedor = $1
	`
	var p entidades.Pago
	err := r.pool.QueryRow(ctx, consulta, referencia).
		Scan(&p.ID, &p.PedidoID, &p.ReferenciaProveedor, &p.Monto, &p.Estado, &p.CreadoEn, &p.ActualizadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("pago con referencia %s: %w", referencia, dominio.ErrNoEncontrado)
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: obtener pago por referencia: %w", err)
	}
	return &p, nil
}

func (r *RepositorioPagos) ObtenerPorPedidoID(ctx context.Context, pedidoID entidades.PedidoID) ([]entidades.Pago, error) {
	const consulta = `
		SELECT id, pedido_id, referencia_proveedor, monto_centavos, estado, creado_en, actualizado_en
		FROM pagos WHERE pedido_id = $1 ORDER BY creado_en
	`
	filas, err := r.pool.Query(ctx, consulta, pedidoID)
	if err != nil {
		return nil, fmt.Errorf("postgres: obtener pagos del pedido %s: %w", pedidoID, err)
	}
	defer filas.Close()

	var pagos []entidades.Pago
	for filas.Next() {
		var p entidades.Pago
		if err := filas.Scan(&p.ID, &p.PedidoID, &p.ReferenciaProveedor, &p.Monto, &p.Estado, &p.CreadoEn, &p.ActualizadoEn); err != nil {
			return nil, fmt.Errorf("postgres: leer pago: %w", err)
		}
		pagos = append(pagos, p)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("postgres: obtener pagos del pedido %s: %w", pedidoID, err)
	}
	return pagos, nil
}
