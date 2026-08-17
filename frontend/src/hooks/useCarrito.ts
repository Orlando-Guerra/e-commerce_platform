import { useEffect } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import * as carritoAPI from '../api/carrito'
import { ErrorAPI } from '../api/cliente'
import { useAuth } from '../estado/AuthContext'
import { useCarritoIdContext } from '../estado/CarritoIdContext'

/**
 * useCarrito es el ÚNICO lugar del frontend que sabe cómo se persiste el
 * carrito: localStorage guarda solo su ID (ver estado/carritoId.ts, a
 * través de CarritoIdContext, que lo comparte entre toda la app), y
 * TanStack Query trae y mantiene sincronizado su CONTENIDO real desde el
 * servidor. Cualquier componente que llame a este hook ve siempre el
 * mismo carrito, actualizado — es lo que reemplaza a un store global tipo
 * Redux/Zustand para este caso: la caché de TanStack Query, indexada por
 * `['carrito', carritoId]`, ya cumple ese rol.
 *
 * Desde que el carrito exige sesión iniciada (comprar como invitado ya no
 * está permitido, ver docs/CONTEXTO.md), este hook no intenta crear ni
 * leer ningún carrito mientras no haya un usuario autenticado — antes lo
 * hacía siempre, apenas se montaba <Layout>, y ahora esa llamada
 * simplemente fallaría con 401 para cualquier visitante sin cuenta.
 */
export function useCarrito() {
  const { usuario } = useAuth()
  const autenticado = usuario !== null
  const queryClient = useQueryClient()
  const { carritoId, establecerCarritoId, limpiarCarritoId } = useCarritoIdContext()

  const crearCarrito = useMutation({
    mutationFn: carritoAPI.crearCarrito,
    onSuccess: (carrito) => {
      establecerCarritoId(carrito.id)
      queryClient.setQueryData(['carrito', carrito.id], carrito)
    },
  })

  // Si hay sesión iniciada y no hay un carrito guardado (primera visita
  // logueado, o localStorage se limpió), se crea uno nuevo vacío
  // automáticamente. Sin sesión, no se intenta nada — ver el comentario
  // de arriba.
  useEffect(() => {
    if (autenticado && !carritoId && crearCarrito.isIdle) {
      crearCarrito.mutate()
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [autenticado, carritoId])

  const consulta = useQuery({
    queryKey: ['carrito', carritoId],
    queryFn: () => carritoAPI.obtenerCarrito(carritoId as string),
    enabled: autenticado && carritoId !== null,
  })

  // Si el ID guardado ya no existe en el servidor (404) — por ejemplo,
  // datos de desarrollo reiniciados — se descarta y se crea un carrito
  // nuevo, en vez de dejar la app atascada mostrando un error.
  useEffect(() => {
    if (consulta.error instanceof ErrorAPI && consulta.error.status === 404) {
      limpiarCarritoId()
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [consulta.error])

  function actualizarCache(carrito: Awaited<ReturnType<typeof carritoAPI.obtenerCarrito>>) {
    queryClient.setQueryData(['carrito', carritoId], carrito)
  }

  const agregarItem = useMutation({
    mutationFn: ({ varianteId, cantidad }: { varianteId: string; cantidad: number }) =>
      carritoAPI.agregarItem(carritoId as string, varianteId, cantidad),
    onSuccess: actualizarCache,
  })

  const actualizarCantidad = useMutation({
    mutationFn: ({ varianteId, cantidad }: { varianteId: string; cantidad: number }) =>
      carritoAPI.actualizarCantidad(carritoId as string, varianteId, cantidad),
    onSuccess: actualizarCache,
  })

  const quitarItem = useMutation({
    mutationFn: (varianteId: string) => carritoAPI.quitarItem(carritoId as string, varianteId),
    onSuccess: actualizarCache,
  })

  return {
    carritoId,
    carrito: consulta.data,
    cargando: autenticado && (consulta.isLoading || crearCarrito.isPending),
    error: consulta.error,
    agregarItem: agregarItem.mutateAsync,
    agregandoItem: agregarItem.isPending,
    actualizarCantidad: actualizarCantidad.mutateAsync,
    quitarItem: quitarItem.mutateAsync,
  }
}
