import { useEffect } from 'react'
import { ErrorAPI } from '../api/cliente'
import { alertaError } from '../estado/alertas'

/**
 * Muestra el mensaje de un error como alerta de SweetAlert2 (en vez del
 * recuadro rojo plano de antes). Si es un ErrorAPI (vino de una respuesta
 * real del backend), muestra el mensaje en español que el backend ya
 * preparó para el usuario (ver handlers.manejarError en el backend); si
 * es cualquier otro tipo de error (ej. sin conexión), muestra un mensaje
 * genérico.
 *
 * Dispara la alerta en un efecto (no al renderizar) para que solo
 * aparezca una vez por error, no en cada repintado del componente que la
 * usa.
 */
export function MensajeError({ error }: { error: unknown }) {
  const mensaje = error instanceof ErrorAPI ? error.message : 'Ocurrió un error inesperado. Intenta de nuevo.'

  useEffect(() => {
    alertaError(mensaje)
  }, [error, mensaje])

  return null
}
