package aplicacion_test

import (
	"context"
	"errors"
	"testing"

	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio"
)

func TestCrearCategoria_Exito(t *testing.T) {
	repo := nuevoRepoCategoriasFalso()
	caso := aplicacion.CrearCategoria{Categorias: repo}

	categoria, err := caso.Ejecutar(context.Background(), aplicacion.CrearCategoriaEntrada{
		Nombre: "Camisetas", Slug: "camisetas", Descripcion: "desc",
	})
	if err != nil {
		t.Fatal(err)
	}
	if categoria.ID == "" {
		t.Fatal("se esperaba un ID asignado")
	}
}

func TestCrearCategoria_SlugVacioRechazado(t *testing.T) {
	repo := nuevoRepoCategoriasFalso()
	caso := aplicacion.CrearCategoria{Categorias: repo}

	_, err := caso.Ejecutar(context.Background(), aplicacion.CrearCategoriaEntrada{
		Nombre: "Camisetas", Slug: "  ",
	})
	if !errors.Is(err, dominio.ErrDatoInvalido) {
		t.Fatalf("esperaba ErrDatoInvalido, obtuve: %v", err)
	}
}

func TestActualizarCategoria_ConservaIDYCambiaDatos(t *testing.T) {
	repo := nuevoRepoCategoriasFalso()
	ctx := context.Background()
	categoria, err := aplicacion.CrearCategoria{Categorias: repo}.Ejecutar(ctx, aplicacion.CrearCategoriaEntrada{
		Nombre: "Camisetas", Slug: "camisetas",
	})
	if err != nil {
		t.Fatal(err)
	}

	actualizada, err := aplicacion.ActualizarCategoria{Categorias: repo}.Ejecutar(ctx, aplicacion.ActualizarCategoriaEntrada{
		ID: categoria.ID, Nombre: "Playeras", Slug: "playeras",
	})
	if err != nil {
		t.Fatal(err)
	}
	if actualizada.ID != categoria.ID {
		t.Fatalf("el ID debía conservarse, esperaba %q, obtuve %q", categoria.ID, actualizada.ID)
	}
	if actualizada.Nombre != "Playeras" || actualizada.Slug != "playeras" {
		t.Fatalf("los datos no se actualizaron correctamente: %+v", actualizada)
	}
}

func TestActualizarCategoria_NoExisteDevuelveErrNoEncontrado(t *testing.T) {
	repo := nuevoRepoCategoriasFalso()
	_, err := aplicacion.ActualizarCategoria{Categorias: repo}.Ejecutar(context.Background(), aplicacion.ActualizarCategoriaEntrada{
		ID: "no-existe", Nombre: "X", Slug: "x",
	})
	if !errors.Is(err, dominio.ErrNoEncontrado) {
		t.Fatalf("esperaba ErrNoEncontrado, obtuve: %v", err)
	}
}

func TestEliminarCategoria_Exito(t *testing.T) {
	repo := nuevoRepoCategoriasFalso()
	ctx := context.Background()
	categoria, err := aplicacion.CrearCategoria{Categorias: repo}.Ejecutar(ctx, aplicacion.CrearCategoriaEntrada{
		Nombre: "Camisetas", Slug: "camisetas",
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := (aplicacion.EliminarCategoria{Categorias: repo}).Ejecutar(ctx, categoria.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ObtenerPorID(ctx, categoria.ID); !errors.Is(err, dominio.ErrNoEncontrado) {
		t.Fatalf("la categoría debería haber desaparecido, obtuve: %v", err)
	}
}
