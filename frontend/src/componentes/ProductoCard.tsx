import { Link } from 'react-router-dom'
import type { ProductoResponse } from '../api/tipos'
import { formatearPrecio } from '../estado/dinero'

/**
 * Muestra el precio "desde" (el de la variante más barata) y el stock
 * total sumado de todas las variantes — un resumen rápido para la
 * cuadrícula del catálogo. El detalle completo (por variante) vive en la
 * página de detalle, no aquí.
 */
export function ProductoCard({ producto }: { producto: ProductoResponse }) {
  const precios = producto.variantes.map((v) => v.precio_centavos)
  const precioDesde = precios.length > 0 ? Math.min(...precios) : 0
  const stockTotal = producto.variantes.reduce((suma, v) => suma + v.stock_disponible, 0)

  return (
    <Link
      to={`/productos/${producto.id}`}
      className="group flex flex-col overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm transition-all duration-200 hover:-translate-y-1 hover:border-slate-400 hover:shadow-lg"
    >
      <div className="aspect-square overflow-hidden bg-slate-100">
        {producto.imagen_url ? (
          <img
            src={producto.imagen_url}
            alt={producto.nombre}
            className="h-full w-full object-cover transition duration-300 group-hover:scale-105"
            loading="lazy"
          />
        ) : (
          <div className="flex h-full items-center justify-center text-slate-400">Sin imagen</div>
        )}
      </div>
      <div className="flex flex-1 flex-col gap-1 p-3">
        <h3 className="line-clamp-2 text-sm font-medium text-slate-800">{producto.nombre}</h3>
        <p className="text-sm font-bold text-slate-900">
          {producto.variantes.length > 0 ? `Desde ${formatearPrecio(precioDesde)}` : 'Sin variantes'}
        </p>
        <p className="text-xs text-slate-500">{stockTotal > 0 ? `${stockTotal} en stock` : 'Agotado'}</p>
      </div>
    </Link>
  )
}
