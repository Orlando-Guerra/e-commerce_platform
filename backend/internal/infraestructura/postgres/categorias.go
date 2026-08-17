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

// RepositorioCategorias implementa puertos.RepositorioCategorias con Postgres.
type RepositorioCategorias struct {
	pool *pgxpool.Pool
}

func NuevoRepositorioCategorias(pool *pgxpool.Pool) *RepositorioCategorias {
	return &RepositorioCategorias{pool: pool}
}

// Guardar inserta la categoría si es nueva, o actualiza sus datos si ya
// existía un registro con ese ID. "ON CONFLICT" es la forma que tiene
// Postgres de decir "si ya existe una fila con esta clave única, en vez de
// fallar con un error, haz esto otro" — así un solo método sirve tanto
// para crear como para editar, sin que el código Go tenga que decidir de
// antemano cuál de los dos casos es.
func (r *RepositorioCategorias) Guardar(ctx context.Context, categoria *entidades.Categoria) error {
	const consulta = `
		INSERT INTO categorias (id, nombre, slug, descripcion)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET
			nombre = EXCLUDED.nombre,
			slug = EXCLUDED.slug,
			descripcion = EXCLUDED.descripcion
	`
	_, err := r.pool.Exec(ctx, consulta, categoria.ID, categoria.Nombre, categoria.Slug, categoria.Descripcion)
	if err != nil {
		return fmt.Errorf("postgres: guardar categoría %s: %w", categoria.ID, err)
	}
	return nil
}

func (r *RepositorioCategorias) ObtenerPorID(ctx context.Context, id entidades.CategoriaID) (*entidades.Categoria, error) {
	const consulta = `SELECT id, nombre, slug, descripcion FROM categorias WHERE id = $1`

	var c entidades.Categoria
	err := r.pool.QueryRow(ctx, consulta, id).Scan(&c.ID, &c.Nombre, &c.Slug, &c.Descripcion)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("categoría %s: %w", id, dominio.ErrNoEncontrado)
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: obtener categoría %s: %w", id, err)
	}
	return &c, nil
}

func (r *RepositorioCategorias) Listar(ctx context.Context) ([]entidades.Categoria, error) {
	const consulta = `SELECT id, nombre, slug, descripcion FROM categorias ORDER BY nombre`

	filas, err := r.pool.Query(ctx, consulta)
	if err != nil {
		return nil, fmt.Errorf("postgres: listar categorías: %w", err)
	}
	defer filas.Close()

	var categorias []entidades.Categoria
	for filas.Next() {
		var c entidades.Categoria
		if err := filas.Scan(&c.ID, &c.Nombre, &c.Slug, &c.Descripcion); err != nil {
			return nil, fmt.Errorf("postgres: leer categoría: %w", err)
		}
		categorias = append(categorias, c)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("postgres: listar categorías: %w", err)
	}
	return categorias, nil
}

func (r *RepositorioCategorias) Eliminar(ctx context.Context, id entidades.CategoriaID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM categorias WHERE id = $1`, id)
	if err != nil {
		if esViolacionLlaveForanea(err) {
			return fmt.Errorf("categoría %s todavía tiene productos: %w", id, dominio.ErrRecursoEnUso)
		}
		return fmt.Errorf("postgres: eliminar categoría %s: %w", id, err)
	}
	return nil
}
