package middleware

import (
	"context"
	"net/http"
	"strings"

	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

type claveContexto string

const claveClaims claveContexto = "claims"

// Autenticacion exige un token JWT válido en la cabecera
// "Authorization: Bearer <token>". Si es válido, guarda sus claims en el
// contexto de la petición (con ClaimsDesdeContexto los recupera cualquier
// handler o middleware más adelante en la cadena, como RequerirAdmin).
//
// Esta comprobación es solo de AUTENTICACIÓN ("¿quién eres?"): no decide
// si el usuario puede hacer lo que está pidiendo, solo confirma su
// identidad. Esa segunda pregunta (autorización, "¿puedes hacer esto?")
// es responsabilidad de RequerirAdmin, un middleware aparte — separar las
// dos permite componerlas: rutas que solo necesitan saber quién eres
// (ej. "mi perfil") usan solo Autenticacion, rutas de administración usan
// las dos encadenadas.
func Autenticacion(tokens puertos.GeneradorTokens) func(http.Handler) http.Handler {
	return func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cabecera := r.Header.Get("Authorization")
			const prefijo = "Bearer "
			if !strings.HasPrefix(cabecera, prefijo) {
				escribirErrorAuth(w, http.StatusUnauthorized, "falta el token de autenticación")
				return
			}

			token := strings.TrimPrefix(cabecera, prefijo)
			claims, err := tokens.Validar(token)
			if err != nil {
				escribirErrorAuth(w, http.StatusUnauthorized, "token inválido o expirado")
				return
			}

			ctx := context.WithValue(r.Context(), claveClaims, claims)
			siguiente.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequerirAdmin exige que la petición ya haya pasado por Autenticacion Y
// que el usuario tenga rol de administrador. Se usa encadenado DESPUÉS de
// Autenticacion en las rutas de administración.
func RequerirAdmin(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := ClaimsDesdeContexto(r.Context())
		if !ok || claims.Rol != entidades.RolAdministrador {
			escribirErrorAuth(w, http.StatusForbidden, "se requiere rol de administrador")
			return
		}
		siguiente.ServeHTTP(w, r)
	})
}

// ClaimsDesdeContexto recupera las claims del token que Autenticacion
// guardó en el contexto de la petición. El segundo valor es false si la
// petición nunca pasó por el middleware Autenticacion.
func ClaimsDesdeContexto(ctx context.Context) (puertos.ClaimsToken, bool) {
	claims, ok := ctx.Value(claveClaims).(puertos.ClaimsToken)
	return claims, ok
}

func escribirErrorAuth(w http.ResponseWriter, status int, mensaje string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write([]byte(`{"error":"` + mensaje + `"}`))
}
