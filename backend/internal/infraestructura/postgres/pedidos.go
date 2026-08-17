package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// RepositorioPedidos implementa puertos.RepositorioPedidos con Postgres.
type RepositorioPedidos struct {
	pool *pgxpool.Pool
}

func NuevoRepositorioPedidos(pool *pgxpool.Pool) *RepositorioPedidos {
	return &RepositorioPedidos{pool: pool}
}

func (r *RepositorioPedidos) Guardar(ctx context.Context, pedido *entidades.Pedido) error {
	direccionJSON, err := json.Marshal(pedido.DireccionEnvio)
	if err != nil {
		return fmt.Errorf("postgres: serializar dirección de envío: %w", err)
	}

	return conTransaccion(ctx, r.pool, func(tx pgx.Tx) error {
		const upsertPedido = `
			INSERT INTO pedidos (
				id, numero_pedido, usuario_id, email_contacto, direccion_envio,
				estado, total_centavos, reserva_expira_en
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (id) DO UPDATE SET
				estado = EXCLUDED.estado,
				total_centavos = EXCLUDED.total_centavos,
				reserva_expira_en = EXCLUDED.reserva_expira_en,
				direccion_envio = EXCLUDED.direccion_envio,
				actualizado_en = now()
		`
		_, err := tx.Exec(ctx, upsertPedido,
			pedido.ID, pedido.NumeroPedido, pedido.UsuarioID, pedido.EmailContacto, direccionJSON,
			pedido.Estado, pedido.Total, pedido.ReservaExpiraEn,
		)
		if err != nil {
			return fmt.Errorf("guardar pedido %s: %w", pedido.ID, err)
		}

		// Las líneas de un pedido no cambian una vez creado el pedido (son
		// una instantánea, ver entidades.LineaPedido): solo se insertan la
		// primera vez. ON CONFLICT DO NOTHING hace que volver a llamar a
		// Guardar (por ejemplo, tras solo cambiar el estado) no falle ni
		// duplique líneas.
		for _, linea := range pedido.Lineas {
			const insertarLinea = `
				INSERT INTO lineas_pedido (
					pedido_id, variante_id, nombre_producto, descripcion_variante,
					sku, precio_unitario_centavos, cantidad
				)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
				ON CONFLICT (pedido_id, variante_id) DO NOTHING
			`
			_, err := tx.Exec(ctx, insertarLinea,
				pedido.ID, linea.VarianteID, linea.NombreProducto, linea.DescripcionVariante,
				linea.SKU, linea.PrecioUnitario, linea.Cantidad,
			)
			if err != nil {
				return fmt.Errorf("guardar línea de pedido %s: %w", pedido.ID, err)
			}
		}

		return nil
	})
}

func (r *RepositorioPedidos) ObtenerPorID(ctx context.Context, id entidades.PedidoID) (*entidades.Pedido, error) {
	return r.obtenerPor(ctx, "id = $1", id)
}

// ObtenerPorNumeroYEmail compara el email con LOWER() en vez de un "="
// directo, por la misma razón que RepositorioUsuarios.ObtenerPorEmail:
// para la gran mayoría de proveedores de correo reales, la parte local
// del email no distingue mayúsculas de minúsculas — sin esto, alguien
// que escribiera su email con una combinación distinta de mayúsculas a
// como quedó guardado en el pedido (algo tan simple como que el teclado
// tuviera Bloq Mayús activado) se llevaría un "recurso no encontrado"
// completamente evitable. numero_pedido si se compara exacto: lo generó
// el propio sistema, siempre en el mismo formato, sin ambigüedad posible.
func (r *RepositorioPedidos) ObtenerPorNumeroYEmail(ctx context.Context, numeroPedido, email string) (*entidades.Pedido, error) {
	return r.obtenerPor(ctx, "numero_pedido = $1 AND LOWER(email_contacto) = LOWER($2)", numeroPedido, email)
}

