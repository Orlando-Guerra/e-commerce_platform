package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// esViolacionUnicidad comprueba si err es un error de Postgres del tipo
// "ya existe una fila que viola una restricción UNIQUE", y si esa
// restricción es la que se llama "nombreRestriccion". Postgres identifica
// este tipo de error con el código SQLSTATE "23505"; pgx lo expone como un
// *pgconn.PgError con ese código y el nombre de la restricción violada.
//
// Se usa para traducir un error de bajo nivel de Postgres a un error de
// negocio del dominio (ej. dominio.ErrEmailYaRegistrado) en vez de dejar
// que el error crudo de SQL se filtre hacia arriba.
func esViolacionUnicidad(err error, nombreRestriccion string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	const codigoViolacionUnicidad = "23505"
	return pgErr.Code == codigoViolacionUnicidad && pgErr.ConstraintName == nombreRestriccion
}

// esViolacionLlaveForanea comprueba si err es un error de Postgres del
// tipo "no se puede borrar/modificar esta fila porque otra fila en otra
// tabla todavía la referencia" (SQLSTATE "23503") — el caso típico es
// intentar borrar una categoría que todavía tiene productos apuntando a
// ella con ON DELETE RESTRICT (el comportamiento por defecto).
func esViolacionLlaveForanea(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	const codigoViolacionLlaveForanea = "23503"
	return pgErr.Code == codigoViolacionLlaveForanea
}
