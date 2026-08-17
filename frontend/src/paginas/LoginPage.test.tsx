import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { LoginPage } from './LoginPage'
import { AuthProvider } from '../estado/AuthContext'
import { CarritoIdProvider } from '../estado/CarritoIdContext'

function renderLoginPage() {
  return render(
    <MemoryRouter initialEntries={['/login']}>
      <CarritoIdProvider>
        <AuthProvider>
          <Routes>
            <Route path="/login" element={<LoginPage />} />
            <Route path="/" element={<p>Página de inicio</p>} />
          </Routes>
        </AuthProvider>
      </CarritoIdProvider>
    </MemoryRouter>,
  )
}

afterEach(() => {
  localStorage.clear()
  vi.unstubAllGlobals()
})

describe('LoginPage', () => {
  it('inicia sesión con credenciales válidas y redirige al catálogo', async () => {
    const usuario = { id: 'u1', nombre: 'Ana', email: 'ana@example.com', rol: 'cliente' as const }
    vi.stubGlobal(
      'fetch',
      vi.fn(() =>
        Promise.resolve({
          ok: true,
          status: 200,
          json: () => Promise.resolve({ token: 'token-de-prueba', usuario }),
        }),
      ) as unknown as typeof fetch,
    )

    renderLoginPage()
    const usuarioEvento = userEvent.setup()
    await usuarioEvento.type(screen.getByLabelText('Email'), 'ana@example.com')
    await usuarioEvento.type(screen.getByLabelText('Contraseña'), 'claveSegura123')
    await usuarioEvento.click(screen.getByRole('button', { name: 'Entrar' }))

    expect(await screen.findByText('Página de inicio')).toBeInTheDocument()
  })

  it('muestra el mensaje de error del backend cuando las credenciales son inválidas', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() =>
        Promise.resolve({
          ok: false,
          status: 401,
          json: () => Promise.resolve({ error: 'credenciales inválidas' }),
        }),
      ) as unknown as typeof fetch,
    )

    renderLoginPage()
    const usuarioEvento = userEvent.setup()
    await usuarioEvento.type(screen.getByLabelText('Email'), 'ana@example.com')
    await usuarioEvento.type(screen.getByLabelText('Contraseña'), 'clave-equivocada')
    await usuarioEvento.click(screen.getByRole('button', { name: 'Entrar' }))

    expect(await screen.findByText('credenciales inválidas')).toBeInTheDocument()
    // No debe haber navegado: seguimos viendo el formulario de login.
    expect(screen.getByRole('button', { name: 'Entrar' })).toBeInTheDocument()
  })
})
