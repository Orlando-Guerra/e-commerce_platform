package aplicacion_test

import (
	"context"
	"sync"
	"time"

	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// Este archivo reúne implementaciones EN MEMORIA de todos los puertos del
// dominio — los "dobles de prueba" que hacen posible probar los casos de
// uso sin Postgres, sin Stripe, sin SMTP. Es exactamente el beneficio que
// se explicó desde la Fase 2 al diseñar los puertos: los casos de uso no
// saben (ni les importa) si están hablando con la infraestructura real o
// con uno de estos dobles.
//
// Se diferencian de las pruebas de integración (que sí usan Postgres
// real, ver docs/PRUEBAS.md) en que estas corren en memoria: no
// necesitan Docker levantado, corren en milisegundos, y prueban
// ÚNICAMENTE la lógica de los casos de uso — no si el SQL está bien
// escrito (eso lo prueban las de integración).

// ---------- RepositorioProductos ----------

type repoProductosFalso struct {
	mu        sync.Mutex
	productos map[entidades.ProductoID]entidades.Producto
}

func nuevoRepoProductosFalso() *repoProductosFalso {
	return &repoProductosFalso{productos: map[entidades.ProductoID]entidades.Producto{}}
}

func (r *repoProductosFalso) Guardar(ctx context.Context, p *entidades.Producto) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.productos[p.ID] = *p
	return nil
}

func (r *repoProductosFalso) ObtenerPorID(ctx context.Context, id entidades.ProductoID) (*entidades.Producto, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.productos[id]
	if !ok {
		return nil, dominio.ErrNoEncontrado
	}
	copia := p
	return &copia, nil
}

func (r *repoProductosFalso) ObtenerVariantePorID(ctx context.Context, id entidades.VarianteID) (*entidades.Variante, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.productos {
		for _, v := range p.Variantes {
			if v.ID == id {
				copia := v
				return &copia, nil
			}
		}
	}
	return nil, dominio.ErrNoEncontrado
}

func (r *repoProductosFalso) Eliminar(ctx context.Context, id entidades.ProductoID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.productos, id)
	return nil
}

func (r *repoProductosFalso) Listar(ctx context.Context, filtro puertos.FiltroProductos) (puertos.PaginaProductos, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var resultado []entidades.Producto
	for _, p := range r.productos {
		if filtro.CategoriaID != nil && p.CategoriaID != *filtro.CategoriaID {
			continue
		}
		resultado = append(resultado, p)
	}
	return puertos.PaginaProductos{Productos: resultado}, nil
}

func (r *repoProductosFalso) ObtenerResumenProducto(ctx context.Context, id entidades.ProductoID) (string, string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.productos[id]
	if !ok {
		return "", "", dominio.ErrNoEncontrado
	}
	return p.Nombre, p.ImagenURL, nil
}

var _ puertos.RepositorioProductos = (*repoProductosFalso)(nil)

// ---------- RepositorioCategorias ----------

type repoCategoriasFalso struct {
	mu         sync.Mutex
	categorias map[entidades.CategoriaID]entidades.Categoria
}

func nuevoRepoCategoriasFalso() *repoCategoriasFalso {
	return &repoCategoriasFalso{categorias: map[entidades.CategoriaID]entidades.Categoria{}}
}

func (r *repoCategoriasFalso) Guardar(ctx context.Context, c *entidades.Categoria) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.categorias[c.ID] = *c
	return nil
}

func (r *repoCategoriasFalso) ObtenerPorID(ctx context.Context, id entidades.CategoriaID) (*entidades.Categoria, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.categorias[id]
	if !ok {
		return nil, dominio.ErrNoEncontrado
	}
	copia := c
	return &copia, nil
}

func (r *repoCategoriasFalso) Listar(ctx context.Context) ([]entidades.Categoria, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var resultado []entidades.Categoria
	for _, c := range r.categorias {
		resultado = append(resultado, c)
	}
	return resultado, nil
}

