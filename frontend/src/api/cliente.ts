import { limpiarSesion, obtenerToken } from '../estado/token'
import type { ErrorResponse } from './tipos'

/**
 * URL base de la API del backend. Se toma de la variable de entorno
 * VITE_API_URL (Vite solo expone al frontend las variables que empiezan
 * con "VITE_", por seguridad: así ninguna variable secreta del backend
 * termina accidentalmente en el bundle que descarga el navegador).
 */
const URL_BASE = import.meta.env.VITE_API_URL ?? 'http://localhost:8080'

/**
 * ErrorAPI envuelve un error de respuesta de la API conservando su
 * código HTTP — así una pantalla puede, por ejemplo, mostrar un mensaje
 * distinto para un 404 ("no encontrado") que para un 409 ("conflicto"),
 * en vez de tratar todos los errores igual.
 */
export class ErrorAPI extends Error {
  status: number

  constructor(status: number, mensaje: string) {
    super(mensaje)
    this.status = status
    this.name = 'ErrorAPI'
  }
}

/**
 * peticion es la única función que de verdad llama a fetch en todo el
 * frontend. Todo lo demás en api/ pasa por aquí — así la inyección del
 * token de sesión, el manejo de errores, y la URL base se resuelven en un
 * solo lugar en vez de repetirse en cada llamada.
 */
async function peticion<T>(ruta: string, opciones: RequestInit = {}): Promise<T> {
  const headers = new Headers(opciones.headers)
  if (opciones.body) {
    headers.set('Content-Type', 'application/json')
  }

  // Si hay una sesión iniciada, se manda el token en TODAS las
  // peticiones. Las rutas públicas simplemente lo ignoran (o lo usan
  // opcionalmente, ver middleware.AutenticacionOpcional en el backend);
  // las rutas de administración lo exigen.
  const token = obtenerToken()
  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }

  const respuesta = await fetch(`${URL_BASE}${ruta}`, { ...opciones, headers })

  // 204 No Content (ej. DELETE exitoso) no tiene cuerpo que leer.
  if (respuesta.status === 204) {
    return undefined as T
  }

  const cuerpo = await respuesta.json().catch(() => null)

  if (!respuesta.ok) {
    const mensaje = (cuerpo as ErrorResponse | null)?.error ?? `la API respondió ${respuesta.status}`

    // Un 401 en una petición que SÍ mandaba token (a diferencia de, por
    // ejemplo, un intento de login con la contraseña equivocada, que
    // también da 401 pero sin token de por medio) significa que la
    // sesión guardada ya no sirve — expiró (dura 24h, ver
    // backend/cmd/api/main.go) o el backend cambió de JWT_SECRET. Sin
    // esto, la app seguía mostrando "sesión iniciada" en el header
    // mientras cada petición autenticada fallaba en silencio. Se limpia
    // la sesión y se manda a login con una recarga completa — así
    // AuthProvider vuelve a arrancar limpio, en vez de tener que
    // sincronizar su estado desde fuera de React.
    if (respuesta.status === 401 && token && window.location.pathname !== '/iniciar-sesion') {
      limpiarSesion()
      window.location.href = '/iniciar-sesion'
    }

    throw new ErrorAPI(respuesta.status, mensaje)
  }

  return cuerpo as T
}

export const api = {
  get: <T>(ruta: string): Promise<T> => peticion<T>(ruta),

  post: <T>(ruta: string, cuerpo?: unknown): Promise<T> =>
    peticion<T>(ruta, { method: 'POST', body: cuerpo !== undefined ? JSON.stringify(cuerpo) : undefined }),

  put: <T>(ruta: string, cuerpo?: unknown): Promise<T> =>
    peticion<T>(ruta, { method: 'PUT', body: cuerpo !== undefined ? JSON.stringify(cuerpo) : undefined }),

  delete: <T>(ruta: string): Promise<T> => peticion<T>(ruta, { method: 'DELETE' }),
}

/**
 * Comprueba que el backend está vivo, llamando a GET /salud.
 * Se usó para verificar en la Fase 1 que frontend y backend ya se hablan.
 */
export async function consultarSalud(): Promise<{ estado: string }> {
  return api.get('/salud')
}
