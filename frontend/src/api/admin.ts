import { api } from './cliente'
import type {
  CategoriaRequest,
  CategoriaResponse,
  EstadoPedido,
  FiltroPedidos,
  PaginaPedidosResponse,
  PedidoResponse,
  ProductoRequest,
  ProductoResponse,
} from './tipos'

export function crearProducto(datos: ProductoRequest): Promise<ProductoResponse> {
  return api.post('/api/admin/productos', datos)
}

export function actualizarProducto(id: string, datos: ProductoRequest): Promise<ProductoResponse> {
  return api.put(`/api/admin/productos/${id}`, datos)
}

export function eliminarProducto(id: string): Promise<void> {
  return api.delete(`/api/admin/productos/${id}`)
}

export function crearCategoria(datos: CategoriaRequest): Promise<CategoriaResponse> {
  return api.post('/api/admin/categorias', datos)
}

export function actualizarCategoria(id: string, datos: CategoriaRequest): Promise<CategoriaResponse> {
  return api.put(`/api/admin/categorias/${id}`, datos)
}

export function eliminarCategoria(id: string): Promise<void> {
  return api.delete(`/api/admin/categorias/${id}`)
}

export function listarPedidos(filtro: FiltroPedidos = {}): Promise<PaginaPedidosResponse> {
  const params = new URLSearchParams()
  if (filtro.estado) params.set('estado', filtro.estado)
  if (filtro.desde) params.set('desde', filtro.desde)
  if (filtro.hasta) params.set('hasta', filtro.hasta)
  if (filtro.cursor) params.set('cursor', filtro.cursor)
  if (filtro.limite) params.set('limite', String(filtro.limite))

  const qs = params.toString()
  return api.get(`/api/admin/pedidos${qs ? `?${qs}` : ''}`)
}

export function cambiarEstadoPedido(id: string, estado: EstadoPedido): Promise<PedidoResponse> {
  return api.put(`/api/admin/pedidos/${id}/estado`, { estado })
}
