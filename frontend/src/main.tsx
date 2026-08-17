import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import './index.css'
import App from './App.tsx'
import { AuthProvider } from './estado/AuthContext.tsx'
import { CarritoIdProvider } from './estado/CarritoIdContext.tsx'

// Una sola instancia de QueryClient para toda la app: es donde TanStack
// Query guarda la caché de todas las peticiones al backend.
const queryClient = new QueryClient()

// CarritoIdProvider va POR FUERA de AuthProvider a propósito:
// AuthProvider necesita poder limpiar el carrito compartido al iniciar o
// cerrar sesión (ver AuthContext.tsx), así que tiene que ser
// descendiente de CarritoIdProvider para poder usar
// useCarritoIdContext().
createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <CarritoIdProvider>
        <AuthProvider>
          <App />
        </AuthProvider>
      </CarritoIdProvider>
    </QueryClientProvider>
  </StrictMode>,
)
