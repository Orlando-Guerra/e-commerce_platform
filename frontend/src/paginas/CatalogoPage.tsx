import { useState } from 'react'
import { Cargando } from '../componentes/Cargando'
import { MensajeError } from '../componentes/MensajeError'
import { ProductoCard } from '../componentes/ProductoCard'
import { useCategorias, useProductos } from '../hooks/useCatalogo'

/**
 * Página del catálogo: filtros (categoría, precio, búsqueda) + cuadrícula
 * de productos + "cargar más". Todo el estado de los filtros es local a
 * esta página (useState) porque no hace falta compartirlo con ningún
 * otro componente — el propio queryKey de useProductos ya reacciona a
 * cada cambio de filtro pidiendo los datos correctos.
 */
export function CatalogoPage() {
  const [categoriaId, setCategoriaId] = useState('')
  const [busqueda, setBusqueda] = useState('')
  const [precioMin, setPrecioMin] = useState('')
  const [precioMax, setPrecioMax] = useState('')

  const { data: categorias } = useCategorias()
  const filtro = {
    categoriaId: categoriaId || undefined,
    busqueda: busqueda || undefined,
    precioMin: precioMin ? Math.round(Number(precioMin) * 100) : undefined,
    precioMax: precioMax ? Math.round(Number(precioMax) * 100) : undefined,
  }
  const { data, isLoading, isError, error, fetchNextPage, hasNextPage, isFetchingNextPage } = useProductos(filtro)

  const productos = data?.pages.flatMap((pagina) => pagina.productos) ?? []

  return (
    <div className="flex flex-col gap-6">
      <h1 className="text-3xl font-extrabold tracking-tight text-slate-800">Catálogo</h1>

      <div className="flex flex-wrap items-end gap-3 rounded-2xl border border-slate-200 bg-white/70 p-4 shadow-sm">
        <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
          Buscar
          <input
            type="text"
            value={busqueda}
            onChange={(e) => setBusqueda(e.target.value)}
            placeholder="Nombre del producto"
            className="rounded-lg border border-slate-300 px-3 py-1.5 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          />
        </label>

        <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
          Categoría
          <select
            value={categoriaId}
            onChange={(e) => setCategoriaId(e.target.value)}
            className="rounded-lg border border-slate-300 px-3 py-1.5 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          >
            <option value="">Todas</option>
            {categorias?.map((c) => (
              <option key={c.id} value={c.id}>
                {c.nombre}
              </option>
            ))}
          </select>
        </label>

        <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
          Precio mín. (USD)
          <input
            type="number"
            min="0"
            value={precioMin}
            onChange={(e) => setPrecioMin(e.target.value)}
            className="w-28 rounded-lg border border-slate-300 px-3 py-1.5 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          />
        </label>

        <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
          Precio máx. (USD)
          <input
            type="number"
            min="0"
            value={precioMax}
            onChange={(e) => setPrecioMax(e.target.value)}
            className="w-28 rounded-lg border border-slate-300 px-3 py-1.5 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          />
        </label>
      </div>

      {isLoading && <Cargando texto="Cargando catálogo…" />}
      {isError && <MensajeError error={error} />}

      {!isLoading && !isError && productos.length === 0 && (
        <p className="py-12 text-center text-slate-500">No se encontraron productos con estos filtros.</p>
      )}

      <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4">
        {productos.map((producto) => (
          <ProductoCard key={producto.id} producto={producto} />
        ))}
      </div>

      {hasNextPage && (
        <button
          onClick={() => fetchNextPage()}
          disabled={isFetchingNextPage}
          className="mx-auto rounded-full border border-slate-300 px-5 py-2 text-sm font-medium text-slate-700 transition-colors hover:bg-slate-50 disabled:opacity-50"
        >
          {isFetchingNextPage ? 'Cargando…' : 'Cargar más'}
        </button>
      )}
    </div>
  )
}
