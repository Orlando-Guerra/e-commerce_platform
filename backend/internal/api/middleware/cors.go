// Package middleware contiene funciones que envuelven un http.Handler para
// añadirle comportamiento transversal (CORS, logging, autenticación, etc.)
// sin que cada handler tenga que preocuparse por ello.
package middleware

import "net/http"

// CORS envuelve un handler para permitir que el frontend (que corre en un
// origen distinto, ej. http://localhost:5173) pueda llamar a esta API
// (que corre en http://localhost:8080).
//
// origenesPermitidos es la lista blanca de orígenes autorizados, tomada de
// la variable de entorno CORS_ALLOWED_ORIGINS. Nunca se usa "*" aquí porque
// la API va a manejar cookies/credenciales de sesión más adelante, y los
// navegadores prohíben combinar "*" con credenciales.
func CORS(origenesPermitidos []string) func(http.Handler) http.Handler {
	permitido := make(map[string]bool, len(origenesPermitidos))
	for _, origen := range origenesPermitidos {
		permitido[origen] = true
	}

	return func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origen := r.Header.Get("Origin")
			if permitido[origen] {
				w.Header().Set("Access-Control-Allow-Origin", origen)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			}

			// El navegador manda una petición OPTIONS "preflight" antes de
			// la petición real cuando esta usa métodos o cabeceras que no
			// son las triviales de un formulario HTML. Aquí la respondemos
			// directamente con 204 y no dejamos que siga al handler real.
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			siguiente.ServeHTTP(w, r)
		})
	}
}
