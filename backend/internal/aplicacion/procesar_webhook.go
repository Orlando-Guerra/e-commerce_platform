package aplicacion

import (
	"context"
	"fmt"
	"log"

	"ecommerce/backend/internal/dominio/entidades"
	"ecommerce/backend/internal/dominio/puertos"
)

// ProcesarWebhookPago es el caso de uso que recibe eventos de la pasarela
// de pago y actualiza el pedido correspondiente. Es la ÚNICA forma en que
// un pedido pasa a "pagado" — ver docs/PAGOS.md, regla 2: la página de
// "pago exitoso" que ve el cliente en el navegador NUNCA dispara esto.
type ProcesarWebhookPago struct {
	Pasarela    puertos.PasarelaPago
	Eventos     puertos.RepositorioEventosWebhook
	Pagos       puertos.RepositorioPagos
	Pedidos     puertos.RepositorioPedidos
	Inventario  puertos.RepositorioInventario
	Notificador puertos.Notificador
}

// Ejecutar verifica la firma, comprueba idempotencia, y aplica el efecto
// del evento. El orden importa:
//  1. Verificar la firma PRIMERO — si no es de fiar, no se hace nada más
//     con el contenido (ver docs/PAGOS.md, regla 3).
//  2. Comprobar idempotencia SEGUNDO, antes de tocar nada de negocio — si
//     ya se procesó este evento, no se repite ningún efecto.
//  3. Aplicar el efecto de negocio (marcar pagado, marcar fallido,
//     marcar reembolsado) solo si las dos comprobaciones anteriores
//     pasaron.
func (c ProcesarWebhookPago) Ejecutar(ctx context.Context, payload []byte, firmaCabecera string) error {
	evento, err := c.Pasarela.VerificarWebhook(payload, firmaCabecera)
	if err != nil {
		return err // ya envuelve dominio.ErrFirmaWebhookInvalida
	}

	esNuevo, err := c.Eventos.RegistrarSiEsNuevo(ctx, evento.ID, string(evento.Tipo))
	if err != nil {
		return fmt.Errorf("registrar evento de webhook: %w", err)
	}
	if !esNuevo {
		// Idempotencia: este evento ya se procesó antes. No es un error
		// — es exactamente el comportamiento esperado cuando Stripe
		// reintenta o entrega un evento duplicado. Se responde éxito sin
		// aplicar el efecto una segunda vez.
		return nil
	}

	switch evento.Tipo {
	case puertos.EventoPagoExitoso:
		return c.procesarPagoExitoso(ctx, evento)
	case puertos.EventoPagoFallido:
		return c.procesarPagoFallido(ctx, evento)
	case puertos.EventoReembolso:
		return c.procesarReembolso(ctx, evento)
	default:
		// Tipo de evento que Stripe manda pero que este proyecto no
		// necesita procesar (hay decenas de tipos de evento distintos).
		// Ya quedó registrado como "visto" arriba; no hay nada más que
		// hacer.
		return nil
	}
}

