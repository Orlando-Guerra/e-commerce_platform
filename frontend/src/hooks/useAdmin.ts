import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import * as adminAPI from '../api/admin'
import type { CategoriaRequest, EstadoPedido, FiltroPedidos, ProductoRequest } from '../api/tipos'

/**
 * Cada mutación de administración invalida las consultas de catálogo al
 * terminar, para que el listado público (y el propio panel) reflejen el
 * cambio en la siguiente lectura, sin tener que recargar la página a
 * mano ni mantener dos copias de los datos sincronizadas manualmente.
 */
function useInvalidarCatalogo() {
  const queryClient = useQueryClient()
  return () => {
    queryClient.invalidateQueries({ queryKey: ['productos'] })
    queryClient.invalidateQueries({ queryKey: ['categorias'] })
  }
}

export function useCrearProducto() {
  const invalidar = useInvalidarCatalogo()
  return useMutation({
    mutationFn: (datos: ProductoRequest) => adminAPI.crearProducto(datos),
    onSuccess: invalidar,
  })
}

export function useActualizarProducto() {
  const invalidar = useInvalidarCatalogo()
  return useMutation({
    mutationFn: ({ id, datos }: { id: string; datos: ProductoRequest }) => adminAPI.actualizarProducto(id, datos),
    onSuccess: invalidar,
  })
}

export function useEliminarProducto() {
  const invalidar = useInvalidarCatalogo()
  return useMutation({
    mutationFn: (id: string) => adminAPI.eliminarProducto(id),
    onSuccess: invalidar,
  })
}

export function useCrearCategoria() {
  const invalidar = useInvalidarCatalogo()
  return useMutation({
    mutationFn: (datos: CategoriaRequest) => adminAPI.crearCategoria(datos),
    onSuccess: invalidar,
  })
}

export function useActualizarCategoria() {
  const invalidar = useInvalidarCatalogo()
  return useMutation({
    mutationFn: ({ id, datos }: { id: string; datos: CategoriaRequest }) => adminAPI.actualizarCategoria(id, datos),
    onSuccess: invalidar,
  })
}

export function useEliminarCategoria() {
  const invalidar = useInvalidarCatalogo()
  return useMutation({
    mutationFn: (id: string) => adminAPI.eliminarCategoria(id),
    onSuccess: invalidar,
  })
}

export function useAdminPedidos(filtro: FiltroPedidos) {
  return useQuery({
    queryKey: ['admin-pedidos', filtro],
    queryFn: () => adminAPI.listarPedidos(filtro),
    placeholderData: (anterior) => anterior,
  })
}

export function useCambiarEstadoPedido() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, estado }: { id: string; estado: EstadoPedido }) => adminAPI.cambiarEstadoPedido(id, estado),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-pedidos'] })
    },
  })
}
