import { api } from './cliente'
import type { CarritoResponse } from './tipos'

export function crearCarrito(): Promise<CarritoResponse> {
  return api.post('/api/carrito')
}

export function obtenerCarrito(id: string): Promise<CarritoResponse> {
  return api.get(`/api/carrito/${id}`)
}

export function agregarItem(carritoId: string, varianteId: string, cantidad: number): Promise<CarritoResponse> {
  return api.post(`/api/carrito/${carritoId}/items`, { variante_id: varianteId, cantidad })
}

export function actualizarCantidad(carritoId: string, varianteId: string, cantidad: number): Promise<CarritoResponse> {
  return api.put(`/api/carrito/${carritoId}/items/${varianteId}`, { cantidad })
}

export function quitarItem(carritoId: string, varianteId: string): Promise<CarritoResponse> {
  return api.delete(`/api/carrito/${carritoId}/items/${varianteId}`)
}
