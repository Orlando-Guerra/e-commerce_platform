package aplicacion

import (
	"context"

	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

type CrearCategoria struct {
	Categorias puertos.RepositorioCategorias
}

type CrearCategoriaEntrada struct {
	Nombre      string
	Slug        string
	Descripcion string
}

func (c CrearCategoria) Ejecutar(ctx context.Context, entrada CrearCategoriaEntrada) (*entidades.Categoria, error) {
	categoria, err := entidades.NuevaCategoria(entrada.Nombre, entrada.Slug, entrada.Descripcion)
	if err != nil {
		return nil, err
	}
	if err := c.Categorias.Guardar(ctx, categoria); err != nil {
		return nil, err
	}
	return categoria, nil
}

type ActualizarCategoria struct {
	Categorias puertos.RepositorioCategorias
}

type ActualizarCategoriaEntrada struct {
	ID          entidades.CategoriaID
	Nombre      string
	Slug        string
	Descripcion string
}

func (c ActualizarCategoria) Ejecutar(ctx context.Context, entrada ActualizarCategoriaEntrada) (*entidades.Categoria, error) {
	categoria, err := c.Categorias.ObtenerPorID(ctx, entrada.ID)
	if err != nil {
		return nil, err
	}
	if err := categoria.ActualizarDatos(entrada.Nombre, entrada.Slug, entrada.Descripcion); err != nil {
		return nil, err
	}
	if err := c.Categorias.Guardar(ctx, categoria); err != nil {
		return nil, err
	}
	return categoria, nil
}

// EliminarCategoria elimina una categoría. Postgres rechaza el borrado
// (RESTRICT, ver migración 000002) si todavía tiene productos asignados;
// ese error de la base de datos se propaga tal cual desde el repositorio.
type EliminarCategoria struct {
	Categorias puertos.RepositorioCategorias
}

func (c EliminarCategoria) Ejecutar(ctx context.Context, id entidades.CategoriaID) error {
	return c.Categorias.Eliminar(ctx, id)
}
