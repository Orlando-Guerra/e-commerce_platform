import { api } from './cliente'
import type { LoginRequest, LoginResponse, RegistroRequest, UsuarioResponse } from './tipos'

export function registrar(datos: RegistroRequest): Promise<UsuarioResponse> {
  return api.post('/api/auth/registro', datos)
}

export function iniciarSesion(datos: LoginRequest): Promise<LoginResponse> {
  return api.post('/api/auth/login', datos)
}
