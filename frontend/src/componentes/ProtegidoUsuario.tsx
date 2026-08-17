import { Navigate, Outlet } from 'react-router-dom'
import { useAuth } from '../estado/AuthContext'

/**
 * Protege /carrito y /checkout en el FRONTEND: sin sesión iniciada,
 * redirige a login en vez de mostrar la página. Comprar como invitado
 * (sin cuenta) era la decisión original de la Fase 0, pero se revirtió a
 * pedido explícito — ver docs/CONTEXTO.md.
 *
 * Al igual que ProtegidoAdmin, esto es solo experiencia de usuario: la
 * protección real está en el backend (middleware.Autenticacion sobre
 * /api/carrito* y /api/checkout, ver composicion.ConstruirRouter), que
 * rechaza la petición con 401 aunque alguien se salte esta pantalla
 * escribiendo la URL a mano o llamando a la API directamente.
 */
export function ProtegidoUsuario() {
  const { usuario } = useAuth()

  if (!usuario) {
    return <Navigate to="/iniciar-sesion" replace />
  }

  return <Outlet />
}
