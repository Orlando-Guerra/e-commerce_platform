package entidades

import (
	"fmt"
	"net/mail"
	"strings"
	"time"

	"ecommerce/backend/internal/dominio"
)

type Rol string

const (
	RolCliente       Rol = "cliente"
	RolAdministrador Rol = "administrador"
)

// Usuario es una cuenta con la que se puede iniciar sesión. Guarda solo el
// HASH de la contraseña, nunca la contraseña en sí — el dominio ni sabe
// que ese hash se calcula con bcrypt: eso es un detalle de
// infraestructura/seguridad (Fase 4). Para el dominio, ContrasenaHash es
// simplemente una cadena opaca que se compara, no algo que se calcule.
type Usuario struct {
	ID             UsuarioID
	Nombre         string
	Email          string
	ContrasenaHash string
	Rol            Rol
	CreadoEn       time.Time
}

// NuevoUsuario crea un Usuario con rol "cliente" (el rol por defecto:
// nadie se auto-asigna administrador al registrarse; ese cambio de rol es
// una operación administrativa aparte). Recibe el hash ya calculado, no la
// contraseña en texto plano — calcularlo es responsabilidad de
// infraestructura/seguridad, no del dominio.
func NuevoUsuario(nombre, email, contrasenaHash string) (*Usuario, error) {
	nombre = strings.TrimSpace(nombre)
	// El email se guarda siempre en minúsculas: en la práctica (Gmail,
	// Outlook, prácticamente cualquier proveedor real) la parte local del
	// email no distingue mayúsculas de minúsculas, así que "Ana@x.com" y
	// "ana@x.com" son la MISMA cuenta para cualquier persona común — sin
	// normalizar, alguien podría registrarse dos veces sin darse cuenta
	// (la restricción UNIQUE de la base de datos no lo detectaría), o no
	// poder iniciar sesión ni buscar su propio pedido solo por haber
	// escrito el email con otra combinación de mayúsculas la segunda vez.
	email = strings.ToLower(strings.TrimSpace(email))

	if nombre == "" {
		return nil, fmt.Errorf("el nombre no puede estar vacío: %w", dominio.ErrDatoInvalido)
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, fmt.Errorf("email inválido: %w", dominio.ErrDatoInvalido)
	}
	if contrasenaHash == "" {
		return nil, fmt.Errorf("falta el hash de la contraseña: %w", dominio.ErrDatoInvalido)
	}

	return &Usuario{
		ID:             NuevoUsuarioID(),
		Nombre:         nombre,
		Email:          email,
		ContrasenaHash: contrasenaHash,
		Rol:            RolCliente,
	}, nil
}

// EsAdministrador es un atajo para el chequeo que va a hacer el middleware
// de autorización en la Fase 4 ("¿puede este usuario entrar al panel de
// administración?").
func (u Usuario) EsAdministrador() bool {
	return u.Rol == RolAdministrador
}
