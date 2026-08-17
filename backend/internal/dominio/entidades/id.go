package entidades

import (
	"crypto/rand"
	"fmt"
)

// Cada entidad tiene su propio tipo de ID (ProductoID, VarianteID, etc.)
// en vez de usar "string" a secas. Es solo un alias sobre string, pero le
// pide al compilador que distinga un ProductoID de un VarianteID: si por
// error se pasa un ID de producto donde se espera uno de variante, el
// código no compila. Con "string" para todo, ese error solo se vería en
// tiempo de ejecución (o nunca, si el bug no se prueba).
type (
	ProductoID   string
	VarianteID   string
	CategoriaID  string
	CarritoID    string
	PedidoID     string
	PagoID       string
	MovimientoID string
	UsuarioID    string
)

// nuevoID genera un identificador único al azar (UUID versión 4) usando
// solo crypto/rand y encoding con fmt — nada de librerías externas de
// UUIDs, porque el dominio no puede importar nada fuera de la librería
// estándar de Go.
func nuevoID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand.Read solo falla si el sistema operativo no puede
		// darnos aleatoriedad — un fallo de entorno tan grave que no hay
		// nada sensato que hacer salvo detener el programa.
		panic("dominio: no se pudo generar un ID aleatorio: " + err.Error())
	}
	b[6] = (b[6] & 0x0f) | 0x40 // versión 4
	b[8] = (b[8] & 0x3f) | 0x80 // variante RFC 4122
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func NuevoProductoID() ProductoID     { return ProductoID(nuevoID()) }
func NuevoVarianteID() VarianteID     { return VarianteID(nuevoID()) }
func NuevoCategoriaID() CategoriaID   { return CategoriaID(nuevoID()) }
func NuevoCarritoID() CarritoID       { return CarritoID(nuevoID()) }
func NuevoPedidoID() PedidoID         { return PedidoID(nuevoID()) }
func NuevoPagoID() PagoID             { return PagoID(nuevoID()) }
func NuevoMovimientoID() MovimientoID { return MovimientoID(nuevoID()) }
func NuevoUsuarioID() UsuarioID       { return UsuarioID(nuevoID()) }