func (r *repoCategoriasFalso) Eliminar(ctx context.Context, id entidades.CategoriaID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.categorias, id)
	return nil
}

var _ puertos.RepositorioCategorias = (*repoCategoriasFalso)(nil)

// ---------- RepositorioCarritos ----------

type repoCarritosFalso struct {
	mu       sync.Mutex
	carritos map[entidades.CarritoID]entidades.Carrito
}

func nuevoRepoCarritosFalso() *repoCarritosFalso {
	return &repoCarritosFalso{carritos: map[entidades.CarritoID]entidades.Carrito{}}
}

func (r *repoCarritosFalso) Guardar(ctx context.Context, c *entidades.Carrito) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.carritos[c.ID] = *c
	return nil
}

func (r *repoCarritosFalso) ObtenerPorID(ctx context.Context, id entidades.CarritoID) (*entidades.Carrito, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.carritos[id]
	if !ok {
		return nil, dominio.ErrNoEncontrado
	}
	copia := c
	return &copia, nil
}

var _ puertos.RepositorioCarritos = (*repoCarritosFalso)(nil)

// ---------- RepositorioPedidos ----------

type repoPedidosFalso struct {
	mu      sync.Mutex
	pedidos map[entidades.PedidoID]entidades.Pedido
}

func nuevoRepoPedidosFalso() *repoPedidosFalso {
	return &repoPedidosFalso{pedidos: map[entidades.PedidoID]entidades.Pedido{}}
}

func (r *repoPedidosFalso) Guardar(ctx context.Context, p *entidades.Pedido) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pedidos[p.ID] = *p
	return nil
}

func (r *repoPedidosFalso) ObtenerPorID(ctx context.Context, id entidades.PedidoID) (*entidades.Pedido, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.pedidos[id]
	if !ok {
		return nil, dominio.ErrNoEncontrado
	}
	copia := p
	return &copia, nil
}

func (r *repoPedidosFalso) ObtenerPorNumeroYEmail(ctx context.Context, numero, email string) (*entidades.Pedido, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.pedidos {
		if p.NumeroPedido == numero && p.EmailContacto == email {
			copia := p
			return &copia, nil
		}
	}
	return nil, dominio.ErrNoEncontrado
}

func (r *repoPedidosFalso) ObtenerPendientesVencidos(ctx context.Context, ahora time.Time) ([]entidades.Pedido, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var resultado []entidades.Pedido
	for _, p := range r.pedidos {
		if p.Estado == entidades.PedidoPendiente && p.ReservaExpiraEn != nil && !p.ReservaExpiraEn.After(ahora) {
			resultado = append(resultado, p)
		}
	}
	return resultado, nil
}

func (r *repoPedidosFalso) Listar(ctx context.Context, filtro puertos.FiltroPedidos) (puertos.PaginaPedidos, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var resultado []entidades.Pedido
	for _, p := range r.pedidos {
		if filtro.Estado != nil && p.Estado != *filtro.Estado {
			continue
		}
		if filtro.Desde != nil && p.CreadoEn.Before(*filtro.Desde) {
			continue
		}
		if filtro.Hasta != nil && p.CreadoEn.After(*filtro.Hasta) {
			continue
		}
		if filtro.UsuarioID != nil && (p.UsuarioID == nil || *p.UsuarioID != *filtro.UsuarioID) {
			continue
		}
		resultado = append(resultado, p)
	}
	return puertos.PaginaPedidos{Pedidos: resultado}, nil
}

var _ puertos.RepositorioPedidos = (*repoPedidosFalso)(nil)

// ---------- RepositorioUsuarios ----------

type repoUsuariosFalso struct {
	mu        sync.Mutex
	usuarios  map[entidades.UsuarioID]entidades.Usuario
	porCorreo map[string]entidades.UsuarioID
}

func nuevoRepoUsuariosFalso() *repoUsuariosFalso {
	return &repoUsuariosFalso{
		usuarios:  map[entidades.UsuarioID]entidades.Usuario{},
		porCorreo: map[string]entidades.UsuarioID{},
	}
}

