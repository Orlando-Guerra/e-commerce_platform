import { useMutation, useQuery } from '@tanstack/react-query'
import { buscarPedidoInvitado, iniciarCheckout, misPedidos, obtenerPedido } from '../api/checkout'
import type { IniciarCheckoutRequest } from '../api/tipos'

export function useIniciarCheckout() {
  return useMutation({
    mutationFn: (datos: IniciarCheckoutRequest) => iniciarCheckout(datos),
  })
}

/**
 * usePedido consulta el ESTADO REAL del pedido al backend — nunca asume
 * que el pago funcionó solo porque Stripe redirigió de vuelta a la
 * tienda (ver docs/PAGOS.md, regla 2). refetchInterval sondea cada 3
 * segundos mientras el pedido siga "pendiente": el webhook de Stripe
 * (Fase 6) puede tardar unos segundos en llegar y procesarse después de
 * que el navegador ya volvió a esta página, así que la pantalla de
 * confirmación se actualiza sola en cuanto el backend confirma el pago,
 * sin que el cliente tenga que refrescar a mano.
 */
export function usePedido(id: string | undefined) {
  return useQuery({
    queryKey: ['pedido', id],
    queryFn: () => obtenerPedido(id as string),
    enabled: id !== undefined,
    refetchInterval: (query) => (query.state.data?.estado === 'pendiente' ? 3000 : false),
  })
}

export function useBuscarPedidoInvitado() {
  return useMutation({
    mutationFn: ({ numero, email }: { numero: string; email: string }) => buscarPedidoInvitado(numero, email),
  })
}

/** "Mis pedidos": los del usuario autenticado, más recientes primero (ver postgres/pedidos.go). */
export function useMisPedidos() {
  return useQuery({
    queryKey: ['mis-pedidos'],
    queryFn: misPedidos,
  })
}
