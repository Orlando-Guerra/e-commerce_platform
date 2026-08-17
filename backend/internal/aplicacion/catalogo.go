package aplicacion

import (
	"context"

	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// ListarProductos es el caso de uso detrás del catálogo público: listado
// paginado, con filtros de categoría, precio y búsqueda por nombre.
//
// Es un caso de uso deliberadamente delgado (solo reenvía la llamada al
// repositorio): aun así vale la pena que exista, en vez de que el handler
// HTTP llame directo al repositorio, porque mantiene la regla de capas del
// proyecto (api → aplicacion → dominio, nunca api → infraestructura
// directamente) y hace que los handlers se puedan testear contra un caso
// de uso falso sin tocar Postgres.
type ListarProductos struct {
	Productos puertos.RepositorioProductos
}

func (c ListarProductos) Ejecutar(ctx context.Context, filtro puertos.FiltroProductos) (puertos.PaginaProductos, error) {
	return c.Productos.Listar(ctx, filtro)
}

// ObtenerProducto es el caso de uso del detalle de un producto.
type ObtenerProducto struct {
	Productos puertos.RepositorioProductos
}

func (c ObtenerProducto) Ejecutar(ctx context.Context, id entidades.ProductoID) (*entidades.Producto, error) {
	return c.Productos.ObtenerPorID(ctx, id)
}

// ListarCategorias es el caso de uso para poblar los filtros de categoría
// del catálogo.
type ListarCategorias struct {
	Categorias puertos.RepositorioCategorias
}

func (c ListarCategorias) Ejecutar(ctx context.Context) ([]entidades.Categoria, error) {
	return c.Categorias.Listar(ctx)
}

// VarianteDetalle es una variante junto con el nombre e imagen de su
// producto — lo que hace falta para mostrar una línea del carrito (el
// carrito en sí, ver entidades.Carrito, solo guarda VarianteID +
// Cantidad, nunca precio ni nombre).
type VarianteDetalle struct {
	Variante       entidades.Variante
	NombreProducto string
	ImagenURL      string
}

// ObtenerVarianteDetalle es el caso de uso detrás de mostrar una línea
// del carrito con su nombre, imagen y precio ACTUALES del catálogo (no
// los que tenía cuando se agregó — el carrito es un borrador, ver
// entidades.ItemCarrito).
type ObtenerVarianteDetalle struct {
	Productos puertos.RepositorioProductos
}

func (c ObtenerVarianteDetalle) Ejecutar(ctx context.Context, id entidades.VarianteID) (VarianteDetalle, error) {
	variante, err := c.Productos.ObtenerVariantePorID(ctx, id)
	if err != nil {
		return VarianteDetalle{}, err
	}

	nombre, imagenURL, err := c.Productos.ObtenerResumenProducto(ctx, variante.ProductoID)
	if err != nil {
		return VarianteDetalle{}, err
	}

	return VarianteDetalle{Variante: *variante, NombreProducto: nombre, ImagenURL: imagenURL}, nil
}
