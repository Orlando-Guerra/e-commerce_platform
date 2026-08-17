import { Link } from 'react-router-dom'
import { Cargando } from '../componentes/Cargando'
import { MensajeError } from '../componentes/MensajeError'
import { formatearPrecio } from '../estado/dinero'
import { useMisPedidos } from '../hooks/useCheckout'
import type { EstadoPedido } from '../api/tipos'

const ETIQUETA_ESTADO: Record<EstadoPedido, string> = {
  pendiente: 'Pendiente de pago',
  pagado: 'Pagado — en proceso',
  preparando: 'Preparando',
  enviado: 'Enviado',
  entregado: 'Entregado',
  cancelado: 'Cancelado',
  reembolsado: 'Reembolsado',
}

/**
 * MisPedidosPage es el historial de compras de la cuenta con sesión
 * iniciada: GET /api/mis-pedidos siempre saca "de quién" es la lista del
 * propio token, nunca de nada que mande el frontend, así que aquí no hay
 * ningún filtro que elegir — solo se listan los pedidos de quien está
 * viendo la página.
 *
 * Cada fila enlaza a ConfirmacionPage (la misma pantalla que se ve justo
 * después de pagar): ya sabe mostrar el detalle completo y el estado
 * real de un pedido por su ID, así que no hace falta una pantalla de
 * detalle aparte solo para esto.
 */
export function MisPedidosPage() {
  const { data, isLoading, isError, error } = useMisPedidos()

  if (isLoading) return <Cargando texto="Cargando tus pedidos…" />
  if (isError) return <MensajeError error={error} />

  const pedidos = data?.pedidos ?? []

  if (pedidos.length === 0) {
    return (
      <div className="flex flex-col items-center gap-4 py-16">
        <h1 className="text-2xl font-bold tracking-tight text-slate-800">Mis pedidos</h1>
        <p className="text-slate-500">Todavía no tienes ningún pedido.</p>
        <Link
          to="/"
          className="rounded-lg bg-slate-900 px-4 py-2 text-white shadow-sm transition-all hover:bg-slate-700 hover:shadow-md"
        >
          Ir al catálogo
        </Link>
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-6">
      <h1 className="text-3xl font-extrabold tracking-tight text-slate-800">Mis pedidos</h1>

      <div className="flex flex-col gap-3">
        {pedidos.map((p) => (
          <Link
            key={p.id}
            to={`/confirmacion/${p.id}`}
            className="flex items-center justify-between gap-4 rounded-2xl border border-slate-200 bg-white p-4 shadow-sm transition-all hover:-translate-y-0.5 hover:border-slate-400 hover:shadow-md"
          >
            <div>
              <p className="font-medium text-slate-800">{p.numero_pedido}</p>
              <p className="text-sm text-slate-500">
                {new Date(p.creado_en).toLocaleDateString('es', { year: 'numeric', month: 'long', day: 'numeric' })}
                {' · '}
                {p.lineas.reduce((suma, l) => suma + l.cantidad, 0)} artículo(s)
              </p>
            </div>
            <div className="flex flex-col items-end gap-1">
              <span className="rounded-full bg-slate-100 px-2.5 py-1 text-xs font-medium text-slate-700">
                {ETIQUETA_ESTADO[p.estado]}
              </span>
              <p className="font-semibold text-slate-900">{formatearPrecio(p.total_centavos)}</p>
            </div>
          </Link>
        ))}
      </div>
    </div>
  )
}
