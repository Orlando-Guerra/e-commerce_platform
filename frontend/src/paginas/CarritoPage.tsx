import { Link, useNavigate } from 'react-router-dom'
import { Cargando } from '../componentes/Cargando'
import { MensajeError } from '../componentes/MensajeError'
import { formatearPrecio } from '../estado/dinero'
import { useCarrito } from '../hooks/useCarrito'
import { useVariantesDetalle } from '../hooks/useCatalogo'

export function CarritoPage() {
  const navigate = useNavigate()
  const { carrito, cargando, error, actualizarCantidad, quitarItem } = useCarrito()
  const ids = carrito?.items.map((item) => item.variante_id) ?? []
  const detalles = useVariantesDetalle(ids)

  if (cargando) return <Cargando texto="Cargando carrito…" />
  if (error) return <MensajeError error={error} />
  if (!carrito || carrito.items.length === 0) {
    return (
      <div className="flex flex-col items-center gap-4 py-16">
        <p className="text-slate-500">Tu carrito está vacío.</p>
        <Link
          to="/"
          className="rounded-lg bg-slate-900 px-4 py-2 text-white shadow-sm transition-all hover:bg-slate-700 hover:shadow-md"
        >
          Ir al catálogo
        </Link>
      </div>
    )
  }

  const cargandoDetalles = detalles.some((d) => d.isLoading)
  const total = detalles.reduce((suma, d, i) => {
    const cantidad = carrito.items[i]?.cantidad ?? 0
    return suma + (d.data?.precio_centavos ?? 0) * cantidad
  }, 0)

  return (
    <div className="flex flex-col gap-6">
      <h1 className="text-3xl font-extrabold tracking-tight text-slate-800">Tu carrito</h1>

      {cargandoDetalles ? (
        <Cargando texto="Cargando productos…" />
      ) : (
        <div className="flex flex-col divide-y divide-slate-200 rounded-2xl border border-slate-200 bg-white px-4 shadow-sm">
          {carrito.items.map((item, i) => {
            const detalle = detalles[i]?.data
            if (!detalle) return null
            return (
              <div key={item.variante_id} className="flex items-center gap-4 py-4">
                <div className="h-16 w-16 shrink-0 overflow-hidden rounded-lg bg-slate-50">
                  {detalle.imagen_url && (
                    <img src={detalle.imagen_url} alt={detalle.nombre_producto} className="h-full w-full object-cover" />
                  )}
                </div>
                <div className="flex-1">
                  <p className="font-medium text-slate-800">{detalle.nombre_producto}</p>
                  <p className="text-sm text-slate-500">
                    {[detalle.talla, detalle.color].filter(Boolean).join(' / ')}
                  </p>
                  <p className="text-sm text-slate-500">{formatearPrecio(detalle.precio_centavos)} c/u</p>
                </div>
                <input
                  type="number"
                  min={1}
                  max={detalle.stock_disponible}
                  value={item.cantidad}
                  onChange={(e) =>
                    actualizarCantidad({ varianteId: item.variante_id, cantidad: Math.max(1, Number(e.target.value)) })
                  }
                  className="w-16 rounded-lg border border-slate-300 px-2 py-1 text-center outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
                />
                <p className="w-24 text-right font-semibold text-slate-900">
                  {formatearPrecio(detalle.precio_centavos * item.cantidad)}
                </p>
                <button
                  onClick={() => quitarItem(item.variante_id)}
                  className="text-sm font-medium text-red-600 hover:underline"
                >
                  Quitar
                </button>
              </div>
            )
          })}
        </div>
      )}

      <div className="flex items-center justify-between rounded-2xl border border-slate-200 bg-white/70 px-4 py-4 shadow-sm">
        <p className="text-lg font-bold text-slate-800">
          Total: <span className="text-slate-900">{formatearPrecio(total)}</span>
        </p>
        <button
          onClick={() => navigate('/checkout')}
          disabled={cargandoDetalles}
          className="rounded-lg bg-slate-900 px-6 py-2 text-white shadow-sm transition-all hover:bg-slate-700 hover:shadow-md disabled:opacity-50 disabled:shadow-none"
        >
          Continuar al pago
        </button>
      </div>
    </div>
  )
}
