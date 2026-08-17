// Package puertos define las interfaces que el dominio necesita para
// hablar con el mundo exterior (base de datos, pasarela de pago,
// notificaciones, reloj), sin saber nada de cómo están implementadas.
//
// Un "puerto" es la interfaz (lo que el dominio necesita); un "adaptador"
// es la implementación concreta (lo que vive en infraestructura/). Esto es
// lo que permite, por ejemplo, testear un caso de uso completo de checkout
// con una base de datos falsa en memoria, sin levantar Postgres.
package puertos

import (
	"context"
	"time"

	"ecommerce/backend/internal/dominio/entidades"
)

// RepositorioProductos guarda y recupera productos junto con sus
// variantes. Producto es la raíz del agregado "producto + variantes": se
// guarda y se lee siempre como una unidad. ObtenerVariantePorID es la
// excepción deliberada: el checkout (Fase 5) necesita cargar una variante
// concreta rápido, sin traer todo el producto con todas sus variantes.
type RepositorioProductos interface {
	Guardar(ctx context.Context, producto *entidades.Producto) error
	ObtenerPorID(ctx context.Context, id entidades.ProductoID) (*entidades.Producto, error)
	ObtenerVariantePorID(ctx context.Context, id entidades.VarianteID) (*entidades.Variante, error)
	Eliminar(ctx context.Context, id entidades.ProductoID) error

	// Listar devuelve una página de productos que cumplen el filtro,
	// usando paginación por cursor (ver FiltroProductos.Cursor). Se
	// definió hasta la Fase 4, junto con el resto de la paginación.
	Listar(ctx context.Context, filtro FiltroProductos) (PaginaProductos, error)

	// ObtenerResumenProducto devuelve solo el nombre y la imagen de un
	// producto, sin cargar sus variantes. Lo usa el checkout (Fase 5)
	// para armar la instantánea de cada línea de pedido, y el carrito
	// (Fase 7) para mostrar cada línea con nombre e imagen — en ningún
	// caso hace falta cargar el agregado completo (con todas sus otras
	// variantes) solo para esto.
	ObtenerResumenProducto(ctx context.Context, id entidades.ProductoID) (nombre, imagenURL string, err error)
}

// FiltroProductos son los criterios opcionales del listado público y del
// panel de administración. Un puntero nil (o cadena vacía en Busqueda)
// significa "no filtrar por este campo".
type FiltroProductos struct {
	CategoriaID  *entidades.CategoriaID
	PrecioMinimo *entidades.Centavos
	PrecioMaximo *entidades.Centavos
	Busqueda     string // coincidencia parcial, sin distinguir mayúsculas, sobre el nombre

	// Cursor es un token opaco devuelto por una página anterior
	// (PaginaProductos.CursorSiguiente). Vacío para pedir la primera
	// página. Quien llama nunca debe interpretar ni construir un cursor a
	// mano: solo reenviar el que recibió. Ver docs/APRENDIZAJE.md (Fase 4)
	// sobre por qué la paginación por cursor es mejor que OFFSET aquí.
	Cursor string

	// Limite es cuántos productos devolver como máximo por página.
	Limite int
}

// PaginaProductos es una página de resultados de Listar.
type PaginaProductos struct {
	Productos []entidades.Producto

	// CursorSiguiente es el token a pasar en FiltroProductos.Cursor para
	// pedir la siguiente página. Vacío si esta fue la última página.
	CursorSiguiente string
}

// RepositorioCategorias guarda y recupera categorías.
type RepositorioCategorias interface {
	Guardar(ctx context.Context, categoria *entidades.Categoria) error
	ObtenerPorID(ctx context.Context, id entidades.CategoriaID) (*entidades.Categoria, error)
	Listar(ctx context.Context) ([]entidades.Categoria, error)
	Eliminar(ctx context.Context, id entidades.CategoriaID) error
}

// RepositorioCarritos guarda y recupera carritos, tanto de usuarios
// registrados como anónimos.
type RepositorioCarritos interface {
	Guardar(ctx context.Context, carrito *entidades.Carrito) error
	ObtenerPorID(ctx context.Context, id entidades.CarritoID) (*entidades.Carrito, error)
}

// RepositorioPedidos guarda y recupera pedidos.
type RepositorioPedidos interface {
	Guardar(ctx context.Context, pedido *entidades.Pedido) error
	ObtenerPorID(ctx context.Context, id entidades.PedidoID) (*entidades.Pedido, error)

	// ObtenerPorNumeroYEmail permite a un invitado (sin cuenta) consultar
	// su pedido, según la decisión de la Fase 0.
	ObtenerPorNumeroYEmail(ctx context.Context, numeroPedido, email string) (*entidades.Pedido, error)

	// ObtenerPendientesVencidos devuelve los pedidos en estado "pendiente"
	// cuya ReservaExpiraEn ya pasó, para que el job en segundo plano de la
	// Fase 6 los cancele y libere su stock reservado.
	ObtenerPendientesVencidos(ctx context.Context, ahora time.Time) ([]entidades.Pedido, error)

	// Listar devuelve una página de pedidos, con paginación por cursor
	// (mismo mecanismo que RepositorioProductos.Listar, ver Fase 4). Lo
	// usa tanto el panel de administración (sin FiltroPedidos.UsuarioID:
	// todos los pedidos) como "Mis pedidos" (con UsuarioID: solo los del
	// usuario autenticado — ver aplicacion.ListarPedidos y
	// api/handlers/checkout.go).
	Listar(ctx context.Context, filtro FiltroPedidos) (PaginaPedidos, error)
}

