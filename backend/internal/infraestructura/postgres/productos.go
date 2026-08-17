package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// RepositorioProductos implementa puertos.RepositorioProductos con
// Postgres. Producto es la raíz del agregado (ver docs/ARQUITECTURA.md):
// Guardar reemplaza el producto Y su lista completa de variantes como una
// sola unidad, dentro de una transacción.
type RepositorioProductos struct {
	pool *pgxpool.Pool
}

func NuevoRepositorioProductos(pool *pgxpool.Pool) *RepositorioProductos {
	return &RepositorioProductos{pool: pool}
}

func (r *RepositorioProductos) Guardar(ctx context.Context, producto *entidades.Producto) error {
	return conTransaccion(ctx, r.pool, func(tx pgx.Tx) error {
		const upsertProducto = `
			INSERT INTO productos (id, categoria_id, nombre, descripcion, imagen_url)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (id) DO UPDATE SET
				categoria_id = EXCLUDED.categoria_id,
				nombre = EXCLUDED.nombre,
				descripcion = EXCLUDED.descripcion,
				imagen_url = EXCLUDED.imagen_url,
				actualizado_en = now()
		`
		if _, err := tx.Exec(ctx, upsertProducto, producto.ID, producto.CategoriaID, producto.Nombre, producto.Descripcion, producto.ImagenURL); err != nil {
			return fmt.Errorf("guardar producto %s: %w", producto.ID, err)
		}

		idsVariantes := make([]entidades.VarianteID, 0, len(producto.Variantes))
		for _, v := range producto.Variantes {
			idsVariantes = append(idsVariantes, v.ID)

			const upsertVariante = `
				INSERT INTO variantes (id, producto_id, sku, talla, color, precio_centavos)
				VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (id) DO UPDATE SET
					sku = EXCLUDED.sku,
					talla = EXCLUDED.talla,
					color = EXCLUDED.color,
					precio_centavos = EXCLUDED.precio_centavos
			`
			if _, err := tx.Exec(ctx, upsertVariante, v.ID, producto.ID, v.SKU, v.Talla, v.Color, v.PrecioCentavos); err != nil {
				return fmt.Errorf("guardar variante %s: %w", v.ID, err)
			}

			// Toda variante nueva necesita su fila de contadores de stock.
			// ON CONFLICT DO NOTHING: si la variante ya existía, su stock
			// actual (fruto de movimientos reales) no se toca ni se
			// reinicia solo por editar el nombre o el precio.
			const crearStockSiNoExiste = `
				INSERT INTO stock_variantes (variante_id) VALUES ($1)
				ON CONFLICT (variante_id) DO NOTHING
			`
			if _, err := tx.Exec(ctx, crearStockSiNoExiste, v.ID); err != nil {
				return fmt.Errorf("crear contador de stock para variante %s: %w", v.ID, err)
			}
		}

		// Cualquier variante que ya no está en producto.Variantes se borra:
		// Guardar reemplaza el estado completo del agregado. Si
		// idsVariantes está vacío, "!= ALL($2)" es verdadero para todas las
		// filas (borra todas las variantes de este producto) — que es lo
		// correcto: guardar un producto sin variantes significa que no
		// debería quedar ninguna.
		const borrarVariantesSobrantes = `
			DELETE FROM variantes WHERE producto_id = $1 AND id != ALL($2)
		`
		if _, err := tx.Exec(ctx, borrarVariantesSobrantes, producto.ID, idsVariantes); err != nil {
			return fmt.Errorf("borrar variantes sobrantes de %s: %w", producto.ID, err)
		}

		return nil
	})
}

