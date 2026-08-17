import { ErrorAPI } from '../api/cliente'

/**
 * Muestra el mensaje de un error de forma consistente. Si es un
 * ErrorAPI (vino de una respuesta real del backend), muestra el mensaje
 * en español que el backend ya preparó para el usuario (ver
 * handlers.manejarError en el backend); si es cualquier otro tipo de
 * error (ej. sin conexión), muestra un mensaje genérico.
 */
export function MensajeError({ error }: { error: unknown }) {
  const mensaje = error instanceof ErrorAPI ? error.message : 'Ocurrió un error inesperado. Intenta de nuevo.'
  return (
    <div className="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{mensaje}</div>
  )
}
