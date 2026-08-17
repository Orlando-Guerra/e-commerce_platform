// Comando seed llena el catálogo con datos realistas tomados de
// dummyjson.com/products (una API pública gratuita, pensada para pruebas
// y demos, con más de cien productos reales: nombre, descripción, precio,
// categoría, SKU e imagen). Sirve para tener datos de verdad con los que
// probar paginación, filtros y búsqueda, en vez de dos o tres productos
// inventados a mano.
//
// Solo pensado para desarrollo local: no se usa en producción.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"ecommerce/backend/internal/aplicacion"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/infraestructura/config"
	"ecommerce/backend/internal/infraestructura/postgres"
)

// productoExterno refleja solo los campos de dummyjson que este proyecto
// necesita — no todo lo que la API devuelve (reseñas, dimensiones,
// garantía, etc. se ignoran a propósito).
type productoExterno struct {
	ID          int     `json:"id"`
	Titulo      string  `json:"title"`
	Descripcion string  `json:"description"`
	Categoria   string  `json:"category"`
	Precio      float64 `json:"price"`
	Stock       int     `json:"stock"`
	SKU         string  `json:"sku"`
	Miniatura   string  `json:"thumbnail"`
}

type respuestaDummyJSON struct {
	Products []productoExterno `json:"products"`
	Total    int               `json:"total"`
}

const urlDummyJSON = "https://dummyjson.com/products?limit=100"

func main() {
	cfg, err := config.Cargar(".env")
	if err != nil {
		log.Fatalf("no se pudo cargar la configuración: %v", err)
	}

	ctx := context.Background()
	pool, err := postgres.NuevoPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("no se pudo conectar a la base de datos: %v", err)
	}
	defer pool.Close()

	productosExternos, err := obtenerProductosExternos(ctx)
	if err != nil {
		log.Fatalf("no se pudo obtener el catálogo de dummyjson: %v", err)
	}
	log.Printf("obtenidos %d productos de dummyjson.com", len(productosExternos))

	repoCategorias := postgres.NuevoRepositorioCategorias(pool)
	repoProductos := postgres.NuevoRepositorioProductos(pool)
	repoInventario := postgres.NuevoRepositorioInventario(pool)

	casoCrearCategoria := aplicacion.CrearCategoria{Categorias: repoCategorias}
	casoCrearProducto := aplicacion.CrearProducto{Productos: repoProductos}

	// Una categoría de nuestro dominio por cada valor distinto de
	// "category" en dummyjson (ej. "smartphones", "mens-shirts").
	categoriasCreadas := make(map[string]entidades.CategoriaID)
	var productosCreados, saltados int

	for _, pExt := range productosExternos {
		categoriaID, yaExiste := categoriasCreadas[pExt.Categoria]
		if !yaExiste {
			nombre := nombreLegible(pExt.Categoria)
			categoria, err := casoCrearCategoria.Ejecutar(ctx, aplicacion.CrearCategoriaEntrada{
				Nombre:      nombre,
				Slug:        pExt.Categoria,
				Descripcion: "Categoría sembrada desde dummyjson.com",
			})
			if err != nil {
				log.Printf("saltando categoría %q: %v", pExt.Categoria, err)
				saltados++
				continue
			}
			categoriaID = categoria.ID
			categoriasCreadas[pExt.Categoria] = categoriaID
			log.Printf("categoría creada: %s", nombre)
		}

		sku := pExt.SKU
		if sku == "" {
			sku = fmt.Sprintf("DUMMY-%d", pExt.ID)
		}
		precioCentavos := entidades.Centavos(int64(pExt.Precio*100 + 0.5)) // redondeo al centavo más cercano

		producto, err := casoCrearProducto.Ejecutar(ctx, aplicacion.CrearProductoEntrada{
			CategoriaID: categoriaID,
			Nombre:      pExt.Titulo,
			Descripcion: pExt.Descripcion,
			ImagenURL:   pExt.Miniatura,
			Variantes: []aplicacion.VarianteEntrada{
				{SKU: sku, Talla: "", Color: "", PrecioCentavos: precioCentavos},
			},
		})
		if err != nil {
			log.Printf("saltando producto %q: %v", pExt.Titulo, err)
			saltados++
			continue
		}

		// Se registra el stock inicial como una "entrada" real de
		// inventario (nunca escribiendo el número directamente) — el
		// mismo camino que seguiría el admin dando de alta mercancía.
		if len(producto.Variantes) > 0 && pExt.Stock > 0 {
			err := repoInventario.RegistrarMovimiento(ctx, &entidades.MovimientoInventario{
				ID:         entidades.NuevoMovimientoID(),
				VarianteID: producto.Variantes[0].ID,
				Tipo:       entidades.MovimientoEntrada,
				Cantidad:   pExt.Stock,
				Motivo:     "stock inicial sembrado desde dummyjson.com",
			})
			if err != nil {
				log.Printf("no se pudo registrar stock inicial de %q: %v", pExt.Titulo, err)
			}
		}

		productosCreados++
	}

	log.Printf("listo: %d categorías, %d productos creados, %d saltados por error",
		len(categoriasCreadas), productosCreados, saltados)
}

func obtenerProductosExternos(ctx context.Context) ([]productoExterno, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, urlDummyJSON, nil)
	if err != nil {
		return nil, err
	}

	cliente := &http.Client{Timeout: 30 * time.Second}
	resp, err := cliente.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("dummyjson respondió %d", resp.StatusCode)
	}

	var cuerpo respuestaDummyJSON
	if err := json.NewDecoder(resp.Body).Decode(&cuerpo); err != nil {
		return nil, err
	}
	return cuerpo.Products, nil
}

// nombreLegible convierte "mens-shirts" en "Mens Shirts".
func nombreLegible(slug string) string {
	partes := strings.Split(slug, "-")
	for i, p := range partes {
		if p == "" {
			continue
		}
		partes[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	return strings.Join(partes, " ")
}
