import { BrowserRouter, Route, Routes } from 'react-router-dom'
import { Layout } from './componentes/Layout'
import { ProtegidoAdmin } from './componentes/ProtegidoAdmin'
import { ProtegidoUsuario } from './componentes/ProtegidoUsuario'
import { BuscarPedidoPage } from './paginas/BuscarPedidoPage'
import { CarritoPage } from './paginas/CarritoPage'
import { CatalogoPage } from './paginas/CatalogoPage'
import { CheckoutPage } from './paginas/CheckoutPage'
import { ConfirmacionPage } from './paginas/ConfirmacionPage'
import { LoginPage } from './paginas/LoginPage'
import { MisPedidosPage } from './paginas/MisPedidosPage'
import { ProductoDetallePage } from './paginas/ProductoDetallePage'
import { RegistroPage } from './paginas/RegistroPage'
import { AdminCategoriasPage } from './paginas/admin/AdminCategoriasPage'
import { AdminLayout } from './paginas/admin/AdminLayout'
import { AdminPedidosPage } from './paginas/admin/AdminPedidosPage'
import { AdminProductoFormPage } from './paginas/admin/AdminProductoFormPage'
import { AdminProductosPage } from './paginas/admin/AdminProductosPage'

/**
 * Todas las páginas comparten <Layout> (header con nav + carrito, pie de
 * página). Las rutas /admin/* pasan por <ProtegidoAdmin>, y /carrito y
 * /checkout pasan por <ProtegidoUsuario> (comprar como invitado ya no
 * está permitido, ver docs/CONTEXTO.md) — en ambos casos redirige a
 * /iniciar-sesion si hace falta, solo como mejora de experiencia; la
 * protección real vive en el backend.
 */
function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route element={<Layout />}>
          <Route index element={<CatalogoPage />} />
          <Route path="productos/:id" element={<ProductoDetallePage />} />
          <Route path="confirmacion/:id" element={<ConfirmacionPage />} />
          <Route path="pedidos/buscar" element={<BuscarPedidoPage />} />
          <Route path="iniciar-sesion" element={<LoginPage />} />
          <Route path="registro" element={<RegistroPage />} />

          <Route element={<ProtegidoUsuario />}>
            <Route path="carrito" element={<CarritoPage />} />
            <Route path="checkout" element={<CheckoutPage />} />
            <Route path="mis-pedidos" element={<MisPedidosPage />} />
          </Route>

          <Route path="admin" element={<ProtegidoAdmin />}>
            <Route element={<AdminLayout />}>
              <Route path="productos" element={<AdminProductosPage />} />
              <Route path="productos/nuevo" element={<AdminProductoFormPage />} />
              <Route path="productos/:id" element={<AdminProductoFormPage />} />
              <Route path="categorias" element={<AdminCategoriasPage />} />
              <Route path="pedidos" element={<AdminPedidosPage />} />
            </Route>
          </Route>
        </Route>
      </Routes>
    </BrowserRouter>
  )
}

export default App
