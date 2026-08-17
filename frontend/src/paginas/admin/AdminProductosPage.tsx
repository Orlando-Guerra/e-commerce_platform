import { Link } from 'react-router-dom'
import { Cargando } from '../../componentes/Cargando'
import { MensajeError } from '../../componentes/MensajeError'
import { formatearPrecio } from '../../estado/dinero'
import { useEliminarProducto } from '../../hooks/useAdmin'
import { useProductos } from '../../hooks/useCatalogo'

export function AdminProductosPage() {
  const { data, isLoading, isError, error, fetchNextPage, hasNextPage, isFetchingNextPage } = useProductos({
    limite: 20,
  })
  const eliminar = useEliminarProducto()
  const productos = data?.pages.flatMap((p) => p.productos) ?? []

  async function manejarEliminar(id: string) {
    if (!confirm('¿Eliminar este producto y todas sus variantes?')) return
    await eliminar.mutateAsync(id)
  }

  if (isLoading) return <Cargando texto="Cargando productos…" />
  if (isError) return <MensajeError error={error} />

  return (
    <div className="flex flex-col gap-4">
      <Link
        to="/admin/productos/nuevo"
        className="self-start rounded-lg bg-slate-900 px-4 py-2 text-sm text-white shadow-sm transition-all hover:bg-slate-700 hover:shadow-md"
      >
        Nuevo producto
      </Link>

      <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
        <table className="w-full text-left text-sm">
          <thead>
            <tr className="border-b border-slate-200 bg-slate-50 text-slate-500">
              <th className="px-4 py-3">Nombre</th>
              <th>Variantes</th>
              <th>Precio desde</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {productos.map((p) => {
              const precios = p.variantes.map((v) => v.precio_centavos)
              return (
                <tr key={p.id} className="border-b border-slate-50 last:border-0">
                  <td className="px-4 py-3 font-medium text-slate-800">{p.nombre}</td>
                  <td>{p.variantes.length}</td>
                  <td className="font-semibold text-slate-900">
                    {precios.length > 0 ? formatearPrecio(Math.min(...precios)) : '—'}
                  </td>
                  <td className="flex gap-3 px-4 py-3">
                    <Link
                      to={`/admin/productos/${p.id}`}
                      className="font-medium text-slate-700 underline-offset-2 hover:underline"
                    >
                      Editar
                    </Link>
                    <button
                      onClick={() => manejarEliminar(p.id)}
                      className="font-medium text-red-600 underline-offset-2 hover:underline"
                    >
                      Eliminar
                    </button>
                  </td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>

      {hasNextPage && (
        <button
          onClick={() => fetchNextPage()}
          disabled={isFetchingNextPage}
          className="mx-auto rounded-full border border-slate-300 px-5 py-2 text-sm font-medium text-slate-700 transition-colors hover:bg-slate-50"
        >
          {isFetchingNextPage ? 'Cargando…' : 'Cargar más'}
        </button>
      )}
    </div>
  )
}
