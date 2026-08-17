package aplicacion

import (
	"context"
	"fmt"
	"strings"
	"time"

	"ecommerce/backend/internal/dominio"
	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// duracionReservaCheckout es cuánto tiempo queda apartado el stock de un
// pedido mientras sigue "pendiente" de pago. Pasado ese tiempo, el job en
// segundo plano de la Fase 6 lo libera y cancela el pedido.
const duracionReservaCheckout = 15 * time.Minute

// IniciarCheckout es el caso de uso más importante del proyecto: convierte
// un carrito en un Pedido real, reserva el stock necesario, y le pide a la
// pasarela de pago un intento de cobro. Ver docs/PAGOS.md para el flujo
// completo de Stripe explicado paso a paso.
type IniciarCheckout struct {
	Carritos   puertos.RepositorioCarritos
	Productos  puertos.RepositorioProductos
	Pedidos    puertos.RepositorioPedidos
	Pagos      puertos.RepositorioPagos
	Inventario puertos.RepositorioInventario
	Pasarela   puertos.PasarelaPago
	Reloj      puertos.Reloj
}

type IniciarCheckoutEntrada struct {
	CarritoID      entidades.CarritoID
	UsuarioID      *entidades.UsuarioID
	EmailContacto  string
	DireccionEnvio entidades.DireccionEnvio
}

type IniciarCheckoutSalida struct {
	Pedido entidades.Pedido
	// ClienteSecreto es lo que el frontend necesita para completar el
	// pago con Stripe Elements (Fase 7) directamente desde el navegador
	// del cliente — nunca se guarda en el servidor.
	ClienteSecreto string
}

func (c IniciarCheckout) Ejecutar(ctx context.Context, entrada IniciarCheckoutEntrada) (IniciarCheckoutSalida, error) {
	carrito, err := c.Carritos.ObtenerPorID(ctx, entrada.CarritoID)
	if err != nil {
		return IniciarCheckoutSalida{}, err
	}
	if carrito.EstaVacio() {
		return IniciarCheckoutSalida{}, dominio.ErrCarritoVacio
	}

	pedidoID := entidades.NuevoPedidoID()

	// PASO 1: construir cada línea del pedido a partir del catálogo REAL
	// en este mismo instante — nunca a partir de nada que mande el
	// cliente. El carrito solo dice "esta variante, esta cantidad"; el
	// precio y el nombre se toman siempre de la base de datos. Esto es lo
	// que impide el ataque de "manipular el precio en el navegador": ver
	// docs/PAGOS.md.
	lineas := make([]entidades.LineaPedido, 0, len(carrito.Items))
	movimientos := make([]entidades.MovimientoInventario, 0, len(carrito.Items))

	for _, item := range carrito.Items {
		variante, err := c.Productos.ObtenerVariantePorID(ctx, item.VarianteID)
		if err != nil {
			return IniciarCheckoutSalida{}, err
		}

		nombreProducto, _, err := c.Productos.ObtenerResumenProducto(ctx, variante.ProductoID)
		if err != nil {
			return IniciarCheckoutSalida{}, err
		}

		lineas = append(lineas, entidades.LineaPedido{
			VarianteID:          variante.ID,
			NombreProducto:      nombreProducto,
			DescripcionVariante: descripcionVariante(*variante),
			SKU:                 variante.SKU,
			PrecioUnitario:      variante.PrecioCentavos,
			Cantidad:            item.Cantidad,
		})

		movimientos = append(movimientos, entidades.MovimientoInventario{
			ID:         entidades.NuevoMovimientoID(),
			VarianteID: variante.ID,
			Tipo:       entidades.MovimientoReserva,
			Cantidad:   -item.Cantidad,
			PedidoID:   &pedidoID,
			Motivo:     "reserva de checkout",
		})
	}

	ahora := c.Reloj.Ahora()
	reservaExpira := ahora.Add(duracionReservaCheckout)

	pedido := entidades.Pedido{
		ID:           pedidoID,
		NumeroPedido: generarNumeroPedido(pedidoID, ahora),
		UsuarioID:    entrada.UsuarioID,
		// En minúsculas por la misma razón que entidades.NuevoUsuario
		// normaliza el email de una cuenta (ver ese comentario): así
		// "Buscar mi pedido" encuentra el pedido sin importar con qué
		// combinación de mayúsculas se escriba el email la segunda vez.
		EmailContacto:   strings.ToLower(strings.TrimSpace(entrada.EmailContacto)),
		DireccionEnvio:  entrada.DireccionEnvio,
		Estado:          entidades.PedidoPendiente,
		Lineas:          lineas,
		ReservaExpiraEn: &reservaExpira,
		CreadoEn:        ahora,
		ActualizadoEn:   ahora,
	}
	pedido.CalcularTotal()

	// PASO 2: reservar el stock de TODAS las líneas como una sola
	// operación atómica (ver RegistrarMovimientos en
	// infraestructura/postgres/inventario.go): si una sola variante no
	// tiene stock suficiente, NINGUNA reserva de este checkout se aplica.
	if err := c.Inventario.RegistrarMovimientos(ctx, movimientos); err != nil {
		return IniciarCheckoutSalida{}, err
	}

	// PASO 3: crear el pedido en estado "pendiente". A partir de aquí el
	// stock ya está reservado; si algo falla en los pasos siguientes, el
	// pedido queda pendiente con su reserva, y el job de la Fase 6 lo
	// libera solo al vencer — no hace falta deshacer nada a mano aquí.
	if err := c.Pedidos.Guardar(ctx, &pedido); err != nil {
		return IniciarCheckoutSalida{}, err
	}

	// PASO 4: pedirle a Stripe (o al doble de prueba en los tests) que
	// cree un intento de cobro por el TOTAL YA RECALCULADO del pedido.
	intento, err := c.Pasarela.CrearIntentoDePago(ctx, pedido.Total, pedido.ID)
	if err != nil {
		return IniciarCheckoutSalida{}, fmt.Errorf("crear intento de pago: %w", err)
	}

	// PASO 5: guardar el registro local del intento de pago, en estado
	// "pendiente". El webhook de la Fase 6 lo encontrará por
	// ReferenciaProveedor cuando Stripe confirme (o rechace) el cobro.
	pago := entidades.Pago{
		ID:                  entidades.NuevoPagoID(),
		PedidoID:            pedido.ID,
		ReferenciaProveedor: intento.ReferenciaProveedor,
		Monto:               pedido.Total,
		Estado:              entidades.PagoPendiente,
		CreadoEn:            ahora,
		ActualizadoEn:       ahora,
	}
	if err := c.Pagos.Guardar(ctx, &pago); err != nil {
		return IniciarCheckoutSalida{}, fmt.Errorf("guardar registro de pago: %w", err)
	}

	return IniciarCheckoutSalida{Pedido: pedido, ClienteSecreto: intento.ClienteSecreto}, nil
}

// descripcionVariante arma un texto legible como "Talla M, Azul" a partir
// de los atributos de la variante, omitiendo los que estén vacíos (no
// todos los productos tienen talla y color — ej. un accesorio puede tener
// solo color).
func descripcionVariante(v entidades.Variante) string {
	var partes []string
	if v.Talla != "" {
		partes = append(partes, "Talla "+v.Talla)
	}
	if v.Color != "" {
		partes = append(partes, v.Color)
	}
	return strings.Join(partes, ", ")
}

// generarNumeroPedido arma un identificador corto y legible para humanos
// (ej. "PED-2026-A3F91B2C") a partir del ID único del pedido — no hace
// falta una secuencia de base de datos aparte: el ID ya es único, esto
// solo lo presenta en un formato más cómodo de leer y comunicar
// (por teléfono, en un correo, etc.) que un UUID completo.
func generarNumeroPedido(id entidades.PedidoID, ahora time.Time) string {
	sinGuiones := strings.ReplaceAll(string(id), "-", "")
	sufijo := strings.ToUpper(sinGuiones)
	if len(sufijo) > 8 {
		sufijo = sufijo[:8]
	}
	return fmt.Sprintf("PED-%d-%s", ahora.Year(), sufijo)
}
