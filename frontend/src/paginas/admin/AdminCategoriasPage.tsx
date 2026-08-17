import { type FormEvent, useState } from 'react'
import { Cargando } from '../../componentes/Cargando'
import { MensajeError } from '../../componentes/MensajeError'
import { useCategorias } from '../../hooks/useCatalogo'
import { useActualizarCategoria, useCrearCategoria, useEliminarCategoria } from '../../hooks/useAdmin'
import type { CategoriaResponse } from '../../api/tipos'

const FORM_VACIO = { nombre: '', slug: '', descripcion: '' }

export function AdminCategoriasPage() {
  const { data: categorias, isLoading, isError, error } = useCategorias()
  const crear = useCrearCategoria()
  const actualizar = useActualizarCategoria()
  const eliminar = useEliminarCategoria()

  const [editando, setEditando] = useState<CategoriaResponse | 'nueva' | null>(null)
  const [form, setForm] = useState(FORM_VACIO)
  const [errorForm, setErrorForm] = useState<unknown>(null)

  function empezarEdicion(categoria: CategoriaResponse | 'nueva') {
    setEditando(categoria)
    setForm(categoria === 'nueva' ? FORM_VACIO : { nombre: categoria.nombre, slug: categoria.slug, descripcion: categoria.descripcion })
    setErrorForm(null)
  }

  async function manejarSubmit(e: FormEvent) {
    e.preventDefault()
    setErrorForm(null)
    try {
      if (editando === 'nueva') {
        await crear.mutateAsync(form)
      } else if (editando) {
        await actualizar.mutateAsync({ id: editando.id, datos: form })
      }
      setEditando(null)
    } catch (err) {
      setErrorForm(err)
    }
  }

  async function manejarEliminar(id: string) {
    if (!confirm('¿Eliminar esta categoría? Solo se puede si no tiene productos.')) return
    try {
      await eliminar.mutateAsync(id)
    } catch (err) {
      alert(err instanceof Error ? err.message : 'No se pudo eliminar.')
    }
  }

  if (isLoading) return <Cargando texto="Cargando categorías…" />
  if (isError) return <MensajeError error={error} />

  return (
    <div className="flex flex-col gap-4">
      <button
        onClick={() => empezarEdicion('nueva')}
        className="self-start rounded-lg bg-slate-900 px-4 py-2 text-sm text-white shadow-sm transition-all hover:bg-slate-700 hover:shadow-md"
      >
        Nueva categoría
      </button>

      {editando && (
        <form
          onSubmit={manejarSubmit}
          className="flex flex-wrap items-end gap-3 rounded-2xl border border-slate-200 bg-white p-4 shadow-sm"
        >
          <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
            Nombre
            <input
              value={form.nombre}
              onChange={(e) => setForm({ ...form, nombre: e.target.value })}
              required
              className="rounded-lg border border-slate-300 px-3 py-1.5 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
            />
          </label>
          <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
            Slug
            <input
              value={form.slug}
              onChange={(e) => setForm({ ...form, slug: e.target.value })}
              required
              className="rounded-lg border border-slate-300 px-3 py-1.5 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
            />
          </label>
          <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
            Descripción
            <input
              value={form.descripcion}
              onChange={(e) => setForm({ ...form, descripcion: e.target.value })}
              className="rounded-lg border border-slate-300 px-3 py-1.5 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
            />
          </label>
          <button
            type="submit"
            disabled={crear.isPending || actualizar.isPending}
            className="rounded-lg bg-slate-900 px-4 py-1.5 text-sm text-white shadow-sm transition-all hover:bg-slate-700 hover:shadow-md"
          >
            Guardar
          </button>
          <button
            type="button"
            onClick={() => setEditando(null)}
            className="text-sm font-medium text-slate-500 underline-offset-2 hover:underline"
          >
            Cancelar
          </button>
          {errorForm !== null && <MensajeError error={errorForm} />}
        </form>
      )}

      <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
        <table className="w-full text-left text-sm">
          <thead>
            <tr className="border-b border-slate-200 bg-slate-50 text-slate-500">
              <th className="px-4 py-3">Nombre</th>
              <th>Slug</th>
              <th>Descripción</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {categorias?.map((c) => (
              <tr key={c.id} className="border-b border-slate-50 last:border-0">
                <td className="px-4 py-3 font-medium text-slate-800">{c.nombre}</td>
                <td>{c.slug}</td>
                <td>{c.descripcion}</td>
                <td className="flex gap-3 px-4 py-3">
                  <button
                    onClick={() => empezarEdicion(c)}
                    className="font-medium text-slate-700 underline-offset-2 hover:underline"
                  >
                    Editar
                  </button>
                  <button
                    onClick={() => manejarEliminar(c.id)}
                    className="font-medium text-red-600 underline-offset-2 hover:underline"
                  >
                    Eliminar
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  )
}
