import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { CarritoPage } from './CarritoPage'
import { AuthProvider } from '../estado/AuthContext'
import { CarritoIdProvider } from '../estado/CarritoIdContext'

const CLAVE_CARRITO_ID = 'ecommerce_carrito_id'
const CLAVE_TOKEN = 'ecommerce_token'
const CLAVE_USUARIO = 'ecommerce_usuario'

/**
 * El carrito exige sesión iniciada (ver docs/CONTEXTO.md) — sin esto,
 * useCarrito ni siquiera intenta pedir el carrito. Se simula una sesión
 * ya iniciada guardando lo mismo que AuthContext guarda tras un login
 * real, ANTES de renderizar (AuthProvider lee su estado inicial de
 * localStorage al montarse).
 */
function simularSesionIniciada() {
  localStorage.setItem(CLAVE_TOKEN, 'token-de-prueba')
  localStorage.setItem(
    CLAVE_USUARIO,
    JSON.stringify({ id: 'u1', nombre: 'Cliente de prueba', email: 'cliente@example.com', rol: 'cliente' }),
  )
}

/**
 * El total se pinta como "Total: <span>$20.00</span>" (el monto en un
 * color distinto) — texto partido entre dos nodos, así que getByText con
 * un string simple no lo encuentra (ver el mensaje de error de
 * Testing Library). Se compara contra el textContent completo del
 * elemento en vez del texto de un único nodo.
 */
function porTextoCompleto(texto: string) {
  return (_contenido: string, elemento: Element | null) => elemento?.textContent === texto
}

function renderCarritoPage() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter>
        <CarritoIdProvider>
          <AuthProvider>
            <CarritoPage />
          </AuthProvider>
        </CarritoIdProvider>
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

const detalleVarianteV1 = {
  id: 'v1',
  producto_id: 'p1',
  nombre_producto: 'Camiseta de prueba',
  imagen_url: '',
  sku: 'SKU-1',
  talla: 'M',
  color: 'Azul',
  precio_centavos: 1000,
  stock_disponible: 5,
}

afterEach(() => {
  localStorage.clear()
  vi.unstubAllGlobals()
})

describe('CarritoPage', () => {
  it('muestra "carrito vacío" cuando el carrito no tiene items', async () => {
    localStorage.setItem(CLAVE_CARRITO_ID, 'carrito-1')
    simularSesionIniciada()
    vi.stubGlobal(
      'fetch',
      vi.fn(() =>
        Promise.resolve({
          ok: true,
          status: 200,
          json: () => Promise.resolve({ id: 'carrito-1', items: [] }),
        }),
      ) as unknown as typeof fetch,
    )

    renderCarritoPage()
    expect(await screen.findByText('Tu carrito está vacío.')).toBeInTheDocument()
  })

  it('muestra los items con su detalle y calcula el total', async () => {
    localStorage.setItem(CLAVE_CARRITO_ID, 'carrito-1')
    simularSesionIniciada()
    vi.stubGlobal(
      'fetch',
      vi.fn((url: string) => {
        if (url.includes('/api/carrito/carrito-1') && !url.includes('/items')) {
          return Promise.resolve({
            ok: true,
            status: 200,
            json: () => Promise.resolve({ id: 'carrito-1', items: [{ variante_id: 'v1', cantidad: 2 }] }),
          })
        }
        return Promise.resolve({
          ok: true,
          status: 200,
          json: () => Promise.resolve(detalleVarianteV1),
        })
      }) as unknown as typeof fetch,
    )

    renderCarritoPage()

    expect(await screen.findByText('Camiseta de prueba')).toBeInTheDocument()
    // 1000 centavos * 2 unidades = $20.00.
    expect(screen.getByText(porTextoCompleto('Total: $20.00'))).toBeInTheDocument()
  })

  it('cambiar la cantidad llama a la API con el nuevo valor', async () => {
    localStorage.setItem(CLAVE_CARRITO_ID, 'carrito-1')
    simularSesionIniciada()
    const llamadasFetch = vi.fn((url: string, opciones?: RequestInit) => {
      if (url.includes('/items/v1') && opciones?.method === 'PUT') {
        return Promise.resolve({
          ok: true,
          status: 200,
          json: () => Promise.resolve({ id: 'carrito-1', items: [{ variante_id: 'v1', cantidad: 4 }] }),
        })
      }
      if (url.includes('/api/carrito/carrito-1') && !url.includes('/items')) {
        return Promise.resolve({
          ok: true,
          status: 200,
          json: () => Promise.resolve({ id: 'carrito-1', items: [{ variante_id: 'v1', cantidad: 2 }] }),
        })
      }
      return Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve(detalleVarianteV1) })
    })
    vi.stubGlobal('fetch', llamadasFetch as unknown as typeof fetch)

    renderCarritoPage()
    const campoCantidad = await screen.findByDisplayValue('2')

    const usuarioEvento = userEvent.setup()
    await usuarioEvento.clear(campoCantidad)
    await usuarioEvento.type(campoCantidad, '4')

    await vi.waitFor(() => {
      const llamadaPUT = llamadasFetch.mock.calls.find(
        ([url, opciones]) => typeof url === 'string' && url.includes('/items/v1') && (opciones as RequestInit)?.method === 'PUT',
      )
      expect(llamadaPUT).toBeDefined()
    })
  })

  it('el botón "Quitar" llama a la API de borrado del item', async () => {
    localStorage.setItem(CLAVE_CARRITO_ID, 'carrito-1')
    simularSesionIniciada()
    const llamadasFetch = vi.fn((url: string, _opciones?: RequestInit) => {
      if (url.includes('/api/carrito/carrito-1') && !url.includes('/items')) {
        return Promise.resolve({
          ok: true,
          status: 200,
          json: () => Promise.resolve({ id: 'carrito-1', items: [{ variante_id: 'v1', cantidad: 1 }] }),
        })
      }
      if (url.includes('/items/v1')) {
        return Promise.resolve({ ok: true, status: 204, json: () => Promise.resolve(null) })
      }
      return Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve(detalleVarianteV1) })
    })
    vi.stubGlobal('fetch', llamadasFetch as unknown as typeof fetch)

    renderCarritoPage()
    const usuarioEvento = userEvent.setup()
    await usuarioEvento.click(await screen.findByRole('button', { name: 'Quitar' }))

    await vi.waitFor(() => {
      const llamadaDelete = llamadasFetch.mock.calls.find(
        ([url, opciones]) => typeof url === 'string' && url.includes('/items/v1') && (opciones as RequestInit)?.method === 'DELETE',
      )
      expect(llamadaDelete).toBeDefined()
    })
  })
})
