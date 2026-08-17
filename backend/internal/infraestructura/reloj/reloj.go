// Package reloj implementa puertos.Reloj con el reloj real del sistema.
// Es el adaptador de producción; en los tests se usa en su lugar un reloj
// falso que devuelve una hora fija o controlada (ver
// docs/APRENDIZAJE.md, Fase 2, sobre por qué el dominio nunca llama a
// time.Now() directamente).
package reloj

import (
	"time"

	"ecommerce/backend/internal/dominio/puertos"
)

// Real implementa puertos.Reloj devolviendo la hora real de la máquina.
type Real struct{}

func (Real) Ahora() time.Time {
	return time.Now()
}

var _ puertos.Reloj = Real{}
