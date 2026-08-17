package puertos

import "ecommerce/backend/internal/dominio/entidades"

// HasheadorContrasenas aísla al caso de uso de registro/login del
// algoritmo concreto usado para proteger contraseñas (bcrypt, Fase 4). El
// dominio y los casos de uso solo saben "puedo pedir un hash" y "puedo
// verificar una contraseña contra un hash" — nunca manejan la contraseña
// en texto plano más tiempo del estrictamente necesario, y nunca saben
// CÓMO se calcula el hash.
type HasheadorContrasenas interface {
	Hashear(contrasenaPlana string) (string, error)
	Verificar(hash, contrasenaPlana string) bool
}

// ClaimsToken es la información que un token de sesión válido demuestra
// sobre quién lo tiene: qué usuario es y qué rol tiene. Es deliberadamente
// mínimo — cualquier otro dato del usuario (nombre, email) se consulta al
// repositorio si hace falta, no se mete en el token.
type ClaimsToken struct {
	UsuarioID entidades.UsuarioID
	Rol       entidades.Rol
}

// GeneradorTokens aísla al dominio y a los casos de uso del formato
// concreto del token de sesión (JWT, Fase 4). Permite testear el caso de
// uso "iniciar sesión" con un generador falso que devuelve un token fijo,
// sin firmar JWTs de verdad en cada test — el mismo razonamiento que ya se
// aplicó al puerto PasarelaPago en la Fase 2.
type GeneradorTokens interface {
	Generar(usuarioID entidades.UsuarioID, rol entidades.Rol) (string, error)
	Validar(token string) (ClaimsToken, error)
}
