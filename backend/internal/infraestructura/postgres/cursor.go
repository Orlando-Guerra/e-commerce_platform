package postgres

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"
)

// cursorPaginacion es lo que codifica un cursor de paginación por
// keyset: la posición exacta (creado_en, id) del último registro de la
// página anterior. Es genérico — lo usan tanto el listado de productos
// (Fase 4) como el de pedidos (Fase 7), porque ambas tablas se paginan
// con el mismo criterio de orden (creado_en DESC, id DESC). Se explica en
// detalle en docs/APRENDIZAJE.md (Fase 4) por qué esto es mejor que un
// simple "OFFSET 40".
type cursorPaginacion struct {
	CreadoEn time.Time `json:"c"`
	ID       string    `json:"i"`
}

// codificarCursor convierte la posición en un token opaco de texto. Se
// codifica en base64 para que sea seguro pasarlo en una URL o en un campo
// JSON, y para que quien lo reciba (el frontend) no tenga ninguna razón
// para intentar leerlo o construirlo a mano — es un detalle interno de
// Postgres, no un contrato con el cliente.
func codificarCursor(c cursorPaginacion) (string, error) {
	datos, err := json.Marshal(c)
	if err != nil {
		return "", fmt.Errorf("codificar cursor: %w", err)
	}
	return base64.URLEncoding.EncodeToString(datos), nil
}

func decodificarCursor(token string) (cursorPaginacion, error) {
	datos, err := base64.URLEncoding.DecodeString(token)
	if err != nil {
		return cursorPaginacion{}, fmt.Errorf("cursor inválido: %w", err)
	}
	var c cursorPaginacion
	if err := json.Unmarshal(datos, &c); err != nil {
		return cursorPaginacion{}, fmt.Errorf("cursor inválido: %w", err)
	}
	return c, nil
}
