package aplicacion

import (
	"context"

	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// VarianteEntrada describe una variante dentro de una petición de crear o
// actualizar un producto. ID vacío significa "variante nueva"; un ID no
// vacío significa "actualizar esta variante existente, conservando su
// historial de stock" (ver entidades.Variante.ActualizarDatos).
type VarianteEntrada struct {
	ID             entidades.VarianteID
	SKU            string
	Talla          string
	Color          string
	PrecioCentavos entidades.Centavos
}

// CrearProducto es el caso de uso de administración para dar de alta un
// producto nuevo, opcionalmente con sus primeras variantes.
type CrearProducto struct {
	Productos puertos.RepositorioProductos
}

type CrearProductoEntrada struct {
	CategoriaID entidades.CategoriaID
	Nombre      string
	Descripcion string
	ImagenURL   string
	Variantes   []VarianteEntrada
}

func (c CrearProducto) Ejecutar(ctx context.Context, entrada CrearProductoEntrada) (*entidades.Producto, error) {
	producto, err := entidades.NuevoProducto(entrada.CategoriaID, entrada.Nombre, entrada.Descripcion, entrada.ImagenURL)
	if err != nil {
		return nil, err
	}

	for _, v := range entrada.Variantes {
		variante, err := entidades.NuevaVariante(producto.ID, v.SKU, v.Talla, v.Color, v.PrecioCentavos)
		if err != nil {
			return nil, err
		}
		producto.AgregarVariante(*variante)
	}

	if err := c.Productos.Guardar(ctx, producto); err != nil {
		return nil, err
	}
	return producto, nil
}

// ActualizarProducto edita un producto existente y REEMPLAZA su lista
// completa de variantes por la que llega en la entrada: las variantes con
// ID reconocido se actualizan conservando su historial de stock, las de ID
// vacío se crean, y las que existían pero no vienen en la lista se borran
// (mismo comportamiento de "reemplazar el agregado completo" que ya tiene
// RepositorioProductos.Guardar desde la Fase 3).
type ActualizarProducto struct {
	Productos puertos.RepositorioProductos
}

type ActualizarProductoEntrada struct {
	ID          entidades.ProductoID
	CategoriaID entidades.CategoriaID
	Nombre      string
	Descripcion string
	ImagenURL   string
	Variantes   []VarianteEntrada
}

func (c ActualizarProducto) Ejecutar(ctx context.Context, entrada ActualizarProductoEntrada) (*entidades.Producto, error) {
	producto, err := c.Productos.ObtenerPorID(ctx, entrada.ID)
	if err != nil {
		return nil, err
	}

	if err := producto.ActualizarDatos(entrada.CategoriaID, entrada.Nombre, entrada.Descripcion, entrada.ImagenURL); err != nil {
		return nil, err
	}

	variantes := make([]entidades.Variante, 0, len(entrada.Variantes))
	for _, v := range entrada.Variantes {
		if v.ID == "" {
			nueva, err := entidades.NuevaVariante(producto.ID, v.SKU, v.Talla, v.Color, v.PrecioCentavos)
			if err != nil {
				return nil, err
			}
			variantes = append(variantes, *nueva)
			continue
		}

		existente := entidades.Variante{ID: v.ID, ProductoID: producto.ID}
		if err := existente.ActualizarDatos(v.SKU, v.Talla, v.Color, v.PrecioCentavos); err != nil {
			return nil, err
		}
		variantes = append(variantes, existente)
	}
	producto.Variantes = variantes

	if err := c.Productos.Guardar(ctx, producto); err != nil {
		return nil, err
	}
	return producto, nil
}

// EliminarProducto elimina un producto y, en cascada, sus variantes y su
// contador de stock (ver migración 000002). Su historial de movimientos de
// inventario y sus líneas en pedidos ya hechos NO se ven afectados —
// deliberadamente no tienen llave foránea hacia variantes (Fase 3).
type EliminarProducto struct {
	Productos puertos.RepositorioProductos
}

func (c EliminarProducto) Ejecutar(ctx context.Context, id entidades.ProductoID) error {
	return c.Productos.Eliminar(ctx, id)
}
