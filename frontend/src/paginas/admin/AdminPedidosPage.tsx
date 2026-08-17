import { useState } from 'react'
import { Cargando } from '../../componentes/Cargando'
import { MensajeError } from '../../componentes/MensajeError'
import { formatearPrecio } from '../../estado/dinero'
import { useAdminPedidos, useCambiarEstadoPedido } from '../../hooks/useAdmin'
import type { EstadoPedido } from '../../api/tipos'

const TODOS_LOS_ESTADOS: EstadoPedido[] = [
  'pendiente',
  'pagado',
  'preparando',
  'enviado',
  'entregado',
  'cancelado',
  'reembolsado',
]

/**
 * SIGUIENTE_ESTADO_MANUAL refleja, del lado del frontend, la misma regla
 * de negocio que ya aplica el backend (aplicacion.estadosCambiablesManualmente,
 * Fase 7): un admin solo puede avanzar el pedido por la cadena de
 * cumplimiento (pagado → preparando → enviado → entregado), nunca marcar
 * "pagado" o "reembolsado" a mano — eso es exclusivo del webhook de
 * Stripe (ver docs/PAGOS.md). Esta tabla es solo para decidir qué botón
 * mostrar; la validación de verdad la hace el backend igual, así que si
 * este mapa estuviera mal, el peor caso es un botón que el servidor
 * rechaza con un mensaje claro, no un cambio de estado indebido.
 */
const SIGUIENTE_ESTADO_MANUAL: Partial<Record<EstadoPedido, EstadoPedido>> = {
  pagado: 'preparando',
  preparando: 'enviado',
  enviado: 'entregado',
}

export function AdminPedidosPage() {
  const [filtroEstado, setFiltroEstado] = useState<EstadoPedido | ''>('')
  const [desde, setDesde] = useState('')
  const [hasta, setHasta] = useState('')

  const { data, isLoading, isError, error } = useAdminPedidos({
    estado: filtroEstado || undefined,
    desde: desde || undefined,
    hasta: hasta || undefined,
    limite: 50,
  })
  const cambiarEstado = useCambiarEstadoPedido()

  async function manejarCambiarEstado(id: string, estado: EstadoPedido) {
    try {
      await cambiarEstado.mutateAsync({ id, estado })
    } catch (err) {
      alert(err instanceof Error ? err.message : 'No se pudo cambiar el estado.')
    }
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-end gap-3 rounded-2xl border border-slate-200 bg-white/70 p-4 shadow-sm">
        <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
          Estado
          <select
            value={filtroEstado}
            onChange={(e) => setFiltroEstado(e.target.value as EstadoPedido | '')}
            className="rounded-lg border border-slate-300 px-3 py-1.5 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          >
            <option value="">Todos</option>
            {TODOS_LOS_ESTADOS.map((estado) => (
              <option key={estado} value={estado}>
                {estado}
              </option>
            ))}
          </select>
        </label>
        <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
          Desde
          <input
            type="date"
            value={desde}
            onChange={(e) => setDesde(e.target.value)}
            className="rounded-lg border border-slate-300 px-3 py-1.5 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          />
        </label>
        <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
          Hasta
          <input
            type="date"
            value={hasta}
            onChange={(e) => setHasta(e.target.value)}
            className="rounded-lg border border-slate-300 px-3 py-1.5 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          />
        </label>
      </div>

      {isLoading && <Cargando texto="Cargando pedidos…" />}
      {isError && <MensajeError error={error} />}

      {!isLoading && !isError && data?.pedidos.length === 0 && (
        <p className="py-8 text-center text-slate-500">No hay pedidos con estos filtros.</p>
      )}

      <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
        <table className="w-full text-left text-sm">
          <thead>
            <tr className="border-b border-slate-200 bg-slate-50 text-slate-500">
              <th className="px-4 py-3">Número</th>
              <th>Email</th>
              <th>Estado</th>
              <th>Total</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {data?.pedidos.map((p) => {
              const siguiente = SIGUIENTE_ESTADO_MANUAL[p.estado]
              return (
                <tr key={p.id} className="border-b border-slate-50 last:border-0">
                  <td className="px-4 py-3 font-medium text-slate-800">{p.numero_pedido}</td>
                  <td>{p.email_contacto}</td>
                  <td>
                    <span className="rounded-full bg-slate-100 px-2.5 py-1 text-xs font-medium text-slate-700">
                      {p.estado}
                    </span>
                  </td>
                  <td className="font-semibold text-slate-900">{formatearPrecio(p.total_centavos)}</td>
                  <td className="px-4 py-3">
                    {siguiente && (
                      <button
                        onClick={() => manejarCambiarEstado(p.id, siguiente)}
                        disabled={cambiarEstado.isPending}
                        className="rounded-full border border-slate-300 px-3 py-1 text-xs font-medium text-slate-700 transition-colors hover:bg-slate-50 disabled:opacity-50"
                      >
                        Marcar como {siguiente}
                      </button>
                    )}
                  </td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>
    </div>
  )
}
