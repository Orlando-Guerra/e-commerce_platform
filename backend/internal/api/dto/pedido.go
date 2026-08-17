package dto

import (
	"time"

	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

type DireccionEnvioDTO struct {
	NombreDestinatario string `json:"nombre_destinatario"`
	Linea1             string `json:"linea1"`
	Linea2             string `json:"linea2"`
	Ciudad             string `json:"ciudad"`
	Provincia          string `json:"provincia"`
	CodigoPostal       string `json:"codigo_postal"`
	Pais               string `json:"pais"`
	Telefono           string `json:"telefono"`
}

func (d DireccionEnvioDTO) AEntidad() entidades.DireccionEnvio {
	return entidades.DireccionEnvio{
		NombreDestinatario: d.NombreDestinatario,
		Linea1:             d.Linea1,
		Linea2:             d.Linea2,
		Ciudad:             d.Ciudad,
		Provincia:          d.Provincia,
		CodigoPostal:       d.CodigoPostal,
		Pais:               d.Pais,
		Telefono:           d.Telefono,
	}
}

func DesdeDireccionEnvio(d entidades.DireccionEnvio) DireccionEnvioDTO {
	return DireccionEnvioDTO{
		NombreDestinatario: d.NombreDestinatario,
		Linea1:             d.Linea1,
		Linea2:             d.Linea2,
		Ciudad:             d.Ciudad,
		Provincia:          d.Provincia,
		CodigoPostal:       d.CodigoPostal,
		Pais:               d.Pais,
		Telefono:           d.Telefono,
	}
}

type LineaPedidoResponse struct {
	VarianteID             string `json:"variante_id"`
	NombreProducto         string `json:"nombre_producto"`
	DescripcionVariante    string `json:"descripcion_variante"`
	SKU                    string `json:"sku"`
	PrecioUnitarioCentavos int64  `json:"precio_unitario_centavos"`
	Cantidad               int    `json:"cantidad"`
}

type PedidoResponse struct {
	ID             string                `json:"id"`
	NumeroPedido   string                `json:"numero_pedido"`
	EmailContacto  string                `json:"email_contacto"`
	DireccionEnvio DireccionEnvioDTO     `json:"direccion_envio"`
	Estado         string                `json:"estado"`
	TotalCentavos  int64                 `json:"total_centavos"`
	Lineas         []LineaPedidoResponse `json:"lineas"`
	CreadoEn       time.Time             `json:"creado_en"`
}

func DesdePedido(p entidades.Pedido) PedidoResponse {
	lineas := make([]LineaPedidoResponse, len(p.Lineas))
	for i, l := range p.Lineas {
		lineas[i] = LineaPedidoResponse{
			VarianteID:             string(l.VarianteID),
			NombreProducto:         l.NombreProducto,
			DescripcionVariante:    l.DescripcionVariante,
			SKU:                    l.SKU,
			PrecioUnitarioCentavos: int64(l.PrecioUnitario),
			Cantidad:               l.Cantidad,
		}
	}
	return PedidoResponse{
		ID:             string(p.ID),
		NumeroPedido:   p.NumeroPedido,
		EmailContacto:  p.EmailContacto,
		DireccionEnvio: DesdeDireccionEnvio(p.DireccionEnvio),
		Estado:         string(p.Estado),
		TotalCentavos:  int64(p.Total),
		Lineas:         lineas,
		CreadoEn:       p.CreadoEn,
	}
}

// PaginaPedidosResponse es la respuesta del listado de administración.
type PaginaPedidosResponse struct {
	Pedidos         []PedidoResponse `json:"pedidos"`
	CursorSiguiente string           `json:"cursor_siguiente"`
}

func DesdePaginaPedidos(pagina puertos.PaginaPedidos) PaginaPedidosResponse {
	pedidos := make([]PedidoResponse, len(pagina.Pedidos))
	for i, p := range pagina.Pedidos {
		pedidos[i] = DesdePedido(p)
	}
	return PaginaPedidosResponse{Pedidos: pedidos, CursorSiguiente: pagina.CursorSiguiente}
}

// CambiarEstadoRequest es el cuerpo de PUT /api/admin/pedidos/{id}/estado.
type CambiarEstadoRequest struct {
	Estado string `json:"estado"`
}

// IniciarCheckoutRequest es el cuerpo de POST /api/checkout.
type IniciarCheckoutRequest struct {
	CarritoID      string            `json:"carrito_id"`
	EmailContacto  string            `json:"email_contacto"`
	DireccionEnvio DireccionEnvioDTO `json:"direccion_envio"`
}

type IniciarCheckoutResponse struct {
	Pedido         PedidoResponse `json:"pedido"`
	ClienteSecreto string         `json:"cliente_secreto"`
}