func (r *repoUsuariosFalso) Guardar(ctx context.Context, u *entidades.Usuario) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if idExistente, existe := r.porCorreo[u.Email]; existe && idExistente != u.ID {
		return dominio.ErrEmailYaRegistrado
	}
	r.usuarios[u.ID] = *u
	r.porCorreo[u.Email] = u.ID
	return nil
}

func (r *repoUsuariosFalso) ObtenerPorID(ctx context.Context, id entidades.UsuarioID) (*entidades.Usuario, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.usuarios[id]
	if !ok {
		return nil, dominio.ErrNoEncontrado
	}
	copia := u
	return &copia, nil
}

func (r *repoUsuariosFalso) ObtenerPorEmail(ctx context.Context, email string) (*entidades.Usuario, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id, ok := r.porCorreo[email]
	if !ok {
		return nil, dominio.ErrNoEncontrado
	}
	u := r.usuarios[id]
	return &u, nil
}

var _ puertos.RepositorioUsuarios = (*repoUsuariosFalso)(nil)

// ---------- RepositorioInventario ----------
//
// Reimplementa a propósito la misma regla de dos bolsas
// (disponible/reservado) que la Fase 3 documentó para Postgres — un
// doble de prueba solo es útil si se comporta como el real ante las
// mismas reglas de negocio, no solo ante el camino feliz.

type stockFalso struct {
	disponible int
	reservado  int
}

type repoInventarioFalso struct {
	mu    sync.Mutex
	stock map[entidades.VarianteID]*stockFalso
}

func nuevoRepoInventarioFalso() *repoInventarioFalso {
	return &repoInventarioFalso{stock: map[entidades.VarianteID]*stockFalso{}}
}

// establecerStock es un helper SOLO de test para dejar preparado el
// stock inicial de una variante, sin pasar por un movimiento de
// "entrada" — más directo para dejar listo un escenario.
func (r *repoInventarioFalso) establecerStock(id entidades.VarianteID, disponible int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stock[id] = &stockFalso{disponible: disponible}
}

func (r *repoInventarioFalso) aplicar(m *entidades.MovimientoInventario) error {
	s, ok := r.stock[m.VarianteID]
	if !ok {
		return dominio.ErrNoEncontrado
	}

	disponible, reservado := s.disponible, s.reservado
	switch m.Tipo {
	case entidades.MovimientoEntrada, entidades.MovimientoAjuste:
		disponible += m.Cantidad
	case entidades.MovimientoReserva, entidades.MovimientoLiberacion:
		disponible += m.Cantidad
		reservado -= m.Cantidad
	case entidades.MovimientoSalidaPorVenta:
		reservado += m.Cantidad
	}

	if disponible < 0 || reservado < 0 {
		return dominio.ErrStockInsuficiente
	}
	s.disponible, s.reservado = disponible, reservado
	return nil
}

func (r *repoInventarioFalso) RegistrarMovimiento(ctx context.Context, m *entidades.MovimientoInventario) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.aplicar(m)
}

func (r *repoInventarioFalso) RegistrarMovimientos(ctx context.Context, movimientos []entidades.MovimientoInventario) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// "Todo o nada": se prueba primero sobre una copia de los saldos
	// afectados, y solo si TODOS los movimientos son válidos se aplican
	// de verdad — mismo contrato que la implementación real de Postgres
	// (Fase 5), aunque aquí no hace falta resolver interbloqueos (no hay
	// bloqueos reales en un mapa en memoria de un solo test secuencial).
	copias := map[entidades.VarianteID]stockFalso{}
	for _, m := range movimientos {
		if _, ya := copias[m.VarianteID]; !ya {
			s, ok := r.stock[m.VarianteID]
			if !ok {
				return dominio.ErrNoEncontrado
			}
			copias[m.VarianteID] = *s
		}
	}
	for _, m := range movimientos {
		c := copias[m.VarianteID]
		switch m.Tipo {
		case entidades.MovimientoEntrada, entidades.MovimientoAjuste:
			c.disponible += m.Cantidad
		case entidades.MovimientoReserva, entidades.MovimientoLiberacion:
			c.disponible += m.Cantidad
			c.reservado -= m.Cantidad
		case entidades.MovimientoSalidaPorVenta:
			c.reservado += m.Cantidad
		}
		if c.disponible < 0 || c.reservado < 0 {
			return dominio.ErrStockInsuficiente
		}
		copias[m.VarianteID] = c
	}
	for id, c := range copias {
		c := c
		r.stock[id] = &c
	}
	return nil
}

