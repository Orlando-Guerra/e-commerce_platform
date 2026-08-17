package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// RepositorioEventosWebhook implementa puertos.RepositorioEventosWebhook
// con Postgres.
type RepositorioEventosWebhook struct {
	pool *pgxpool.Pool
}

func NuevoRepositorioEventosWebhook(pool *pgxpool.Pool) *RepositorioEventosWebhook {
	return &RepositorioEventosWebhook{pool: pool}
}

// RegistrarSiEsNuevo es TODA la idempotencia de este proyecto en una sola
// instrucción SQL. La restricción UNIQUE de la columna "id" (es la clave
// primaria de la tabla eventos_webhook, migración 000009) hace el trabajo
// pesado: "INSERT ... ON CONFLICT DO NOTHING" intenta insertar la fila, y
// si ya existe una con ese id, simplemente no hace nada — sin lanzar un
// error, sin necesitar un SELECT previo para "comprobar si ya existe".
//
// Por qué esto es atómico y un SELECT-luego-INSERT no lo sería: con dos
// consultas separadas ("SELECT ... ¿existe? si no, INSERT"), dos webhooks
// duplicados que llegaran casi al mismo tiempo podrían las dos pasar el
// SELECT (ninguna ve todavía la fila de la otra) y las dos proceder a
// insertar — la misma condición de carrera que ya se resolvió para el
// stock en la Fase 3, aplicada aquí a "¿ya vi este evento?". Con una sola
// instrucción atómica, Postgres garantiza que, aunque lleguen dos
// peticiones con el mismo id al mismo tiempo, como mucho UNA consigue
// insertar la fila.
//
// pgx.CommandTag.RowsAffected() dice cuántas filas tocó el INSERT: 1 si
// se insertó de verdad (evento nuevo), 0 si "ON CONFLICT DO NOTHING" no
// hizo nada (evento ya visto antes). Esa cifra es exactamente la
// respuesta a "¿es nuevo?".
func (r *RepositorioEventosWebhook) RegistrarSiEsNuevo(ctx context.Context, eventoID string, tipo string) (bool, error) {
	const consulta = `
		INSERT INTO eventos_webhook (id, tipo)
		VALUES ($1, $2)
		ON CONFLICT (id) DO NOTHING
	`
	etiqueta, err := r.pool.Exec(ctx, consulta, eventoID, tipo)
	if err != nil {
		return false, fmt.Errorf("postgres: registrar evento de webhook %s: %w", eventoID, err)
	}
	return etiqueta.RowsAffected() == 1, nil
}
