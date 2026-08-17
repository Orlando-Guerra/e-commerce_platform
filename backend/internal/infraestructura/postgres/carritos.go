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

// RepositorioCarritos implementa puertos.RepositorioCarritos con Postgres.
type RepositorioCarritos struct {
	pool *pgxpool.Pool
}

func NuevoRepositorioCarritos(pool *pgxpool.Pool) *RepositorioCarritos {
	return &RepositorioCarritos{pool: pool}
}

func (r *RepositorioCarritos) Guardar(ctx context.Context, carrito *entidades.Carrito) error {
	return conTransaccion(ctx, r.pool, func(tx pgx.Tx) error {
		const upsertCarrito = `
			INSERT INTO carritos (id, usuario_id)
			VALUES ($1, $2)
			ON CONFLICT (id) DO UPDATE SET
				usuario_id = EXCLUDED.usuario_id,
				actualizado_en = now()
		`
		if _, err := tx.Exec(ctx, upsertCarrito, carrito.ID, carrito.UsuarioID); err != nil {
			return fmt.Errorf("guardar carrito %s: %w", carrito.ID, err)
		}

		// El carrito completo se reemplaza en cada Guardar: primero se
		// borran sus líneas actuales y luego se insertan las vigentes. Es
		// más simple que calcular un "diff" línea por línea, y un carrito
		// tiene pocas líneas — el costo de borrar-y-reinsertar es
		// insignificante frente a la simplicidad que gana el código.
		if _, err := tx.Exec(ctx, `DELETE FROM items_carrito WHERE carrito_id = $1`, carrito.ID); err != nil {
			return fmt.Errorf("limpiar items de carrito %s: %w", carrito.ID, err)
		}

		for _, item := range carrito.Items {
			const insertarItem = `
				INSERT INTO items_carrito (carrito_id, variante_id, cantidad)
				VALUES ($1, $2, $3)
			`
			if _, err := tx.Exec(ctx, insertarItem, carrito.ID, item.VarianteID, item.Cantidad); err != nil {
				return fmt.Errorf("guardar item de carrito %s: %w", carrito.ID, err)
			}
		}

		return nil
	})
}

func (r *RepositorioCarritos) ObtenerPorID(ctx context.Context, id entidades.CarritoID) (*entidades.Carrito, error) {
	const consultaCarrito = `
		SELECT id, usuario_id, creado_en, actualizado_en
		FROM carritos WHERE id = $1
	`
	var c entidades.Carrito
	err := r.pool.QueryRow(ctx, consultaCarrito, id).
		Scan(&c.ID, &c.UsuarioID, &c.CreadoEn, &c.ActualizadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("carrito %s: %w", id, dominio.ErrNoEncontrado)
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: obtener carrito %s: %w", id, err)
	}

	const consultaItems = `
		SELECT variante_id, cantidad FROM items_carrito WHERE carrito_id = $1
	`
	filas, err := r.pool.Query(ctx, consultaItems, id)
	if err != nil {
		return nil, fmt.Errorf("postgres: obtener items de carrito %s: %w", id, err)
	}
	defer filas.Close()

	for filas.Next() {
		var item entidades.ItemCarrito
		if err := filas.Scan(&item.VarianteID, &item.Cantidad); err != nil {
			return nil, fmt.Errorf("postgres: leer item de carrito: %w", err)
		}
		c.Items = append(c.Items, item)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("postgres: obtener items de carrito %s: %w", id, err)
	}

	return &c, nil
}
