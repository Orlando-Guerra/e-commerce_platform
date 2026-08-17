import { api } from './cliente'
import type { IniciarCheckoutRequest, IniciarCheckoutResponse, PaginaPedidosResponse, PedidoResponse } from './tipos'

export function iniciarCheckout(datos: IniciarCheckoutRequest): Promise<IniciarCheckoutResponse> {
  return api.post('/api/checkout', datos)
}

/** Los pedidos de la cuenta autenticada — quién eres sale del token, nunca de un parámetro. */
export function misPedidos(): Promise<PaginaPedidosResponse> {
  return api.get('/api/mis-pedidos')
}

export function obtenerPedido(id: string): Promise<PedidoResponse> {
  return api.get(`/api/pedidos/${id}`)
}

export function buscarPedidoInvitado(numero: string, email: string): Promise<PedidoResponse> {
  const params = new URLSearchParams({ numero, email })
  return api.get(`/api/pedidos/buscar?${params.toString()}`)
}
