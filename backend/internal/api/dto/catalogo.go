package dto

import (
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

type CategoriaResponse struct {
	ID          string `json:"id"`
	Nombre      string `json:"nombre"`
	Slug        string `json:"slug"`
	Descripcion string `json:"descripcion"`
}

func DesdeCategoria(c entidades.Categoria) CategoriaResponse {
	return CategoriaResponse{ID: string(c.ID), Nombre: c.Nombre, Slug: c.Slug, Descripcion: c.Descripcion}
}

func DesdeCategorias(categorias []entidades.Categoria) []CategoriaResponse {
	resultado := make([]CategoriaResponse, len(categorias))
	for i, c := range categorias {
		resultado[i] = DesdeCategoria(c)
	}
	return resultado
}

type CategoriaRequest struct {
	Nombre      string `json:"nombre"`
	Slug        string `json:"slug"`
	Descripcion string `json:"descripcion"`
}

type VarianteResponse struct {
	ID              string `json:"id"`
	SKU             string `json:"sku"`
	Talla           string `json:"talla"`
	Color           string `json:"color"`
	PrecioCentavos  int64  `json:"precio_centavos"`
	StockDisponible int    `json:"stock_disponible"`
}

func DesdeVariante(v entidades.Variante) VarianteResponse {
	return VarianteResponse{
		ID:              string(v.ID),
		SKU:             v.SKU,
		Talla:           v.Talla,
		Color:           v.Color,
		PrecioCentavos:  int64(v.PrecioCentavos),
		StockDisponible: v.StockDisponible,
	}
}

// VarianteRequest es una variante dentro de una petición de crear/editar
// un producto. ID vacío = variante nueva (ver aplicacion.VarianteEntrada).
type VarianteRequest struct {
	ID             string `json:"id"`
	SKU            string `json:"sku"`
	Talla          string `json:"talla"`
	Color          string `json:"color"`
	PrecioCentavos int64  `json:"precio_centavos"`
}

type ProductoResponse struct {
	ID          string             `json:"id"`
	CategoriaID string             `json:"categoria_id"`
	Nombre      string             `json:"nombre"`
	Descripcion string             `json:"descripcion"`
	ImagenURL   string             `json:"imagen_url"`
	Variantes   []VarianteResponse `json:"variantes"`
}

func DesdeProducto(p entidades.Producto) ProductoResponse {
	variantes := make([]VarianteResponse, len(p.Variantes))
	for i, v := range p.Variantes {
		variantes[i] = DesdeVariante(v)
	}
	return ProductoResponse{
		ID:          string(p.ID),
		CategoriaID: string(p.CategoriaID),
		Nombre:      p.Nombre,
		Descripcion: p.Descripcion,
		ImagenURL:   p.ImagenURL,
		Variantes:   variantes,
	}
}

type PaginaProductosResponse struct {
	Productos       []ProductoResponse `json:"productos"`
	CursorSiguiente string             `json:"cursor_siguiente"`
}

func DesdePagina(pagina puertos.PaginaProductos) PaginaProductosResponse {
	productos := make([]ProductoResponse, len(pagina.Productos))
	for i, p := range pagina.Productos {
		productos[i] = DesdeProducto(p)
	}
	return PaginaProductosResponse{Productos: productos, CursorSiguiente: pagina.CursorSiguiente}
}

// VarianteDetalleResponse es lo que necesita el frontend para mostrar una
// línea del carrito: la variante, más el nombre y la imagen de su
// producto (que el carrito en sí no guarda — ver aplicacion.VarianteDetalle).
type VarianteDetalleResponse struct {
	ID              string `json:"id"`
	ProductoID      string `json:"producto_id"`
	NombreProducto  string `json:"nombre_producto"`
	ImagenURL       string `json:"imagen_url"`
	SKU             string `json:"sku"`
	Talla           string `json:"talla"`
	Color           string `json:"color"`
	PrecioCentavos  int64  `json:"precio_centavos"`
	StockDisponible int    `json:"stock_disponible"`
}

// DesdeVarianteDetalle arma la respuesta a partir de la variante y del
// nombre/imagen de su producto por separado (no de aplicacion.VarianteDetalle
// directamente): este paquete no importa aplicacion, para mantener la
// misma regla de dependencias de dto/catalogo.go (ProductoRequest) — dto
// solo conoce entidades del dominio.
func DesdeVarianteDetalle(v entidades.Variante, nombreProducto, imagenURL string) VarianteDetalleResponse {
	return VarianteDetalleResponse{
		ID:              string(v.ID),
		ProductoID:      string(v.ProductoID),
		NombreProducto:  nombreProducto,
		ImagenURL:       imagenURL,
		SKU:             v.SKU,
		Talla:           v.Talla,
		Color:           v.Color,
		PrecioCentavos:  int64(v.PrecioCentavos),
		StockDisponible: v.StockDisponible,
	}
}

// ProductoRequest es el cuerpo de crear/editar un producto de
// administración. El mapeo hacia aplicacion.VarianteEntrada se hace en el
// handler (no aquí), para que este paquete no dependa de aplicacion —
// dto solo conoce entidades del dominio, como contrato mínimo.
type ProductoRequest struct {
	CategoriaID string            `json:"categoria_id"`
	Nombre      string            `json:"nombre"`
	Descripcion string            `json:"descripcion"`
	ImagenURL   string            `json:"imagen_url"`
	Variantes   []VarianteRequest `json:"variantes"`
}
