import { NavLink, Outlet } from 'react-router-dom'

const enlaceClase = ({ isActive }: { isActive: boolean }) =>
  `rounded-full px-3 py-1.5 text-sm font-medium transition-colors ${
    isActive ? 'bg-slate-900 text-white shadow-sm' : 'text-slate-600 hover:bg-slate-50 hover:text-slate-700'
  }`

export function AdminLayout() {
  return (
    <div className="flex flex-col gap-6">
      <h1 className="text-3xl font-extrabold tracking-tight text-slate-800">Administración</h1>
      <nav className="flex w-fit gap-2 rounded-full border border-slate-200 bg-white/70 p-1.5 shadow-sm">
        <NavLink to="/admin/productos" className={enlaceClase}>
          Productos
        </NavLink>
        <NavLink to="/admin/categorias" className={enlaceClase}>
          Categorías
        </NavLink>
        <NavLink to="/admin/pedidos" className={enlaceClase}>
          Pedidos
        </NavLink>
      </nav>
      <Outlet />
    </div>
  )
}
