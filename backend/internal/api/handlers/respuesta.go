// Package handlers traduce peticiones HTTP a llamadas a casos de uso de
// aplicacion, y sus resultados de vuelta a JSON. Es la capa más externa:
// depende de aplicacion y de dto, pero aplicacion nunca depende de ella —
// los casos de uso no saben que existe HTTP.
package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"ecommerce/backend/internal/api/dto"
	"ecommerce/backend/internal/dominio"
)

func escribirJSON(w http.ResponseWriter, status int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if cuerpo != nil {
		json.NewEncoder(w).Encode(cuerpo)
	}
}

func escribirError(w http.ResponseWriter, status int, mensaje string) {
	escribirJSON(w, status, dto.ErrorResponse{Error: mensaje})
}

// manejarError traduce un error del dominio o de un caso de uso al código
// de estado HTTP correspondiente. Usa errors.Is porque los errores llegan
// aquí envueltos (con fmt.Errorf("...: %w", ...)) en varias capas —
// errors.Is atraviesa todos esos envoltorios para comparar contra el
// error centinela real.
//
// El caso "default" (error no reconocido) es importante por seguridad:
// se registra el error COMPLETO en el log del servidor (para poder
// depurarlo), pero al cliente solo se le devuelve un mensaje genérico. Si
// se le devolviera el error real, un fallo interno de Postgres (que puede
// mencionar nombres de tablas, columnas, o incluso fragmentos de la
// consulta SQL) quedaría expuesto a cualquiera que llame a la API.
func manejarError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, dominio.ErrNoEncontrado):
		escribirError(w, http.StatusNotFound, "recurso no encontrado")
	case errors.Is(err, dominio.ErrDatoInvalido),
		errors.Is(err, dominio.ErrCantidadInvalida),
		errors.Is(err, dominio.ErrCarritoVacio):
		escribirError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, dominio.ErrEmailYaRegistrado):
		escribirError(w, http.StatusConflict, err.Error())
	case errors.Is(err, dominio.ErrCredencialesInvalidas):
		escribirError(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, dominio.ErrStockInsuficiente),
		errors.Is(err, dominio.ErrTransicionInvalida),
		errors.Is(err, dominio.ErrRecursoEnUso):
		escribirError(w, http.StatusConflict, err.Error())
	default:
		log.Printf("error interno: %v", err)
		escribirError(w, http.StatusInternalServerError, "error interno del servidor")
	}
}

// decodificarJSON lee y decodifica el cuerpo JSON de la petición. Devuelve
// false (y ya escribió la respuesta de error) si el cuerpo no es JSON
// válido, para que el handler que llama simplemente haga
// "if !decodificarJSON(...) { return }".
func decodificarJSON(w http.ResponseWriter, r *http.Request, destino any) bool {
	if err := json.NewDecoder(r.Body).Decode(destino); err != nil {
		escribirError(w, http.StatusBadRequest, "cuerpo de la petición inválido: se esperaba JSON")
		return false
	}
	return true
}