func (r *RepositorioProductos) ObtenerPorID(ctx context.Context, id entidades.ProductoID) (*entidades.Producto, error) {
	const consultaProducto = `
		SELECT id, categoria_id, nombre, descripcion, imagen_url, creado_en, actualizado_en
		FROM productos WHERE id = $1
	`
	var p entidades.Producto
	err := r.pool.QueryRow(ctx, consultaProducto, id).
		Scan(&p.ID, &p.CategoriaID, &p.Nombre, &p.Descripcion, &p.ImagenURL, &p.CreadoEn, &p.ActualizadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("producto %s: %w", id, dominio.ErrNoEncontrado)
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: obtener producto %s: %w", id, err)
	}

	const consultaVariantes = `
		SELECT v.id, v.producto_id, v.sku, v.talla, v.color, v.precio_centavos,
		       COALESCE(s.disponible, 0)
		FROM variantes v
		LEFT JOIN stock_variantes s ON s.variante_id = v.id
		WHERE v.producto_id = $1
		ORDER BY v.sku
	`
	filas, err := r.pool.Query(ctx, consultaVariantes, id)
	if err != nil {
		return nil, fmt.Errorf("postgres: obtener variantes de %s: %w", id, err)
	}
	defer filas.Close()

	for filas.Next() {
		var v entidades.Variante
		if err := filas.Scan(&v.ID, &v.ProductoID, &v.SKU, &v.Talla, &v.Color, &v.PrecioCentavos, &v.StockDisponible); err != nil {
			return nil, fmt.Errorf("postgres: leer variante: %w", err)
		}
		p.Variantes = append(p.Variantes, v)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("postgres: obtener variantes de %s: %w", id, err)
	}

	return &p, nil
}

func (r *RepositorioProductos) ObtenerVariantePorID(ctx context.Context, id entidades.VarianteID) (*entidades.Variante, error) {
	const consulta = `
		SELECT v.id, v.producto_id, v.sku, v.talla, v.color, v.precio_centavos,
		       COALESCE(s.disponible, 0)
		FROM variantes v
		LEFT JOIN stock_variantes s ON s.variante_id = v.id
		WHERE v.id = $1
	`
	var v entidades.Variante
	err := r.pool.QueryRow(ctx, consulta, id).
		Scan(&v.ID, &v.ProductoID, &v.SKU, &v.Talla, &v.Color, &v.PrecioCentavos, &v.StockDisponible)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("variante %s: %w", id, dominio.ErrNoEncontrado)
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: obtener variante %s: %w", id, err)
	}
	return &v, nil
}

