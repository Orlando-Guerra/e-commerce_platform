import { api } from './cliente'
import type {
  CategoriaResponse,
  FiltroProductos,
  PaginaProductosResponse,
  ProductoResponse,
  VarianteDetalleResponse,
} from './tipos'

export function listarProductos(filtro: FiltroProductos = {}): Promise<PaginaProductosResponse> {
  const params = new URLSearchParams()
  if (filtro.categoriaId) params.set('categoria_id', filtro.categoriaId)
  if (filtro.precioMin != null) params.set('precio_min', String(filtro.precioMin))
  if (filtro.precioMax != null) params.set('precio_max', String(filtro.precioMax))
  if (filtro.busqueda) params.set('q', filtro.busqueda)
  if (filtro.cursor) params.set('cursor', filtro.cursor)
  if (filtro.limite) params.set('limite', String(filtro.limite))

  const qs = params.toString()
  return api.get(`/api/productos${qs ? `?${qs}` : ''}`)
}

export function obtenerProducto(id: string): Promise<ProductoResponse> {
  return api.get(`/api/productos/${id}`)
}

export function listarCategorias(): Promise<CategoriaResponse[]> {
  return api.get('/api/categorias')
}

export function obtenerVarianteDetalle(id: string): Promise<VarianteDetalleResponse> {
  return api.get(`/api/variantes/${id}`)
}