func (r *RepositorioPedidos) obtenerPor(ctx context.Context, condicion string, args ...any) (*entidades.Pedido, error) {
	consulta := fmt.Sprintf(`
		SELECT id, numero_pedido, usuario_id, email_contacto, direccion_envio,
		       estado, total_centavos, reserva_expira_en, creado_en, actualizado_en
		FROM pedidos WHERE %s
	`, condicion)

	var p entidades.Pedido
	var direccionJSON []byte
	err := r.pool.QueryRow(ctx, consulta, args...).Scan(
		&p.ID, &p.NumeroPedido, &p.UsuarioID, &p.EmailContacto, &direccionJSON,
		&p.Estado, &p.Total, &p.ReservaExpiraEn, &p.CreadoEn, &p.ActualizadoEn,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("pedido: %w", dominio.ErrNoEncontrado)
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: obtener pedido: %w", err)
	}
	if err := json.Unmarshal(direccionJSON, &p.DireccionEnvio); err != nil {
		return nil, fmt.Errorf("postgres: leer dirección de envío del pedido %s: %w", p.ID, err)
	}

	const consultaLineas = `
		SELECT variante_id, nombre_producto, descripcion_variante, sku,
		       precio_unitario_centavos, cantidad
		FROM lineas_pedido WHERE pedido_id = $1
	`
	filas, err := r.pool.Query(ctx, consultaLineas, p.ID)
	if err != nil {
		return nil, fmt.Errorf("postgres: obtener líneas del pedido %s: %w", p.ID, err)
	}
	defer filas.Close()

	for filas.Next() {
		var linea entidades.LineaPedido
		if err := filas.Scan(&linea.VarianteID, &linea.NombreProducto, &linea.DescripcionVariante,
			&linea.SKU, &linea.PrecioUnitario, &linea.Cantidad); err != nil {
			return nil, fmt.Errorf("postgres: leer línea de pedido: %w", err)
		}
		p.Lineas = append(p.Lineas, linea)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("postgres: obtener líneas del pedido %s: %w", p.ID, err)
	}

	return &p, nil
}

