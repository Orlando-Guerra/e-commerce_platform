import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ProductoDetallePage } from './ProductoDetallePage'
import { AuthProvider } from '../estado/AuthContext'
import { CarritoIdProvider } from '../estado/CarritoIdContext'

const producto = {
  id: 'prod-1',
  categoria_id: 'cat-1',
  nombre: 'Camiseta de prueba',
  descripcion: 'desc',
  imagen_url: '',
  variantes: [{ id: 'v1', sku: 'SKU-1', talla: 'M', color: 'Azul', precio_centavos: 1999, stock_disponible: 5 }],
}

function renderPagina() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={['/productos/prod-1']}>
        <CarritoIdProvider>
          <AuthProvider>
            <Routes>
              <Route path="/productos/:id" element={<ProductoDetallePage />} />
              <Route path="/iniciar-sesion" element={<p>Página de login</p>} />
            </Routes>
          </AuthProvider>
        </CarritoIdProvider>
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

afterEach(() => {
  localStorage.clear()
  vi.unstubAllGlobals()
})

describe('ProductoDetallePage', () => {
  it('un visitante sin sesión es enviado a iniciar sesión al intentar agregar al carrito', async () => {
    // Sin token guardado: AuthContext arranca sin usuario, exactamente
    // como un visitante que nunca inició sesión.
    vi.stubGlobal(
      'fetch',
      vi.fn(() => Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve(producto) })) as unknown as typeof fetch,
    )

    renderPagina()
    const usuarioEvento = userEvent.setup()

    // El botón invita a iniciar sesión, no a "agregar al carrito", y
    // está habilitado aunque no se haya elegido variante todavía — el
    // primer paso para un invitado es siempre login, no elegir talla.
    const boton = await screen.findByRole('button', { name: 'Inicia sesión para comprar' })
    expect(boton).toBeEnabled()
    await usuarioEvento.click(boton)

    expect(await screen.findByText('Página de login')).toBeInTheDocument()
  })

  it('con sesión iniciada, agregar al carrito llama a la API en vez de redirigir', async () => {
    localStorage.setItem('ecommerce_token', 'token-de-prueba')
    localStorage.setItem(
      'ecommerce_usuario',
      JSON.stringify({ id: 'u1', nombre: 'Cliente', email: 'cliente@example.com', rol: 'cliente' }),
    )

    const llamadasFetch = vi.fn((url: string) => {
      if (url.includes('/api/productos/')) {
        return Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve(producto) })
      }
      if (url.includes('/api/carrito') && !url.includes('/items')) {
        return Promise.resolve({ ok: true, status: 201, json: () => Promise.resolve({ id: 'carrito-1', items: [] }) })
      }
      // POST /api/carrito/{id}/items
      return Promise.resolve({
        ok: true,
        status: 200,
        json: () => Promise.resolve({ id: 'carrito-1', items: [{ variante_id: 'v1', cantidad: 1 }] }),
      })
    })
    vi.stubGlobal('fetch', llamadasFetch as unknown as typeof fetch)

    renderPagina()
    const usuarioEvento = userEvent.setup()

    await usuarioEvento.selectOptions(await screen.findByLabelText('Variante'), 'v1')
    await usuarioEvento.click(screen.getByRole('button', { name: 'Agregar al carrito' }))

    expect(await screen.findByText('Agregado al carrito.')).toBeInTheDocument()
    const llamadaAgregar = llamadasFetch.mock.calls.find(
      ([url]) => typeof url === 'string' && url.includes('/items'),
    )
    expect(llamadaAgregar).toBeDefined()
  })
})
