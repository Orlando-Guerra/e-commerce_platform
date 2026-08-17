package entidades

import (
	"fmt"
	"strings"

	"ecommerce/backend/internal/dominio"
)

// Categoria agrupa productos para filtrarlos y navegarlos en el catálogo
// (ej. "Camisetas", "Zapatos").
type Categoria struct {
	ID          CategoriaID
	Nombre      string
	Slug        string // versión del nombre apta para URL, ej. "camisetas"
	Descripcion string
}

// NuevaCategoria crea una Categoria validando sus datos mínimos. Se usa un
// constructor en vez de rellenar el struct a mano porque este es el punto
// donde entra información de un formulario de administración (Fase 4): es
// la frontera del sistema donde SÍ corresponde validar (ver
// docs/PAGOS.md y las reglas de trabajo del proyecto sobre dónde validar).
func NuevaCategoria(nombre, slug, descripcion string) (*Categoria, error) {
	c := &Categoria{ID: NuevoCategoriaID()}
	if err := c.ActualizarDatos(nombre, slug, descripcion); err != nil {
		return nil, err
	}
	return c, nil
}

// ActualizarDatos cambia los datos editables de una Categoria YA EXISTENTE
// (conserva su ID), validando con las mismas reglas que NuevaCategoria.
func (c *Categoria) ActualizarDatos(nombre, slug, descripcion string) error {
	nombre = strings.TrimSpace(nombre)
	slug = strings.TrimSpace(slug)

	if nombre == "" {
		return fmt.Errorf("el nombre de la categoría no puede estar vacío: %w", dominio.ErrDatoInvalido)
	}
	if slug == "" {
		return fmt.Errorf("el slug de la categoría no puede estar vacío: %w", dominio.ErrDatoInvalido)
	}

	c.Nombre = nombre
	c.Slug = slug
	c.Descripcion = strings.TrimSpace(descripcion)
	return nil
}