// FiltroPedidos son los criterios opcionales del listado de
// administración. Un puntero nil significa "no filtrar por este campo".
type FiltroPedidos struct {
	Estado *entidades.EstadoPedido
	Desde  *time.Time
	Hasta  *time.Time
	// UsuarioID acota el listado a los pedidos de una sola cuenta — es lo
	// que separa "Mis pedidos" (un cliente viendo solo lo suyo) del
	// listado de administración (todos los pedidos). Nil significa "no
	// filtrar por usuario".
	UsuarioID *entidades.UsuarioID
	Cursor    string
	Limite    int
}

type PaginaPedidos struct {
	Pedidos         []entidades.Pedido
	CursorSiguiente string
}

// RepositorioUsuarios guarda y recupera usuarios.
type RepositorioUsuarios interface {
	Guardar(ctx context.Context, usuario *entidades.Usuario) error
	ObtenerPorID(ctx context.Context, id entidades.UsuarioID) (*entidades.Usuario, error)
	ObtenerPorEmail(ctx context.Context, email string) (*entidades.Usuario, error)
}

// RepositorioInventario registra y consulta el historial de movimientos de
// stock (ver entidades.MovimientoInventario y la Fase 3).
type RepositorioInventario interface {
	RegistrarMovimiento(ctx context.Context, movimiento *entidades.MovimientoInventario) error

	// RegistrarMovimientos aplica VARIOS movimientos como una sola
	// operación atómica ("todo o nada"): si cualquiera de ellos fallara
	// (por ejemplo, por stock insuficiente en una sola variante), NINGUNO
	// de los demás se aplica tampoco. La usa el checkout (Fase 5) para
	// reservar el stock de un carrito con varios productos distintos sin
	// dejar reservas "a medias" si una sola línea no tiene stock.
	RegistrarMovimientos(ctx context.Context, movimientos []entidades.MovimientoInventario) error

	// StockDisponible sí es la fuente de verdad del stock (suma de todos
	// los movimientos de esa variante), a diferencia de
	// Variante.StockDisponible, que es solo una instantánea de lectura.
	StockDisponible(ctx context.Context, varianteID entidades.VarianteID) (int, error)
}

// RepositorioPagos guarda y recupera registros de intentos de pago (ver
// entidades.Pago). Se definió hasta la Fase 5 porque hasta el checkout no
// existía nada que necesitara crear un Pago — la lista original de
// puertos de la Fase 2 ya incluía "repositorios" en plural sin enumerar
// cada uno, y este completa el conjunto que faltaba junto a la tabla
// "pagos" construida desde la Fase 3.
type RepositorioPagos interface {
	Guardar(ctx context.Context, pago *entidades.Pago) error

	// ObtenerPorReferenciaProveedor busca por el ID del PaymentIntent de
	// Stripe. Es como el webhook de la Fase 6 va a encontrar a qué Pago
	// local corresponde un evento que llega de Stripe.
	ObtenerPorReferenciaProveedor(ctx context.Context, referencia string) (*entidades.Pago, error)

	ObtenerPorPedidoID(ctx context.Context, pedidoID entidades.PedidoID) ([]entidades.Pago, error)
}

// RepositorioEventosWebhook lleva el registro de qué eventos de webhook ya
// se procesaron, para la idempotencia de la Fase 6: Stripe puede mandar el
// mismo evento más de una vez (reintentos, entregas duplicadas), y este
// repositorio es lo que permite reconocer "esto ya lo vi" y no volver a
// aplicarlo.
type RepositorioEventosWebhook interface {
	// RegistrarSiEsNuevo intenta dejar constancia de que se está
	// procesando el evento eventoID. Devuelve esNuevo=true SOLO si es la
	// primera vez que se ve ese ID (el llamador debe procesarlo);
	// esNuevo=false si ya se había registrado antes (el llamador debe
	// ignorarlo). La comprobación y el registro son una sola operación
	// atómica a propósito — ver el porqué en la implementación de
	// Postgres (Fase 6), es el mismo principio de "verificar y escribir
	// en un solo paso" que ya se usó para la reserva de stock (Fase 3).
	RegistrarSiEsNuevo(ctx context.Context, eventoID string, tipo string) (esNuevo bool, err error)
}
