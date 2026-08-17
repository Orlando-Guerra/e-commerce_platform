import { Navigate, Outlet } from 'react-router-dom'
import { useAuth } from '../estado/AuthContext'

/**
 * Protege las rutas /admin/* en el FRONTEND: si no hay sesión, o el
 * usuario no es administrador, redirige al login en vez de mostrar la
 * página. Esto es solo para la experiencia de usuario (evita el
 * parpadeo de una pantalla de admin vacía) — la protección de VERDAD
 * está en el backend (middleware.Autenticacion + RequerirAdmin), que
 * rechaza la petición aunque alguien se salte esta pantalla a mano
 * escribiendo la URL directamente.
 */
export function ProtegidoAdmin() {
  const { usuario } = useAuth()

  if (!usuario || usuario.rol !== 'administrador') {
    return <Navigate to="/iniciar-sesion" replace />
  }

  return <Outlet />
}
