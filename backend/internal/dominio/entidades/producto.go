package entidades

import (
	"fmt"
	"strings"
	"time"

	"ecommerce/backend/internal/dominio"
)

// Producto agrupa la información compartida por todas sus variantes:
// nombre, descripción, a qué categoría pertenece. Es la raíz del agregado
// "producto + variantes": se guarda y se lee siempre junto con su lista de
// Variantes (ver puertos.RepositorioProductos).
//
// El precio y el stock NO viven aquí, viven en cada Variante. Se decidió
// así porque dos variantes del mismo producto pueden costar distinto (una
// talla XL puede costar más que una S) y sin duda tienen stock
// independiente — no tendría sentido un "stock del producto" cuando lo que
// en realidad se vende y se envía son variantes concretas.
type Producto struct {
	ID          ProductoID
	CategoriaID CategoriaID
	Nombre      string
	Descripcion string
	// ImagenURL es opcional (puede quedar vacía): la URL de la imagen
	// principal del producto para mostrar en el catálogo. Vive en
	// Producto y no en Variante porque, para el catálogo de este
	// proyecto, todas las variantes de un mismo producto comparten una
	// sola imagen — no hay foto distinta por talla o color.
	ImagenURL     string
	Variantes     []Variante
	CreadoEn      time.Time
	ActualizadoEn time.Time
}

// Variante es una combinación concreta y comprable de un producto —por
// ejemplo, "Camiseta azul, talla M". Es lo que el cliente realmente agrega
// al carrito y lo que tiene un stock propio.
type Variante struct {
	ID             VarianteID
	ProductoID     ProductoID
	SKU            string
	Talla          string
	Color          string
	PrecioCentavos Centavos

	// StockDisponible es una instantánea de conveniencia para mostrar en
	// el catálogo (ej. "quedan 3"). NO es la fuente de verdad del stock:
	// la fuente de verdad es la suma del historial de
	// MovimientoInventario (ver inventario.go y la Fase 3). Este campo lo
	// calcula y rellena la capa de infraestructura al leer de la base de
	// datos.
	StockDisponible int
}

// NuevoProducto crea un Producto validando sus datos mínimos. Se crea sin
// variantes: las variantes se agregan después con AgregarVariante.
func NuevoProducto(categoriaID CategoriaID, nombre, descripcion, imagenURL string) (*Producto, error) {
	p := &Producto{ID: NuevoProductoID()}
	if err := p.ActualizarDatos(categoriaID, nombre, descripcion, imagenURL); err != nil {
		return nil, err
	}
	return p, nil
}

// ActualizarDatos cambia los datos editables de un Producto YA EXISTENTE
// (conserva su ID y su lista de variantes), validando con las mismas
// reglas que NuevoProducto. Se usa desde el caso de uso de edición en el
// panel de administración (Fase 4): a diferencia de crear un producto
// nuevo, editar uno no debe generarle un ID distinto.
func (p *Producto) ActualizarDatos(categoriaID CategoriaID, nombre, descripcion, imagenURL string) error {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return fmt.Errorf("el nombre del producto no puede estar vacío: %w", dominio.ErrDatoInvalido)
	}
	if categoriaID == "" {
		return fmt.Errorf("el producto necesita una categoría: %w", dominio.ErrDatoInvalido)
	}

	p.CategoriaID = categoriaID
	p.Nombre = nombre
	p.Descripcion = strings.TrimSpace(descripcion)
	p.ImagenURL = strings.TrimSpace(imagenURL)
	return nil
}

// NuevaVariante crea una Variante validando sus datos mínimos: el precio
// debe ser positivo (una variante gratis o con precio negativo no tiene
// sentido de negocio) y el SKU no puede estar vacío (es el identificador
// que usa el equipo de inventario para localizar físicamente el producto).
func NuevaVariante(productoID ProductoID, sku, talla, color string, precioCentavos Centavos) (*Variante, error) {
	v := &Variante{ID: NuevoVarianteID(), ProductoID: productoID}
	if err := v.ActualizarDatos(sku, talla, color, precioCentavos); err != nil {
		return nil, err
	}
	return v, nil
}

// ActualizarDatos cambia los datos editables de una Variante YA EXISTENTE
// (conserva su ID), validando con las mismas reglas que NuevaVariante.
// Conservar el ID importa: es lo que conecta esta variante con su historial
// de stock (movimientos_inventario, stock_variantes) — generarle un ID
// nuevo al editar el precio la desconectaría de todo ese historial.
func (v *Variante) ActualizarDatos(sku, talla, color string, precioCentavos Centavos) error {
	sku = strings.TrimSpace(sku)
	if sku == "" {
		return fmt.Errorf("la variante necesita un SKU: %w", dominio.ErrDatoInvalido)
	}
	if precioCentavos <= 0 {
		return fmt.Errorf("el precio de la variante debe ser mayor que cero: %w", dominio.ErrDatoInvalido)
	}

	v.SKU = sku
	v.Talla = strings.TrimSpace(talla)
	v.Color = strings.TrimSpace(color)
	v.PrecioCentavos = precioCentavos
	return nil
}

// AgregarVariante añade una variante ya construida (con NuevaVariante) a
// este producto.
func (p *Producto) AgregarVariante(v Variante) {
	p.Variantes = append(p.Variantes, v)
}

// PrecioTotal calcula el precio de "cantidad" unidades de esta variante.
// Es la única operación aritmética con el precio que vive en el dominio;
// el cálculo del total de un pedido completo vive en Pedido.CalcularTotal.
func (v Variante) PrecioTotal(cantidad int) Centavos {
	return v.PrecioCentavos * Centavos(cantidad)
}
