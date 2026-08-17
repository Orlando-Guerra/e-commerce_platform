// Package aplicacion contiene los CASOS DE USO: la orquestación de las
// reglas de negocio del dominio para cumplir una acción completa (registrar
// un usuario, iniciar sesión, listar el catálogo...). Un caso de uso usa
// entidades y puertos del dominio, pero nunca sabe qué hay detrás de un
// puerto — ni que la base de datos es Postgres, ni que el hash de
// contraseñas es bcrypt. Eso es lo que hace posible testear cada caso de
// uso con dobles de prueba en vez de infraestructura real (ver
// docs/ARQUITECTURA.md).
package aplicacion

import (
	"context"
	"fmt"

	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// longitudMinimaContrasena es una regla de negocio simple para reducir
// contraseñas trivialmente débiles. No es la única línea de defensa —
// bcrypt (Fase 4) hace que incluso una contraseña robada sea cara de
// probar por fuerza bruta — pero rechazar "123" en el registro evita el
// caso más obvio.
const longitudMinimaContrasena = 8

// RegistrarUsuario es el caso de uso "crear una cuenta nueva".
type RegistrarUsuario struct {
	Usuarios  puertos.RepositorioUsuarios
	Hasheador puertos.HasheadorContrasenas
}

type RegistrarUsuarioEntrada struct {
	Nombre          string
	Email           string
	ContrasenaPlana string
}

// Ejecutar valida y crea el usuario. La contraseña en texto plano nunca se
// guarda ni se registra en ningún log: se hashea aquí mismo, y de ahí en
// adelante solo existe el hash.
func (c RegistrarUsuario) Ejecutar(ctx context.Context, entrada RegistrarUsuarioEntrada) (*entidades.Usuario, error) {
	if len(entrada.ContrasenaPlana) < longitudMinimaContrasena {
		return nil, fmt.Errorf("la contraseña debe tener al menos %d caracteres: %w", longitudMinimaContrasena, dominio.ErrDatoInvalido)
	}

	hash, err := c.Hasheador.Hashear(entrada.ContrasenaPlana)
	if err != nil {
		return nil, fmt.Errorf("hashear contraseña: %w", err)
	}

	usuario, err := entidades.NuevoUsuario(entrada.Nombre, entrada.Email, hash)
	if err != nil {
		return nil, err
	}

	if err := c.Usuarios.Guardar(ctx, usuario); err != nil {
		return nil, err
	}

	return usuario, nil
}