// Listar implementa la paginación por cursor (o "keyset pagination"): en
// vez de "sáltate los primeros N y dame los siguientes M" (OFFSET), pide
// "dame los que vienen después de esta posición exacta". Ver
// docs/APRENDIZAJE.md (Fase 4) para la comparación completa con OFFSET.
//
// La posición se define por (creado_en, id) — dos columnas y no una sola,
// porque creado_en por sí solo puede repetirse (dos productos creados en
// el mismo milisegundo), y el id rompe ese empate de forma determinista.
// El orden es siempre creado_en DESC, id DESC (los productos más nuevos
// primero); la condición "(creado_en, id) < (cursor)" —una comparación de
// TUPLA, que Postgres resuelve en el mismo orden en que se escribe—
// selecciona exactamente los productos que van DESPUÉS del último de la
// página anterior en ese orden.
func (r *RepositorioProductos) Listar(ctx context.Context, filtro puertos.FiltroProductos) (puertos.PaginaProductos, error) {
	limite := filtro.Limite
	if limite <= 0 || limite > 100 {
		limite = 20
	}

	var condiciones []string
	var args []any
	marcador := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	if filtro.CategoriaID != nil {
		condiciones = append(condiciones, "categoria_id = "+marcador(string(*filtro.CategoriaID))+"::uuid")
	}
	if filtro.Busqueda != "" {
		condiciones = append(condiciones, "nombre ILIKE "+marcador("%"+filtro.Busqueda+"%"))
	}
	if filtro.PrecioMinimo != nil || filtro.PrecioMaximo != nil {
		sub := "EXISTS (SELECT 1 FROM variantes v WHERE v.producto_id = productos.id"
		if filtro.PrecioMinimo != nil {
			sub += " AND v.precio_centavos >= " + marcador(*filtro.PrecioMinimo)
		}
		if filtro.PrecioMaximo != nil {
			sub += " AND v.precio_centavos <= " + marcador(*filtro.PrecioMaximo)
		}
		condiciones = append(condiciones, sub+")")
	}
	if filtro.Cursor != "" {
		c, err := decodificarCursor(filtro.Cursor)
		if err != nil {
			return puertos.PaginaProductos{}, err
		}
		condiciones = append(condiciones,
			fmt.Sprintf("(creado_en, id) < (%s, %s::uuid)", marcador(c.CreadoEn), marcador(c.ID)))
	}

	whereSQL := "TRUE"
	if len(condiciones) > 0 {
		whereSQL = strings.Join(condiciones, " AND ")
	}

	// Se pide un producto de más (limite+1): si llegan limite+1 filas,
	// significa que hay una página siguiente, y ese producto extra se
	// recorta antes de devolver el resultado — nunca se envía al cliente.
	consulta := fmt.Sprintf(`
		SELECT id, categoria_id, nombre, descripcion, imagen_url, creado_en, actualizado_en
		FROM productos
		WHERE %s
		ORDER BY creado_en DESC, id DESC
		LIMIT %s
	`, whereSQL, marcador(limite+1))

	filas, err := r.pool.Query(ctx, consulta, args...)
	if err != nil {
		return puertos.PaginaProductos{}, fmt.Errorf("postgres: listar productos: %w", err)
	}

	var productos []entidades.Producto
	for filas.Next() {
		var p entidades.Producto
		if err := filas.Scan(&p.ID, &p.CategoriaID, &p.Nombre, &p.Descripcion, &p.ImagenURL, &p.CreadoEn, &p.ActualizadoEn); err != nil {
			filas.Close()
			return puertos.PaginaProductos{}, fmt.Errorf("postgres: leer producto: %w", err)
		}
		productos = append(productos, p)
	}
	filas.Close()
	if err := filas.Err(); err != nil {
		return puertos.PaginaProductos{}, fmt.Errorf("postgres: listar productos: %w", err)
	}

	var cursorSiguiente string
	if len(productos) > limite {
		ultimo := productos[limite-1]
		cursorSiguiente, err = codificarCursor(cursorPaginacion{CreadoEn: ultimo.CreadoEn, ID: string(ultimo.ID)})
		if err != nil {
			return puertos.PaginaProductos{}, err
		}
		productos = productos[:limite] // se descarta el producto "de más"
	}

	if len(productos) == 0 {
		return puertos.PaginaProductos{CursorSiguiente: cursorSiguiente}, nil
	}

	idsProductos := make([]entidades.ProductoID, len(productos))
	for i, p := range productos {
		idsProductos[i] = p.ID
	}

	const consultaVariantes = `
		SELECT v.id, v.producto_id, v.sku, v.talla, v.color, v.precio_centavos,
		       COALESCE(s.disponible, 0)
		FROM variantes v
		LEFT JOIN stock_variantes s ON s.variante_id = v.id
		WHERE v.producto_id = ANY($1)
		ORDER BY v.sku
	`
	filasVariantes, err := r.pool.Query(ctx, consultaVariantes, idsProductos)
	if err != nil {
		return puertos.PaginaProductos{}, fmt.Errorf("postgres: obtener variantes de la página: %w", err)
	}
	defer filasVariantes.Close()

	variantesPorProducto := make(map[entidades.ProductoID][]entidades.Variante)
	for filasVariantes.Next() {
		var v entidades.Variante
		if err := filasVariantes.Scan(&v.ID, &v.ProductoID, &v.SKU, &v.Talla, &v.Color, &v.PrecioCentavos, &v.StockDisponible); err != nil {
			return puertos.PaginaProductos{}, fmt.Errorf("postgres: leer variante: %w", err)
		}
		variantesPorProducto[v.ProductoID] = append(variantesPorProducto[v.ProductoID], v)
	}
	if err := filasVariantes.Err(); err != nil {
		return puertos.PaginaProductos{}, fmt.Errorf("postgres: obtener variantes de la página: %w", err)
	}

	for i := range productos {
		productos[i].Variantes = variantesPorProducto[productos[i].ID]
	}

	return puertos.PaginaProductos{Productos: productos, CursorSiguiente: cursorSiguiente}, nil
}

func (r *RepositorioProductos) ObtenerResumenProducto(ctx context.Context, id entidades.ProductoID) (string, string, error) {
	var nombre, imagenURL string
	err := r.pool.QueryRow(ctx, `SELECT nombre, imagen_url FROM productos WHERE id = $1`, id).Scan(&nombre, &imagenURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", fmt.Errorf("producto %s: %w", id, dominio.ErrNoEncontrado)
	}
	if err != nil {
		return "", "", fmt.Errorf("postgres: obtener resumen de producto %s: %w", id, err)
	}
	return nombre, imagenURL, nil
}

func (r *RepositorioProductos) Eliminar(ctx context.Context, id entidades.ProductoID) error {
	// Las filas de variantes y stock_variantes de este producto se borran
	// solas por ON DELETE CASCADE (ver migración 000002).
	_, err := r.pool.Exec(ctx, `DELETE FROM productos WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("postgres: eliminar producto %s: %w", id, err)
	}
	return nil
}
