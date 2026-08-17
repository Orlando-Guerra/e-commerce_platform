import { Link, useParams } from 'react-router-dom'
import { Cargando } from '../componentes/Cargando'
import { MensajeError } from '../componentes/MensajeError'
import { formatearPrecio } from '../estado/dinero'
import { usePedido } from '../hooks/useCheckout'
import type { EstadoPedido } from '../api/tipos'

const TEXTOS_ESTADO: Record<EstadoPedido, { titulo: string; detalle: string }> = {
  pendiente: {
    titulo: 'Confirmando tu pago…',
    detalle: 'Estamos esperando la confirmación de Stripe. Esto normalmente toma solo unos segundos.',
  },
  pagado: { titulo: '¡Pago confirmado!', detalle: 'Tu pedido está pagado y pronto empezará a prepararse.' },
  preparando: { titulo: 'Preparando tu pedido', detalle: 'Tu pedido está siendo preparado para el envío.' },
  enviado: { titulo: 'Pedido enviado', detalle: 'Tu pedido ya salió hacia tu dirección.' },
  entregado: { titulo: 'Pedido entregado', detalle: '¡Gracias por tu compra!' },
  cancelado: { titulo: 'Pedido cancelado', detalle: 'Este pedido fue cancelado. Si crees que es un error, contáctanos.' },
  reembolsado: { titulo: 'Pedido reembolsado', detalle: 'Este pedido fue reembolsado.' },
}

/**
 * ConfirmacionPage NUNCA asume que el pago funcionó porque Stripe
 * redirigió aquí (ver docs/PAGOS.md, regla 2): consulta el estado real
 * del pedido al backend con usePedido, que sondea cada 3 segundos
 * mientras siga "pendiente" — el webhook de Stripe (Fase 6) puede tardar
 * unos segundos más en llegar que el propio navegador.
 */
export function ConfirmacionPage() {
  const { id } = useParams<{ id: string }>()
  const { data: pedido, isLoading, isError, error } = usePedido(id)

  if (isLoading) return <Cargando texto="Cargando tu pedido…" />
  if (isError) return <MensajeError error={error} />
  if (!pedido) return null

  const texto = TEXTOS_ESTADO[pedido.estado]

  return (
    <div className="mx-auto flex max-w-lg flex-col items-center gap-4 rounded-2xl border border-slate-200 bg-white p-8 py-8 text-center shadow-sm">
      <h1 className="text-2xl font-bold tracking-tight text-slate-800">{texto.titulo}</h1>
      <p className="text-slate-600">{texto.detalle}</p>

      {pedido.estado === 'pendiente' && (
        <span className="h-4 w-4 animate-spin rounded-full border-2 border-slate-300 border-t-slate-900" />
      )}

      <div className="w-full rounded-xl border border-slate-200 bg-slate-50 p-4 text-left text-sm">
        <p>
          <strong className="text-slate-800">Número de pedido:</strong> {pedido.numero_pedido}
        </p>
        <p>
          <strong className="text-slate-800">Total:</strong>{' '}
          <span className="font-semibold text-slate-900">{formatearPrecio(pedido.total_centavos)}</span>
        </p>
        <p>
          <strong className="text-slate-800">Estado:</strong> {pedido.estado}
        </p>
        <ul className="mt-2 flex flex-col gap-1">
          {pedido.lineas.map((linea) => (
            <li key={linea.variante_id}>
              {linea.cantidad}× {linea.nombre_producto} ({linea.descripcion_variante}) —{' '}
              {formatearPrecio(linea.precio_unitario_centavos * linea.cantidad)}
            </li>
          ))}
        </ul>
      </div>

      <Link to="/" className="text-sm font-medium text-slate-700 underline-offset-2 hover:underline">
        Volver al catálogo
      </Link>
    </div>
  )
}
