package aplicacion

import (
	"context"

	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// CrearCarrito crea un carrito vacío nuevo. usuarioID (en la entrada del
// caso de uso, no en el struct del caso de uso) es nil si quien pide el
// carrito es un invitado sin sesión — lo decide el handler HTTP según si
// la petición trae un JWT válido o no.
type CrearCarrito struct {
	Carritos puertos.RepositorioCarritos
}

func (c CrearCarrito) Ejecutar(ctx context.Context, usuarioID *entidades.UsuarioID) (*entidades.Carrito, error) {
	carrito := entidades.NuevoCarrito(usuarioID)
	if err := c.Carritos.Guardar(ctx, carrito); err != nil {
		return nil, err
	}
	return carrito, nil
}

type ObtenerCarrito struct {
	Carritos puertos.RepositorioCarritos
}

func (c ObtenerCarrito) Ejecutar(ctx context.Context, id entidades.CarritoID) (*entidades.Carrito, error) {
	return c.Carritos.ObtenerPorID(ctx, id)
}

// AgregarItemCarrito valida que la variante exista de verdad en el
// catálogo (no cualquier ID que mande el cliente) antes de agregarla al
// carrito. No valida stock disponible aquí — esa comprobación, la que de
// verdad importa, ocurre de forma atómica al iniciar el checkout
// (IniciarCheckout); el carrito es solo un borrador de intención de
// compra, y el stock puede cambiar entre que algo se agrega al carrito y
// el momento real de pagar.
type AgregarItemCarrito struct {
	Carritos  puertos.RepositorioCarritos
	Productos puertos.RepositorioProductos
}

type AgregarItemCarritoEntrada struct {
	CarritoID  entidades.CarritoID
	VarianteID entidades.VarianteID
	Cantidad   int
}

func (c AgregarItemCarrito) Ejecutar(ctx context.Context, entrada AgregarItemCarritoEntrada) (*entidades.Carrito, error) {
	if _, err := c.Productos.ObtenerVariantePorID(ctx, entrada.VarianteID); err != nil {
		return nil, err
	}

	carrito, err := c.Carritos.ObtenerPorID(ctx, entrada.CarritoID)
	if err != nil {
		return nil, err
	}

	if err := carrito.AgregarItem(entrada.VarianteID, entrada.Cantidad); err != nil {
		return nil, err
	}

	if err := c.Carritos.Guardar(ctx, carrito); err != nil {
		return nil, err
	}
	return carrito, nil
}

// ActualizarCantidadCarrito fija la cantidad exacta de una variante ya
// presente en el carrito (ver entidades.Carrito.EstablecerCantidad).
type ActualizarCantidadCarrito struct {
	Carritos puertos.RepositorioCarritos
}

type ActualizarCantidadCarritoEntrada struct {
	CarritoID  entidades.CarritoID
	VarianteID entidades.VarianteID
	Cantidad   int
}

func (c ActualizarCantidadCarrito) Ejecutar(ctx context.Context, entrada ActualizarCantidadCarritoEntrada) (*entidades.Carrito, error) {
	carrito, err := c.Carritos.ObtenerPorID(ctx, entrada.CarritoID)
	if err != nil {
		return nil, err
	}

	if err := carrito.EstablecerCantidad(entrada.VarianteID, entrada.Cantidad); err != nil {
		return nil, err
	}

	if err := c.Carritos.Guardar(ctx, carrito); err != nil {
		return nil, err
	}
	return carrito, nil
}

type QuitarItemCarrito struct {
	Carritos puertos.RepositorioCarritos
}

type QuitarItemCarritoEntrada struct {
	CarritoID  entidades.CarritoID
	VarianteID entidades.VarianteID
}

func (c QuitarItemCarrito) Ejecutar(ctx context.Context, entrada QuitarItemCarritoEntrada) (*entidades.Carrito, error) {
	carrito, err := c.Carritos.ObtenerPorID(ctx, entrada.CarritoID)
	if err != nil {
		return nil, err
	}

	carrito.QuitarItem(entrada.VarianteID)

	if err := c.Carritos.Guardar(ctx, carrito); err != nil {
		return nil, err
	}
	return carrito, nil
}