func (r *repoInventarioFalso) StockDisponible(ctx context.Context, id entidades.VarianteID) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.stock[id]
	if !ok {
		return 0, dominio.ErrNoEncontrado
	}
	return s.disponible, nil
}

var _ puertos.RepositorioInventario = (*repoInventarioFalso)(nil)

// ---------- RepositorioPagos ----------

type repoPagosFalso struct {
	mu    sync.Mutex
	pagos map[entidades.PagoID]entidades.Pago
}

func nuevoRepoPagosFalso() *repoPagosFalso {
	return &repoPagosFalso{pagos: map[entidades.PagoID]entidades.Pago{}}
}

func (r *repoPagosFalso) Guardar(ctx context.Context, p *entidades.Pago) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pagos[p.ID] = *p
	return nil
}

func (r *repoPagosFalso) ObtenerPorReferenciaProveedor(ctx context.Context, referencia string) (*entidades.Pago, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.pagos {
		if p.ReferenciaProveedor == referencia {
			copia := p
			return &copia, nil
		}
	}
	return nil, dominio.ErrNoEncontrado
}

func (r *repoPagosFalso) ObtenerPorPedidoID(ctx context.Context, pedidoID entidades.PedidoID) ([]entidades.Pago, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var resultado []entidades.Pago
	for _, p := range r.pagos {
		if p.PedidoID == pedidoID {
			resultado = append(resultado, p)
		}
	}
	return resultado, nil
}

var _ puertos.RepositorioPagos = (*repoPagosFalso)(nil)

// ---------- RepositorioEventosWebhook ----------

type repoEventosFalso struct {
	mu     sync.Mutex
	vistos map[string]bool
}

func nuevoRepoEventosFalso() *repoEventosFalso {
	return &repoEventosFalso{vistos: map[string]bool{}}
}

func (r *repoEventosFalso) RegistrarSiEsNuevo(ctx context.Context, eventoID, tipo string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.vistos[eventoID] {
		return false, nil
	}
	r.vistos[eventoID] = true
	return true, nil
}

var _ puertos.RepositorioEventosWebhook = (*repoEventosFalso)(nil)

// ---------- HasheadorContrasenas y GeneradorTokens ----------
//
// Nada de bcrypt ni JWT reales aquí — solo lo mínimo para que
// RegistrarUsuario/IniciarSesion puedan probarse sin esas librerías.

type hasheadorFalso struct{}

func (hasheadorFalso) Hashear(contrasenaPlana string) (string, error) {
	return "hash:" + contrasenaPlana, nil
}
func (hasheadorFalso) Verificar(hash, contrasenaPlana string) bool {
	return hash == "hash:"+contrasenaPlana
}

var _ puertos.HasheadorContrasenas = hasheadorFalso{}

type generadorTokensFalso struct{}

func (generadorTokensFalso) Generar(usuarioID entidades.UsuarioID, rol entidades.Rol) (string, error) {
	return "token:" + string(usuarioID) + ":" + string(rol), nil
}
func (generadorTokensFalso) Validar(token string) (puertos.ClaimsToken, error) {
	return puertos.ClaimsToken{}, nil
}

var _ puertos.GeneradorTokens = generadorTokensFalso{}
