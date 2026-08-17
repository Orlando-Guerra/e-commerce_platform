// Package dto define los structs que se serializan/deserializan como JSON
// en las peticiones y respuestas HTTP — el "contrato" de la API.
//
// Son structs A PROPÓSITO separados de las entidades del dominio (aunque a
// veces se parezcan mucho campo a campo). Si los handlers serializaran
// directamente una entidades.Usuario a JSON, el campo ContrasenaHash se
// filtraría en la respuesta a menos que alguien recuerde marcarlo con
// `json:"-"` — y ese es exactamente el tipo de error que un DTO explícito
// hace imposible: UsuarioResponse simplemente no tiene ese campo. Además,
// desacopla el contrato HTTP del modelo interno: el dominio puede
// reestructurarse sin romper a los clientes de la API, mientras el mapeo
// entre uno y otro siga funcionando.
package dto

// ErrorResponse es la forma JSON de cualquier respuesta de error de la
// API: {"error": "mensaje en español, seguro de mostrarle al usuario"}.
type ErrorResponse struct {
	Error string `json:"error"`
}
