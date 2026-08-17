package entidades

import "time"

// EstadoPedido es uno de los estados de la máquina de estados del pedido.
// Ver maquina_estados.go para las transiciones permitidas entre ellos.
type EstadoPedido string

const (
	PedidoPendiente   EstadoPedido = "pendiente"
	PedidoPagado      EstadoPedido = "pagado"
	PedidoPreparando  EstadoPedido = "preparando"
	PedidoEnviado     EstadoPedido = "enviado"
	PedidoEntregado   EstadoPedido = "entregado"
	PedidoCancelado   EstadoPedido = "cancelado"
	PedidoReembolsado EstadoPedido = "reembolsado"
)

// DireccionEnvio es la dirección básica capturada en el checkout (decisión
// de la Fase 0: sin cálculo de costos de envío ni múltiples direcciones
// guardadas, solo lo necesario para que el admin sepa a dónde mandar el
// pedido).
type DireccionEnvio struct {
	NombreDestinatario string
	Linea1             string
	Linea2             string
	Ciudad             string
	Provincia          string
	CodigoPostal       string
	Pais               string
	Telefono           string
}

// LineaPedido es una INSTANTÁNEA de una variante comprada, tal como era en
// el momento del pedido — no una referencia que haya que resolver contra
// el catálogo actual. Guarda su propio nombre y precio copiados en ese
// instante.
//
// Esto importa porque el catálogo cambia con el tiempo: un producto puede
// subir de precio, cambiar de nombre o incluso eliminarse. Si LineaPedido
// solo guardara "VarianteID" y fuera a buscar el precio actual cada vez
// que se muestra el pedido, un pedido de hace tres meses mostraría precios
// de HOY, no los que el cliente realmente pagó — y eso rompe cualquier
// factura, reporte contable o disputa con el cliente.
type LineaPedido struct {
	VarianteID VarianteID
	// NombreProducto y DescripcionVariante son copias de texto (ej.
	// "Camiseta básica", "Talla M, Azul") tomadas en el momento de la
	// compra, no punteros al catálogo.
	NombreProducto      string
	DescripcionVariante string
	SKU                 string
	PrecioUnitario      Centavos
	Cantidad            int
}

// Subtotal es el precio de esta línea completa (precio unitario × cantidad).
func (l LineaPedido) Subtotal() Centavos {
	return l.PrecioUnitario * Centavos(l.Cantidad)
}

// Pedido es la compra de un cliente, desde que inicia el checkout hasta
// que se entrega (o se cancela/reembolsa). Puede pertenecer a un usuario
// registrado (UsuarioID no nil) o ser un pedido de invitado, identificado
// para su consulta por NumeroPedido + EmailContacto (decisión de la
// Fase 0).
type Pedido struct {
	ID             PedidoID
	NumeroPedido   string // identificador corto y legible, ej. "PED-2026-000123"
	UsuarioID      *UsuarioID
	EmailContacto  string
	DireccionEnvio DireccionEnvio
	Estado         EstadoPedido
	Lineas         []LineaPedido
	Total          Centavos

	// ReservaExpiraEn marca hasta cuándo queda apartado el stock de este
	// pedido mientras sigue "pendiente" de pago. El job en segundo plano
	// de la Fase 6 libera el stock y cancela los pedidos cuya reserva ya
	// venció. Es nil para pedidos que ya no están pendientes (ver
	// CambiarEstado).
	ReservaExpiraEn *time.Time

	CreadoEn      time.Time
	ActualizadoEn time.Time
}

// CalcularTotal recalcula Total sumando el subtotal de cada línea. Se
// llama SIEMPRE en el servidor, a partir de los precios ya congelados en
// las líneas del pedido (que a su vez se copiaron del catálogo en el
// momento del checkout) — nunca a partir de un total que mande el
// frontend. Ver docs/PAGOS.md para el ataque concreto que esto previene.
func (p *Pedido) CalcularTotal() {
	var total Centavos
	for _, linea := range p.Lineas {
		total += linea.Subtotal()
	}
	p.Total = total
}
