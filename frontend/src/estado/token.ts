/**
 * Persistencia del token de sesión (JWT). Vive en localStorage: sobrevive
 * a refrescos de página y a cerrar/abrir el navegador, hasta que el
 * propio token expira (24h, ver backend) o el usuario cierra sesión.
 *
 * No se guarda en una cookie porque este backend no usa cookies de sesión
 * en absoluto — el token viaja explícitamente en la cabecera
 * "Authorization: Bearer <token>" de cada petición (ver cliente.ts), así
 * que localStorage es simplemente donde el frontend lo recuerda entre
 * visitas para poder seguir mandando esa cabecera.
 */

const CLAVE = 'ecommerce_token'

export function obtenerToken(): string | null {
  return localStorage.getItem(CLAVE)
}

export function guardarToken(token: string): void {
  localStorage.setItem(CLAVE, token)
}

export function borrarToken(): void {
  localStorage.removeItem(CLAVE)
}