func (c ProcesarWebhookPago) procesarPagoExitoso(ctx context.Context, evento puertos.EventoPago) error {
	pago, err := c.Pagos.ObtenerPorReferenciaProveedor(ctx, evento.ReferenciaProveedor)
	if err != nil {
		return err
	}

	pago.Estado = entidades.PagoExitoso
	if err := c.Pagos.Guardar(ctx, pago); err != nil {
		return err
	}

	pedido, err := c.Pedidos.ObtenerPorID(ctx, pago.PedidoID)
	if err != nil {
		return err
	}

	if err := pedido.CambiarEstado(entidades.PedidoPagado); err != nil {
		// Puede pasar de forma legítima: por ejemplo, si el pedido ya
		// venció y el job de reservas (más abajo en esta fase) lo
		// canceló justo antes de que este webhook llegara. Se propaga el
		// error tal cual — quien llame decide qué código HTTP devolver.
		return err
	}

	// El pago se confirma: las unidades que se habían RESERVADO salen del
	// inventario para siempre (ver entidades.TipoMovimientoInventario).
	// Esto NO vuelve a tocar "disponible" — ya se había descontado al
	// reservar en el checkout (Fase 5); aquí solo se retiran de
	// "reservado".
	movimientos := make([]entidades.MovimientoInventario, 0, len(pedido.Lineas))
	for _, linea := range pedido.Lineas {
		movimientos = append(movimientos, entidades.MovimientoInventario{
			ID: entidades.NuevoMovimientoID(), VarianteID: linea.VarianteID,
			Tipo: entidades.MovimientoSalidaPorVenta, Cantidad: -linea.Cantidad,
			PedidoID: &pedido.ID, Motivo: "venta confirmada por webhook",
		})
	}
	if err := c.Inventario.RegistrarMovimientos(ctx, movimientos); err != nil {
		return err
	}

	if err := c.Pedidos.Guardar(ctx, pedido); err != nil {
		return err
	}

	// La notificación de confirmación por correo se dispara desde AQUÍ,
	// no desde el checkout (Fase 8) — ver docs/PAGOS.md. Va DESPUÉS de
	// guardar el pedido, y su error se registra en el log pero NO se
	// propaga como el error de todo el caso de uso.
	//
	// Por qué: para cuando se llega aquí, lo crítico (pago confirmado,
	// pedido marcado pagado, stock descontado) ya quedó guardado con
	// éxito. Si se hiciera fallar el webhook completo por un correo que
	// no se pudo enviar, el handler HTTP respondería 500 y Stripe
	// reintentaría (ver api/handlers/webhook.go) — pero ese reintento no
	// serviría de nada: la idempotencia (RegistrarSiEsNuevo, más arriba)
	// ya marcó este evento como procesado, así que el reintento se
	// descartaría sin volver a intentar mandar el correo. Fallar el
	// webhook entero por esto solo gastaría reintentos de Stripe sin
	// ganar nada a cambio — mejor registrar el fallo para poder
	// diagnosticarlo (o reenviar el correo a mano) y responder éxito
	// igual, ya que el pedido en sí quedó correctamente procesado.
	if err := c.Notificador.NotificarPedidoConfirmado(ctx, *pedido); err != nil {
		log.Printf("no se pudo enviar el correo de confirmación del pedido %s: %v", pedido.NumeroPedido, err)
	}

	return nil
}

func (c ProcesarWebhookPago) procesarPagoFallido(ctx context.Context, evento puertos.EventoPago) error {
	pago, err := c.Pagos.ObtenerPorReferenciaProveedor(ctx, evento.ReferenciaProveedor)
	if err != nil {
		return err
	}

	pago.Estado = entidades.PagoFallido

	// El PEDIDO no cambia de estado aquí a propósito (decisión de la
	// Fase 2, ver docs/CONTEXTO.md): sigue "pendiente", porque un intento
	// de pago fallido no significa que el cliente se haya rendido — puede
	// reintentar con otra tarjeta usando el mismo cliente_secreto,
	// mientras su reserva de stock siga vigente.
	return c.Pagos.Guardar(ctx, pago)
}

func (c ProcesarWebhookPago) procesarReembolso(ctx context.Context, evento puertos.EventoPago) error {
	pago, err := c.Pagos.ObtenerPorReferenciaProveedor(ctx, evento.ReferenciaProveedor)
	if err != nil {
		return err
	}

	pago.Estado = entidades.PagoReembolsado
	if err := c.Pagos.Guardar(ctx, pago); err != nil {
		return err
	}

	pedido, err := c.Pedidos.ObtenerPorID(ctx, pago.PedidoID)
	if err != nil {
		return err
	}

	if err := pedido.CambiarEstado(entidades.PedidoReembolsado); err != nil {
		return err
	}

	// Decisión deliberada: un reembolso NO repone stock automáticamente.
	// La mercancía reembolsada normalmente pasa por una revisión física
	// (¿llegó de vuelta? ¿en qué estado?) antes de poder venderse de
	// nuevo — eso es una decisión operativa del almacén, no algo que el
	// sistema deba asumir en automático. Si hace falta reponer stock tras
	// un reembolso, es un "ajuste" manual (entidades.MovimientoAjuste).

	return c.Pedidos.Guardar(ctx, pedido)
}
