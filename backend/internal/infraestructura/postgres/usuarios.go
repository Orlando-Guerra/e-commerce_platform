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

// RepositorioUsuarios implementa puertos.RepositorioUsuarios con Postgres.
type RepositorioUsuarios struct {
	pool *pgxpool.Pool
}

func NuevoRepositorioUsuarios(pool *pgxpool.Pool) *RepositorioUsuarios {
	return &RepositorioUsuarios{pool: pool}
}

func (r *RepositorioUsuarios) Guardar(ctx context.Context, usuario *entidades.Usuario) error {
	const consulta = `
		INSERT INTO usuarios (id, nombre, email, contrasena_hash, rol)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			nombre = EXCLUDED.nombre,
			email = EXCLUDED.email,
			contrasena_hash = EXCLUDED.contrasena_hash,
			rol = EXCLUDED.rol
	`
	_, err := r.pool.Exec(ctx, consulta, usuario.ID, usuario.Nombre, usuario.Email, usuario.ContrasenaHash, usuario.Rol)
	if err != nil {
		if esViolacionUnicidad(err, "usuarios_email_unico") {
			return fmt.Errorf("email %s: %w", usuario.Email, dominio.ErrEmailYaRegistrado)
		}
		return fmt.Errorf("postgres: guardar usuario %s: %w", usuario.ID, err)
	}
	return nil
}

func (r *RepositorioUsuarios) ObtenerPorID(ctx context.Context, id entidades.UsuarioID) (*entidades.Usuario, error) {
	const consulta = `
		SELECT id, nombre, email, contrasena_hash, rol, creado_en
		FROM usuarios WHERE id = $1
	`
	var u entidades.Usuario
	err := r.pool.QueryRow(ctx, consulta, id).
		Scan(&u.ID, &u.Nombre, &u.Email, &u.ContrasenaHash, &u.Rol, &u.CreadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("usuario %s: %w", id, dominio.ErrNoEncontrado)
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: obtener usuario %s: %w", id, err)
	}
	return &u, nil
}

// ObtenerPorEmail compara con LOWER() en vez de un "=" directo — aunque
// entidades.NuevoUsuario ya normaliza el email a minúsculas antes de
// guardarlo, esta comparación es una segunda capa de seguridad: cubre
// cuentas que pudieran haberse creado antes de esa normalización, y no
// depende de que TODO el código que alguna vez inserte en esta tabla se
// acuerde de normalizar primero.
func (r *RepositorioUsuarios) ObtenerPorEmail(ctx context.Context, email string) (*entidades.Usuario, error) {
	const consulta = `
		SELECT id, nombre, email, contrasena_hash, rol, creado_en
		FROM usuarios WHERE LOWER(email) = LOWER($1)
	`
	var u entidades.Usuario
	err := r.pool.QueryRow(ctx, consulta, email).
		Scan(&u.ID, &u.Nombre, &u.Email, &u.ContrasenaHash, &u.Rol, &u.CreadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("usuario con email %s: %w", email, dominio.ErrNoEncontrado)
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: obtener usuario por email: %w", err)
	}
	return &u, nil
}
