import { useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { Cargando } from '../componentes/Cargando'
import { MensajeError } from '../componentes/MensajeError'
import { useAuth } from '../estado/AuthContext'
import { alertaError, alertaExito } from '../estado/alertas'
import { formatearPrecio } from '../estado/dinero'
import { useCarrito } from '../hooks/useCarrito'
import { useProducto } from '../hooks/useCatalogo'

export function ProductoDetallePage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const { usuario } = useAuth()
  const { data: producto, isLoading, isError, error } = useProducto(id)
  const { agregarItem, agregandoItem } = useCarrito()

  const [varianteId, setVarianteId] = useState('')
  const [cantidad, setCantidad] = useState(1)

  if (isLoading) return <Cargando texto="Cargando producto…" />
  if (isError) return <MensajeError error={error} />
  if (!producto) return null

  const variante = producto.variantes.find((v) => v.id === varianteId)

  async function manejarAgregar() {
    // Comprar como invitado ya no está permitido (ver docs/CONTEXTO.md):
    // sin sesión iniciada, se manda a login en vez de intentar agregar
    // al carrito (que de todas formas el backend rechazaría con 401).
    if (!usuario) {
      navigate('/iniciar-sesion')
      return
    }
    if (!variante) {
      alertaError('Elige una variante primero.')
      return
    }
    try {
      await agregarItem({ varianteId: variante.id, cantidad })
      alertaExito('Agregado al carrito.')
    } catch (err) {
      alertaError(err instanceof Error ? err.message : 'No se pudo agregar al carrito.')
    }
  }

  return (
    <div className="grid gap-8 md:grid-cols-2">
      <div className="aspect-square overflow-hidden rounded-2xl border border-slate-200 bg-slate-50 shadow-sm">
        {producto.imagen_url ? (
          <img src={producto.imagen_url} alt={producto.nombre} className="h-full w-full object-cover" />
        ) : (
          <div className="flex h-full items-center justify-center text-slate-300">Sin imagen</div>
        )}
      </div>

      <div className="flex flex-col gap-4">
        <h1 className="text-2xl font-bold tracking-tight text-slate-800">{producto.nombre}</h1>
        <p className="text-slate-600">{producto.descripcion}</p>

        <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
          Variante
          <select
            value={varianteId}
            onChange={(e) => setVarianteId(e.target.value)}
            className="rounded-lg border border-slate-300 px-3 py-2 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          >
            <option value="">Elige talla / color</option>
            {producto.variantes.map((v) => (
              <option key={v.id} value={v.id} disabled={v.stock_disponible === 0}>
                {[v.talla, v.color].filter(Boolean).join(' / ') || v.sku} — {formatearPrecio(v.precio_centavos)}
                {v.stock_disponible === 0 ? ' (agotado)' : ` (${v.stock_disponible} disponibles)`}
              </option>
            ))}
          </select>
        </label>

        {variante && (
          <>
            <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
              Cantidad
              <input
                type="number"
                min={1}
                max={variante.stock_disponible}
                value={cantidad}
                onChange={(e) =>
                  setCantidad(Math.min(variante.stock_disponible, Math.max(1, Number(e.target.value))))
                }
                className="w-24 rounded-lg border border-slate-300 px-3 py-2 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
              />
            </label>

            <div>
              {cantidad > 1 && (
                <p className="text-sm text-slate-500">
                  {formatearPrecio(variante.precio_centavos)} × {cantidad}
                </p>
              )}
              <p className="text-2xl font-bold text-slate-900">
                {formatearPrecio(variante.precio_centavos * cantidad)}
              </p>
            </div>
          </>
        )}

        <button
          onClick={manejarAgregar}
          disabled={(!variante && usuario !== null) || agregandoItem}
          className="rounded-lg bg-slate-900 px-4 py-2 text-white shadow-sm transition-all hover:bg-slate-700 hover:shadow-md disabled:opacity-50 disabled:shadow-none"
        >
          {agregandoItem ? 'Agregando…' : !usuario ? 'Inicia sesión para comprar' : 'Agregar al carrito'}
        </button>

        <button
          onClick={() => navigate('/carrito')}
          className="text-left text-sm font-medium text-slate-700 underline-offset-2 hover:underline"
        >
          Ver carrito
        </button>
      </div>
    </div>
  )
}
