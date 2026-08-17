import { useInfiniteQuery, useQueries, useQuery } from '@tanstack/react-query'
import { listarCategorias, listarProductos, obtenerProducto, obtenerVarianteDetalle } from '../api/catalogo'
import type { FiltroProductos } from '../api/tipos'

/**
 * useProductos pide el catálogo con "cargar más" (scroll por páginas
 * acumuladas), usando useInfiniteQuery — la versión de TanStack Query
 * pensada exactamente para paginación por cursor: cada página recuerda el
 * cursor que la trajo, y pedir "la siguiente" es tan simple como pasarle
 * el `cursor_siguiente` de la última página cargada.
 *
 * queryKey incluye el filtro completo (no solo "productos"): así, cambiar
 * de categoría o escribir en la búsqueda cuenta como una consulta
 * DISTINTA para TanStack Query, que empieza una paginación nueva en vez
 * de mezclar resultados de filtros diferentes.
 */
export function useProductos(filtro: Omit<FiltroProductos, 'cursor'>) {
  return useInfiniteQuery({
    queryKey: ['productos', filtro],
    queryFn: ({ pageParam }) => listarProductos({ ...filtro, cursor: pageParam }),
    initialPageParam: '' as string,
    getNextPageParam: (ultimaPagina) => (ultimaPagina.cursor_siguiente ? ultimaPagina.cursor_siguiente : undefined),
  })
}

export function useProducto(id: string | undefined) {
  return useQuery({
    queryKey: ['producto', id],
    queryFn: () => obtenerProducto(id as string),
    enabled: id !== undefined,
  })
}

/**
 * useVariantesDetalle pide el detalle (nombre, imagen, precio actual) de
 * varias variantes a la vez — una consulta por ID, todas en paralelo,
 * vía useQueries (la versión de TanStack Query para un número dinámico de
 * consultas, ej. "una por línea del carrito"). Se usa en la página del
 * carrito, que solo conoce IDs de variante y cantidades.
 */
export function useVariantesDetalle(ids: string[]) {
  return useQueries({
    queries: ids.map((id) => ({
      queryKey: ['variante-detalle', id],
      queryFn: () => obtenerVarianteDetalle(id),
    })),
  })
}

export function useCategorias() {
  return useQuery({
    queryKey: ['categorias'],
    queryFn: listarCategorias,
    staleTime: 5 * 60 * 1000, // las categorías cambian poco: 5 min sin re-pedirlas
  })
}
