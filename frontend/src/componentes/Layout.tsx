import { Link, Outlet } from 'react-router-dom'
import { useAuth } from '../estado/AuthContext'
import { useCarrito } from '../hooks/useCarrito'

/**
 * Layout envuelve todas las páginas públicas con el mismo encabezado y
 * pie de página. El contador del carrito se recalcula solo cuando el
 * carrito cambia en cualquier parte de la app — porque useCarrito lee de
 * la misma caché de TanStack Query que actualizan las páginas de
 * producto/carrito, no un estado propio de este componente.
 */
export function Layout() {
  const { usuario, cerrarSesion } = useAuth()
  const { carrito } = useCarrito()
  const totalItems = carrito?.items.reduce((suma, item) => suma + item.cantidad, 0) ?? 0

  return (
    <div className="flex min-h-svh flex-col bg-white font-sans text-slate-900">
      <header className="sticky top-0 z-10 border-b border-slate-200 bg-white/80 backdrop-blur-md">
        <div className="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-4">
          <Link to="/" className="text-xl font-extrabold tracking-tight">
            Tienda
          </Link>

          <nav className="flex items-center gap-2 text-sm font-medium">
            {/* Sin sesión, "Buscar pedido" (por número + email, ver
                BuscarPedidoPage) es la única forma de consultar un
                pedido. Con sesión, "Mis pedidos" ya lo cubre todo — no
                tiene sentido ofrecer ambas opciones a la vez. */}
            {!usuario && (
              <Link
                to="/pedidos/buscar"
                className="rounded-full px-3 py-1.5 text-slate-600 transition-colors hover:bg-slate-100 hover:text-slate-900"
              >
                Buscar pedido
              </Link>
            )}
            <Link
              to="/carrito"
              className="relative rounded-full px-3 py-1.5 text-slate-600 transition-colors hover:bg-slate-100 hover:text-slate-900"
            >
              Carrito
              {totalItems > 0 && (
                <span className="absolute -right-1 -top-1 flex h-5 w-5 items-center justify-center rounded-full bg-slate-900 text-xs font-semibold text-white shadow-sm">
                  {totalItems}
                </span>
              )}
            </Link>

            {usuario && (
              <Link
                to="/mis-pedidos"
                className="rounded-full px-3 py-1.5 text-slate-600 transition-colors hover:bg-slate-100 hover:text-slate-900"
              >
                Mis pedidos
              </Link>
            )}

            {usuario?.rol === 'administrador' && (
              <Link
                to="/admin/productos"
                className="rounded-full px-3 py-1.5 text-slate-600 transition-colors hover:bg-slate-100 hover:text-slate-900"
              >
                Administración
              </Link>
            )}

            {usuario ? (
              <button
                onClick={cerrarSesion}
                className="rounded-full px-3 py-1.5 text-slate-600 transition-colors hover:bg-slate-100 hover:text-slate-900"
              >
                Salir ({usuario.nombre})
              </button>
            ) : (
              <Link
                to="/iniciar-sesion"
                className="rounded-full bg-slate-900 px-4 py-1.5 text-white shadow-sm transition-all hover:bg-slate-700 hover:shadow-md"
              >
                Iniciar sesión
              </Link>
            )}
          </nav>
        </div>
      </header>

      <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-8">
        <Outlet />
      </main>

      <footer className="border-t border-slate-200 py-6 text-center text-sm text-slate-500">
        E-commerce de aprendizaje — pagos en modo test, no se procesan cobros reales.
      </footer>
    </div>
  )
}
