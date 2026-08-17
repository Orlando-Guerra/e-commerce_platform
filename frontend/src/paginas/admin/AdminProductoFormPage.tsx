import { type FormEvent, useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { Cargando } from '../../componentes/Cargando'
import { MensajeError } from '../../componentes/MensajeError'
import { useActualizarProducto, useCrearProducto } from '../../hooks/useAdmin'
import { useCategorias, useProducto } from '../../hooks/useCatalogo'

interface FilaVariante {
  id: string // vacío = variante nueva
  sku: string
  talla: string
  color: string
  precio: string // en dólares, como texto — se convierte a centavos al enviar
}

const FILA_VACIA: FilaVariante = { id: '', sku: '', talla: '', color: '', precio: '' }

export function AdminProductoFormPage() {
  const { id } = useParams<{ id: string }>()
  const esEdicion = id !== undefined && id !== 'nuevo'
  const navigate = useNavigate()

  const { data: producto, isLoading } = useProducto(esEdicion ? id : undefined)
  const { data: categorias } = useCategorias()
  const crear = useCrearProducto()
  const actualizar = useActualizarProducto()

  const [categoriaId, setCategoriaId] = useState('')
  const [nombre, setNombre] = useState('')
  const [descripcion, setDescripcion] = useState('')
  const [imagenUrl, setImagenUrl] = useState('')
  const [variantes, setVariantes] = useState<FilaVariante[]>([FILA_VACIA])
  const [error, setError] = useState<unknown>(null)

  // Cuando llegan los datos del producto a editar, se rellena el
  // formulario. Con un producto nuevo, el formulario ya nace vacío.
  useEffect(() => {
    if (producto) {
      setCategoriaId(producto.categoria_id)
      setNombre(producto.nombre)
      setDescripcion(producto.descripcion)
      setImagenUrl(producto.imagen_url)
      setVariantes(
        producto.variantes.map((v) => ({
          id: v.id,
          sku: v.sku,
          talla: v.talla,
          color: v.color,
          precio: (v.precio_centavos / 100).toFixed(2),
        })),
      )
    }
  }, [producto])

  function actualizarFila(i: number, cambios: Partial<FilaVariante>) {
    setVariantes(variantes.map((v, idx) => (idx === i ? { ...v, ...cambios } : v)))
  }

  async function manejarSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)

    const datos = {
      categoria_id: categoriaId,
      nombre,
      descripcion,
      imagen_url: imagenUrl,
      variantes: variantes
        .filter((v) => v.sku.trim() !== '')
        .map((v) => ({
          id: v.id,
          sku: v.sku,
          talla: v.talla,
          color: v.color,
          precio_centavos: Math.round(Number(v.precio) * 100),
        })),
    }

    try {
      if (esEdicion && id) {
        await actualizar.mutateAsync({ id, datos })
      } else {
        await crear.mutateAsync(datos)
      }
      navigate('/admin/productos')
    } catch (err) {
      setError(err)
    }
  }

  if (esEdicion && isLoading) return <Cargando texto="Cargando producto…" />

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-4 rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
      <h2 className="text-xl font-bold tracking-tight text-slate-800">{esEdicion ? 'Editar producto' : 'Nuevo producto'}</h2>

      <form onSubmit={manejarSubmit} className="flex flex-col gap-4">
        <label className="flex flex-col gap-1 text-sm">
          Categoría
          <select
            value={categoriaId}
            onChange={(e) => setCategoriaId(e.target.value)}
            required
            className="rounded-lg border border-slate-300 px-3 py-2 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          >
            <option value="">Elige una categoría</option>
            {categorias?.map((c) => (
              <option key={c.id} value={c.id}>
                {c.nombre}
              </option>
            ))}
          </select>
        </label>

        <label className="flex flex-col gap-1 text-sm">
          Nombre
          <input
            value={nombre}
            onChange={(e) => setNombre(e.target.value)}
            required
            className="rounded-lg border border-slate-300 px-3 py-2 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          />
        </label>

        <label className="flex flex-col gap-1 text-sm">
          Descripción
          <textarea
            value={descripcion}
            onChange={(e) => setDescripcion(e.target.value)}
            rows={3}
            className="rounded-lg border border-slate-300 px-3 py-2 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          />
        </label>

        <label className="flex flex-col gap-1 text-sm">
          URL de imagen
          <input
            value={imagenUrl}
            onChange={(e) => setImagenUrl(e.target.value)}
            className="rounded-lg border border-slate-300 px-3 py-2 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          />
        </label>

        <div className="flex flex-col gap-2">
          <div className="flex items-center justify-between">
            <h3 className="text-sm font-semibold text-slate-700">Variantes</h3>
            <button
              type="button"
              onClick={() => setVariantes([...variantes, FILA_VACIA])}
              className="text-sm font-medium text-slate-700 underline-offset-2 hover:underline"
            >
              + Agregar variante
            </button>
          </div>

          {variantes.map((v, i) => (
            <div key={i} className="flex flex-wrap items-end gap-2 rounded-xl border border-slate-200 bg-slate-50 p-2">
              <label className="flex flex-col gap-1 text-xs">
                SKU
                <input
                  value={v.sku}
                  onChange={(e) => actualizarFila(i, { sku: e.target.value })}
                  className="w-32 rounded-md border border-slate-300 px-2 py-1 text-sm outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
                />
              </label>
              <label className="flex flex-col gap-1 text-xs">
                Talla
                <input
                  value={v.talla}
                  onChange={(e) => actualizarFila(i, { talla: e.target.value })}
                  className="w-20 rounded-md border border-slate-300 px-2 py-1 text-sm outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
                />
              </label>
              <label className="flex flex-col gap-1 text-xs">
                Color
                <input
                  value={v.color}
                  onChange={(e) => actualizarFila(i, { color: e.target.value })}
                  className="w-24 rounded-md border border-slate-300 px-2 py-1 text-sm outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
                />
              </label>
              <label className="flex flex-col gap-1 text-xs">
                Precio (USD)
                <input
                  type="number"
                  min="0"
                  step="0.01"
                  value={v.precio}
                  onChange={(e) => actualizarFila(i, { precio: e.target.value })}
                  className="w-24 rounded-md border border-slate-300 px-2 py-1 text-sm outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
                />
              </label>
              <button
                type="button"
                onClick={() => setVariantes(variantes.filter((_, idx) => idx !== i))}
                className="text-sm font-medium text-red-600 underline-offset-2 hover:underline"
              >
                Quitar
              </button>
            </div>
          ))}
          <p className="text-xs text-slate-500">
            Quitar una variante que ya existía la elimina de verdad al guardar. Dejar el SKU vacío también la
            descarta.
          </p>
        </div>

        {error !== null && <MensajeError error={error} />}

        <button
          type="submit"
          disabled={crear.isPending || actualizar.isPending}
          className="rounded-lg bg-slate-900 px-4 py-2 text-white shadow-sm transition-all hover:bg-slate-700 hover:shadow-md disabled:opacity-50 disabled:shadow-none"
        >
          Guardar
        </button>
      </form>
    </div>
  )
}
