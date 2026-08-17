package aplicacion

import (
	"context"
	"errors"
	"fmt"

	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// IniciarSesion es el caso de uso "verificar credenciales y emitir un
// token de sesión".
type IniciarSesion struct {
	Usuarios  puertos.RepositorioUsuarios
	Hasheador puertos.HasheadorContrasenas
	Tokens    puertos.GeneradorTokens
}

type IniciarSesionEntrada struct {
	Email           string
	ContrasenaPlana string
}

type IniciarSesionSalida struct {
	Token   string
	Usuario entidades.Usuario
}

// Ejecutar devuelve SIEMPRE el mismo error, dominio.ErrCredencialesInvalidas,
// tanto si el email no existe como si la contraseña es incorrecta —
// a propósito, para no darle a un atacante una forma de averiguar qué
// emails están registrados probando login uno por uno ("enumeración de
// usuarios"). Un mensaje como "ese email no existe" parece más amigable,
// pero es información que ayuda más a un atacante que a un usuario
// legítimo (que de todas formas verá "credenciales inválidas" y sabrá
// revisar ambos datos).
func (c IniciarSesion) Ejecutar(ctx context.Context, entrada IniciarSesionEntrada) (IniciarSesionSalida, error) {
	usuario, err := c.Usuarios.ObtenerPorEmail(ctx, entrada.Email)
	if err != nil {
		if errors.Is(err, dominio.ErrNoEncontrado) {
			return IniciarSesionSalida{}, dominio.ErrCredencialesInvalidas
		}
		return IniciarSesionSalida{}, err
	}

	if !c.Hasheador.Verificar(usuario.ContrasenaHash, entrada.ContrasenaPlana) {
		return IniciarSesionSalida{}, dominio.ErrCredencialesInvalidas
	}

	token, err := c.Tokens.Generar(usuario.ID, usuario.Rol)
	if err != nil {
		return IniciarSesionSalida{}, fmt.Errorf("generar token: %w", err)
	}

	return IniciarSesionSalida{Token: token, Usuario: *usuario}, nil
}
