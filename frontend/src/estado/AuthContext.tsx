import { createContext, useContext, useState, type ReactNode } from 'react'
import { iniciarSesion as iniciarSesionAPI, registrar as registrarAPI } from '../api/auth'
import type { UsuarioResponse } from '../api/tipos'
import { useCarritoIdContext } from './CarritoIdContext'
import { borrarToken, guardarToken, obtenerToken } from './token'

interface AuthContextValor {
  usuario: UsuarioResponse | null
  cargando: boolean
  iniciarSesion: (email: string, contrasena: string) => Promise<void>
  registrar: (nombre: string, email: string, contrasena: string) => Promise<void>
  cerrarSesion: () => void
}

const AuthContext = createContext<AuthContextValor | null>(null)

/**
 * Guarda al usuario en localStorage junto con el token. No es sensible
 * (nombre, email, rol — nada que no viera igual el propio usuario en su
 * perfil), y evita tener que decodificar el JWT en el frontend solo para
 * saber "quién eres" en cada carga de página.
 */
const CLAVE_USUARIO = 'ecommerce_usuario'

function cargarUsuarioGuardado(): UsuarioResponse | null {
  const token = obtenerToken()
  if (!token) return null
  const crudo = localStorage.getItem(CLAVE_USUARIO)
  if (!crudo) return null
  try {
    return JSON.parse(crudo) as UsuarioResponse
  } catch {
    return null
  }
}

/**
 * AuthProvider expone quién ha iniciado sesión (o null si es un
 * visitante) a toda la app, vía Context — así cualquier componente puede
 * preguntar "¿hay sesión? ¿es administrador?" sin pasar props manualmente
 * por cada nivel del árbol de componentes.
 */
export function AuthProvider({ children }: { children: ReactNode }) {
  const [usuario, setUsuario] = useState<UsuarioResponse | null>(() => cargarUsuarioGuardado())
  const [cargando, setCargando] = useState(false)
  const { limpiarCarritoId } = useCarritoIdContext()

  async function iniciarSesion(email: string, contrasena: string) {
    setCargando(true)
    try {
      const respuesta = await iniciarSesionAPI({ email, contrasena })
      guardarToken(respuesta.token)
      localStorage.setItem(CLAVE_USUARIO, JSON.stringify(respuesta.usuario))
      setUsuario(respuesta.usuario)
      // El carrito exige sesión iniciada (ver docs/CONTEXTO.md): el ID
      // guardado podría ser de OTRA sesión (otra cuenta en el mismo
      // navegador, o de antes de que existiera esta regla). Se descarta
      // siempre al iniciar sesión, para que cada cuenta empiece con su
      // propio carrito vacío en vez de heredar uno ajeno —
      // limpiarCarritoId() actualiza el estado COMPARTIDO
      // (CarritoIdContext), así que hasta <Layout>, que nunca se
      // desmonta, lo nota de inmediato.
      limpiarCarritoId()
    } finally {
      setCargando(false)
    }
  }

  async function registrar(nombre: string, email: string, contrasena: string) {
    setCargando(true)
    try {
      await registrarAPI({ nombre, email, contrasena })
      // El registro no inicia sesión automáticamente: el backend crea la
      // cuenta pero no devuelve un token (POST /api/auth/registro solo
      // responde con los datos del usuario). Se pide login aparte,
      // reutilizando exactamente la misma verificación de credenciales
      // que cualquier otro inicio de sesión.
      await iniciarSesion(email, contrasena)
    } finally {
      setCargando(false)
    }
  }

  function cerrarSesion() {
    borrarToken()
    localStorage.removeItem(CLAVE_USUARIO)
    setUsuario(null)
    // Sin sesión no hay carrito posible (ver arriba) — se descarta para
    // no dejar un ID guardado que ya nadie puede usar.
    limpiarCarritoId()
  }

  return (
    <AuthContext.Provider value={{ usuario, cargando, iniciarSesion, registrar, cerrarSesion }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth(): AuthContextValor {
  const contexto = useContext(AuthContext)
  if (!contexto) {
    throw new Error('useAuth debe usarse dentro de <AuthProvider>')
  }
  return contexto
}
