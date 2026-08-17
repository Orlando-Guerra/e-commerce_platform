package puertos

import "time"

// Reloj abstrae "qué hora es ahora". El dominio y los casos de uso nunca
// llaman a time.Now() directamente: la piden a través de este puerto.
//
// Por qué importa: la lógica de reserva de stock (Fase 3) depende del
// tiempo — "esta reserva vence 15 minutos después de crearse". Si esa
// lógica llamara a time.Now() directamente, un test para comprobar "una
// reserva vencida hace 10 minutos se libera" tendría que usar time.Sleep
// de verdad (lento y poco fiable) o manipular el reloj del sistema
// operativo (invasivo y peligroso). Con Reloj como puerto, el test le pasa
// un reloj falso que devuelve exactamente la hora que el test necesita, y
// la comprobación es instantánea y determinista.
type Reloj interface {
	Ahora() time.Time
}
