package entidades

import (
	"fmt"
	"time"

	"ecommerce/backend/internal/dominio"
)

// ItemCarrito es una línea del carrito: una variante y cuántas unidades.
// A diferencia de LineaPedido, aquí NO se guarda el precio — el carrito es
// un borrador que se puede modificar libremente, y su precio se calcula al
// vuelo (o se recalcula) contra el catálogo actual cada vez que se
// necesita, nunca se "congela" hasta que se convierte en Pedido.
type ItemCarrito struct {
	VarianteID VarianteID
	Cantidad   int
}

// Carrito puede pertenecer a un usuario registrado (UsuarioID distinto de
// nil) o ser anónimo (UsuarioID nil), identificado solo por su propio ID
// — que en la Fase 5 el frontend guardará en una cookie o en localStorage.
// Esto refleja la decisión de la Fase 0 de permitir checkout como
// invitado.
type Carrito struct {
	ID            CarritoID
	UsuarioID     *UsuarioID
	Items         []ItemCarrito
	CreadoEn      time.Time
	ActualizadoEn time.Time
}

// NuevoCarrito crea un carrito vacío. usuarioID es nil para un carrito de
// invitado.
func NuevoCarrito(usuarioID *UsuarioID) *Carrito {
	return &Carrito{
		ID:        NuevoCarritoID(),
		UsuarioID: usuarioID,
	}
}

// AgregarItem añade "cantidad" unidades de una variante al carrito. Si esa
// variante ya estaba en el carrito, suma la cantidad a la línea existente
// en vez de crear una línea duplicada.
func (c *Carrito) AgregarItem(varianteID VarianteID, cantidad int) error {
	if cantidad <= 0 {
		return fmt.Errorf("no se puede agregar %d unidades: %w", cantidad, dominio.ErrCantidadInvalida)
	}

	for i := range c.Items {
		if c.Items[i].VarianteID == varianteID {
			c.Items[i].Cantidad += cantidad
			return nil
		}
	}

	c.Items = append(c.Items, ItemCarrito{VarianteID: varianteID, Cantidad: cantidad})
	return nil
}

// EstablecerCantidad fija la cantidad EXACTA de una variante en el
// carrito (a diferencia de AgregarItem, que suma). Si la variante no
// estaba en el carrito, la agrega; si ya estaba, reemplaza su cantidad.
// Pensado para el típico selector de cantidad del frontend ("cambia a 3
// unidades"), donde el usuario indica el total que quiere, no cuánto
// sumar.
func (c *Carrito) EstablecerCantidad(varianteID VarianteID, cantidad int) error {
	if cantidad <= 0 {
		return fmt.Errorf("no se puede establecer %d unidades: %w", cantidad, dominio.ErrCantidadInvalida)
	}

	for i := range c.Items {
		if c.Items[i].VarianteID == varianteID {
			c.Items[i].Cantidad = cantidad
			return nil
		}
	}

	c.Items = append(c.Items, ItemCarrito{VarianteID: varianteID, Cantidad: cantidad})
	return nil
}

// QuitarItem elimina por completo una variante del carrito, sin importar
// cuántas unidades tuviera. Si la variante no estaba, no hace nada.
func (c *Carrito) QuitarItem(varianteID VarianteID) {
	for i := range c.Items {
		if c.Items[i].VarianteID == varianteID {
			c.Items = append(c.Items[:i], c.Items[i+1:]...)
			return
		}
	}
}

// EstaVacio indica si el carrito no tiene líneas. Se usa antes de permitir
// iniciar un checkout (ver dominio.ErrCarritoVacio).
func (c Carrito) EstaVacio() bool {
	return len(c.Items) == 0
}