// ObtenerPendientesVencidos devuelve los pedidos "pendiente" cuya reserva
// ya venció, CON sus líneas incluidas. Se apoya en el índice
// idx_pedidos_pendientes_vencidos (migración 000005) sobre (estado,
// reserva_expira_en).
//
// Nota de corrección (Fase 6): la primera versión de este método (Fase 3)
// no traía las líneas, bajo el supuesto de que el job que lo usa "solo
// necesita el ID para cancelar y liberar stock". Ese supuesto era
// incorrecto: para liberar el stock hace falta saber EXACTAMENTE qué
// variante y cuánta cantidad devolver a "disponible" — eso vive en las
// líneas del pedido. El bug se detectó al escribir el test de la Fase 6
// que verifica la liberación de reservas: el pedido se cancelaba
// correctamente, pero el stock nunca volvía a estar disponible porque el
// job iteraba sobre una lista de líneas vacía.
func (r *RepositorioPedidos) ObtenerPendientesVencidos(ctx context.Context, ahora time.Time) ([]entidades.Pedido, error) {
	const consulta = `
		SELECT id, numero_pedido, usuario_id, email_contacto, direccion_envio,
		       estado, total_centavos, reserva_expira_en, creado_en, actualizado_en
		FROM pedidos
		WHERE estado = $1 AND reserva_expira_en IS NOT NULL AND reserva_expira_en <= $2
	`
	filas, err := r.pool.Query(ctx, consulta, entidades.PedidoPendiente, ahora)
	if err != nil {
		return nil, fmt.Errorf("postgres: obtener pedidos pendientes vencidos: %w", err)
	}
	defer filas.Close()

	var pedidos []entidades.Pedido
	for filas.Next() {
		var p entidades.Pedido
		var direccionJSON []byte
		if err := filas.Scan(&p.ID, &p.NumeroPedido, &p.UsuarioID, &p.EmailContacto, &direccionJSON,
			&p.Estado, &p.Total, &p.ReservaExpiraEn, &p.CreadoEn, &p.ActualizadoEn); err != nil {
			return nil, fmt.Errorf("postgres: leer pedido pendiente vencido: %w", err)
		}
		if err := json.Unmarshal(direccionJSON, &p.DireccionEnvio); err != nil {
			return nil, fmt.Errorf("postgres: leer dirección de envío del pedido %s: %w", p.ID, err)
		}
		pedidos = append(pedidos, p)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("postgres: obtener pedidos pendientes vencidos: %w", err)
	}
	if len(pedidos) == 0 {
		return pedidos, nil
	}

	// El job de liberación de reservas (Fase 6) SÍ necesita las líneas de
	// cada pedido: son las que dicen qué variante y cuánta cantidad hay
	// que devolver a "disponible". (Corrección sobre el diseño original
	// de la Fase 3, que asumía —equivocadamente— que este método solo
	// hacía falta para cancelar el pedido sin tocar su stock.)
	idsPedidos := make([]entidades.PedidoID, len(pedidos))
	for i, p := range pedidos {
		idsPedidos[i] = p.ID
	}

	const consultaLineas = `
		SELECT pedido_id, variante_id, nombre_producto, descripcion_variante, sku,
		       precio_unitario_centavos, cantidad
		FROM lineas_pedido WHERE pedido_id = ANY($1)
	`
	filasLineas, err := r.pool.Query(ctx, consultaLineas, idsPedidos)
	if err != nil {
		return nil, fmt.Errorf("postgres: obtener líneas de pedidos vencidos: %w", err)
	}
	defer filasLineas.Close()

	lineasPorPedido := make(map[entidades.PedidoID][]entidades.LineaPedido)
	for filasLineas.Next() {
		var pedidoID entidades.PedidoID
		var linea entidades.LineaPedido
		if err := filasLineas.Scan(&pedidoID, &linea.VarianteID, &linea.NombreProducto, &linea.DescripcionVariante,
			&linea.SKU, &linea.PrecioUnitario, &linea.Cantidad); err != nil {
			return nil, fmt.Errorf("postgres: leer línea de pedido vencido: %w", err)
		}
		lineasPorPedido[pedidoID] = append(lineasPorPedido[pedidoID], linea)
	}
	if err := filasLineas.Err(); err != nil {
		return nil, fmt.Errorf("postgres: obtener líneas de pedidos vencidos: %w", err)
	}

	for i := range pedidos {
		pedidos[i].Lineas = lineasPorPedido[pedidos[i].ID]
	}

	return pedidos, nil
}

