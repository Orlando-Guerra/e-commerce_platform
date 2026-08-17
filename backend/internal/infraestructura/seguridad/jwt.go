package seguridad

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// claimsJWT es la información que viaja DENTRO del token, firmada (no
// cifrada: cualquiera puede leerla, pero nadie puede modificarla sin
// invalidar la firma). Deliberadamente mínima: solo lo necesario para
// identificar al usuario y su rol en cada petición, nada sensible como la
// contraseña.
type claimsJWT struct {
	UsuarioID string `json:"usuario_id"`
	Rol       string `json:"rol"`
	jwt.RegisteredClaims
}

// JWT implementa puertos.GeneradorTokens firmando y verificando JSON Web
// Tokens con HMAC-SHA256, usando un secreto compartido (JWT_SECRET, ver
// backend/.env.example) que solo el servidor conoce.
type JWT struct {
	secreto  []byte
	duracion time.Duration
}

func NuevoJWT(secreto string, duracion time.Duration) *JWT {
	return &JWT{secreto: []byte(secreto), duracion: duracion}
}

func (j *JWT) Generar(usuarioID entidades.UsuarioID, rol entidades.Rol) (string, error) {
	ahora := time.Now()
	claims := claimsJWT{
		UsuarioID: string(usuarioID),
		Rol:       string(rol),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(ahora),
			ExpiresAt: jwt.NewNumericDate(ahora.Add(j.duracion)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	firmado, err := token.SignedString(j.secreto)
	if err != nil {
		return "", fmt.Errorf("firmar token: %w", err)
	}
	return firmado, nil
}

func (j *JWT) Validar(tokenString string) (puertos.ClaimsToken, error) {
	var claims claimsJWT
	token, err := jwt.ParseWithClaims(tokenString, &claims, func(t *jwt.Token) (any, error) {
		// Comprobación de seguridad importante, no solo un detalle
		// técnico: un token JWT declara en su propia cabecera qué
		// algoritmo de firma usa. Si no se verificara esto, un atacante
		// podría mandar un token que diga "alg: none" (sin firma) o que
		// pida verificarse con un algoritmo distinto al que el servidor
		// espera, y en algunas librerías mal configuradas eso basta para
		// colar un token falso. Aquí se exige explícitamente que el
		// algoritmo sea HMAC (el mismo con el que este servidor firma);
		// cualquier otro se rechaza antes de intentar verificar nada.
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("método de firma inesperado: %v", t.Header["alg"])
		}
		return j.secreto, nil
	})
	if err != nil {
		return puertos.ClaimsToken{}, fmt.Errorf("token inválido: %w", err)
	}
	if !token.Valid {
		return puertos.ClaimsToken{}, fmt.Errorf("token inválido")
	}

	return puertos.ClaimsToken{
		UsuarioID: entidades.UsuarioID(claims.UsuarioID),
		Rol:       entidades.Rol(claims.Rol),
	}, nil
}

var _ puertos.GeneradorTokens = (*JWT)(nil)
