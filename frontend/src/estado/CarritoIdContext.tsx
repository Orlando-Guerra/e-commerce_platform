import { createContext, useContext, useState, type ReactNode } from 'react'
import { borrarCarritoId, guardarCarritoId, obtenerCarritoId } from './carritoId'

interface CarritoIdContextValor {
  carritoId: string | null
  establecerCarritoId: (id: string) => void
  limpiarCarritoId: () => void
}

const CarritoIdContext = createContext<CarritoIdContextValor | null>(null)

/**
 * CarritoIdProvider guarda el ID del carrito activo como estado
 * COMPARTIDO por toda la app (a diferencia de un useState dentro de
 * useCarrito, que cada componente que llamara al hook tendría por
 * separado, sin enterarse de los cambios de los demás).
 *
 * Esto importa desde que el carrito exige sesión iniciada
 * (docs/CONTEXTO.md): al iniciar sesión con OTRA cuenta en el mismo
 * navegador (sin cerrar sesión antes), hace falta que TODOS los
 * componentes que ya estaban montados —sobre todo <Layout>, que nunca se
 * desmonta— dejen de usar el carrito de la cuenta anterior de
 * inmediato. Con un useState local por instancia, limpiar
 * localStorage no bastaba: cada instancia ya montada seguía usando su
 * propio ID en memoria hasta que se recargaba la página entera.
 */
export function CarritoIdProvider({ children }: { children: ReactNode }) {
  const [carritoId, setCarritoId] = useState<string | null>(() => obtenerCarritoId())

  function establecerCarritoId(id: string) {
    guardarCarritoId(id)
    setCarritoId(id)
  }

  function limpiarCarritoId() {
    borrarCarritoId()
    setCarritoId(null)
  }

  return (
    <CarritoIdContext.Provider value={{ carritoId, establecerCarritoId, limpiarCarritoId }}>
      {children}
    </CarritoIdContext.Provider>
  )
}

export function useCarritoIdContext(): CarritoIdContextValor {
  const contexto = useContext(CarritoIdContext)
  if (!contexto) {
    throw new Error('useCarritoIdContext debe usarse dentro de <CarritoIdProvider>')
  }
  return contexto
}