// Listar implementa el listado de pedidos del panel de administración
// (Fase 7), con los mismos filtros que pide la especificación original
// del proyecto ("filtros por estado y fecha") y la misma paginación por
// cursor que el catálogo de productos (Fase 4) — ver
// docs/APRENDIZAJE.md para la explicación completa de por qué cursor y
// no OFFSET.
func (r *RepositorioPedidos) Listar(ctx context.Context, filtro puertos.FiltroPedidos) (puertos.PaginaPedidos, error) {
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

	if filtro.Estado != nil {
		condiciones = append(condiciones, "estado = "+marcador(string(*filtro.Estado)))
	}
	if filtro.UsuarioID != nil {
		condiciones = append(condiciones, "usuario_id = "+marcador(string(*filtro.UsuarioID)))
	}
	if filtro.Desde != nil {
		condiciones = append(condiciones, "creado_en >= "+marcador(*filtro.Desde))
	}
	if filtro.Hasta != nil {
		condiciones = append(condiciones, "creado_en <= "+marcador(*filtro.Hasta))
	}
	if filtro.Cursor != "" {
		c, err := decodificarCursor(filtro.Cursor)
		if err != nil {
			return puertos.PaginaPedidos{}, err
		}
		condiciones = append(condiciones,
			fmt.Sprintf("(creado_en, id) < (%s, %s::uuid)", marcador(c.CreadoEn), marcador(c.ID)))
	}

	whereSQL := "TRUE"
	if len(condiciones) > 0 {
		whereSQL = strings.Join(condiciones, " AND ")
	}

	consulta := fmt.Sprintf(`
		SELECT id, numero_pedido, usuario_id, email_contacto, direccion_envio,
		       estado, total_centavos, reserva_expira_en, creado_en, actualizado_en
		FROM pedidos
		WHERE %s
		ORDER BY creado_en DESC, id DESC
		LIMIT %s
	`, whereSQL, marcador(limite+1))

	filas, err := r.pool.Query(ctx, consulta, args...)
	if err != nil {
		return puertos.PaginaPedidos{}, fmt.Errorf("postgres: listar pedidos: %w", err)
	}

	var pedidos []entidades.Pedido
	for filas.Next() {
		var p entidades.Pedido
		var direccionJSON []byte
		if err := filas.Scan(&p.ID, &p.NumeroPedido, &p.UsuarioID, &p.EmailContacto, &direccionJSON,
			&p.Estado, &p.Total, &p.ReservaExpiraEn, &p.CreadoEn, &p.ActualizadoEn); err != nil {
			filas.Close()
			return puertos.PaginaPedidos{}, fmt.Errorf("postgres: leer pedido: %w", err)
		}
		if err := json.Unmarshal(direccionJSON, &p.DireccionEnvio); err != nil {
			filas.Close()
			return puertos.PaginaPedidos{}, fmt.Errorf("postgres: leer dirección de envío del pedido %s: %w", p.ID, err)
		}
		pedidos = append(pedidos, p)
	}
	filas.Close()
	if err := filas.Err(); err != nil {
		return puertos.PaginaPedidos{}, fmt.Errorf("postgres: listar pedidos: %w", err)
	}

	var cursorSiguiente string
	if len(pedidos) > limite {
		ultimo := pedidos[limite-1]
		cursorSiguiente, err = codificarCursor(cursorPaginacion{CreadoEn: ultimo.CreadoEn, ID: string(ultimo.ID)})
		if err != nil {
			return puertos.PaginaPedidos{}, err
		}
		pedidos = pedidos[:limite]
	}

	if len(pedidos) == 0 {
		return puertos.PaginaPedidos{CursorSiguiente: cursorSiguiente}, nil
	}

	idsPedidos := make([]entidades.PedidoID, len(pedidos))
	for i, p := range pedidos {
		idsPedidos[i] = p.ID
	}

	const consultaLineas = `
		SELECT pedido_id, variante_id, nombre_producto, descripcion_variante, sku,
		       precio_unitario_centavos, cantidad
		FROM lineas_pedido WHERE pedido_id = ANY($1)
	`
	filasLineas, err := r.pool.Query(ctx, consultaLineas, idsPedidos)
	if err != nil {
		return puertos.PaginaPedidos{}, fmt.Errorf("postgres: obtener líneas de la página de pedidos: %w", err)
	}
	defer filasLineas.Close()

	lineasPorPedido := make(map[entidades.PedidoID][]entidades.LineaPedido)
	for filasLineas.Next() {
		var pedidoID entidades.PedidoID
		var linea entidades.LineaPedido
		if err := filasLineas.Scan(&pedidoID, &linea.VarianteID, &linea.NombreProducto, &linea.DescripcionVariante,
			&linea.SKU, &linea.PrecioUnitario, &linea.Cantidad); err != nil {
			return puertos.PaginaPedidos{}, fmt.Errorf("postgres: leer línea de pedido: %w", err)
		}
		lineasPorPedido[pedidoID] = append(lineasPorPedido[pedidoID], linea)
	}
	if err := filasLineas.Err(); err != nil {
		return puertos.PaginaPedidos{}, fmt.Errorf("postgres: obtener líneas de la página de pedidos: %w", err)
	}

	for i := range pedidos {
		pedidos[i].Lineas = lineasPorPedido[pedidos[i].ID]
	}

	return puertos.PaginaPedidos{Pedidos: pedidos, CursorSiguiente: cursorSiguiente}, nil
}
