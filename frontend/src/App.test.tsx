import { render, screen } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { describe, expect, it, vi } from 'vitest'
import App from './App'
import { AuthProvider } from './estado/AuthContext'
import { CarritoIdProvider } from './estado/CarritoIdContext'

// Prueba de humo: confirma que la app arranca en la ruta del catálogo sin
// explotar, con TanStack Query y el contexto de autenticación conectados.
// Las pruebas de comportamiento específico de cada pantalla son la Fase 9.
describe('App', () => {
  it('muestra el catálogo en la ruta inicial, para un visitante sin sesión', async () => {
    // Como visitante (sin token guardado), useCarrito ya no intenta
    // crear ni pedir ningún carrito (comprar como invitado ya no está
    // permitido, ver docs/CONTEXTO.md) — el mock de fetch solo necesita
    // responder categorías y productos.
    vi.stubGlobal(
      'fetch',
      vi.fn((url: string) => {
        const cuerpo = url.includes('/api/categorias') ? [] : { productos: [], cursor_siguiente: '' }
        return Promise.resolve({
          ok: true,
          status: 200,
          json: () => Promise.resolve(cuerpo),
        })
      }) as unknown as typeof fetch,
    )

    const queryClient = new QueryClient()
    render(
      <QueryClientProvider client={queryClient}>
        <CarritoIdProvider>
          <AuthProvider>
            <App />
          </AuthProvider>
        </CarritoIdProvider>
      </QueryClientProvider>,
    )

    expect(await screen.findByRole('heading', { name: 'Catálogo' })).toBeInTheDocument()
  })
})
