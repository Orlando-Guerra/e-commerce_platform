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
const CLAVE_USUARIO = 'ecommerce_usuario'

export function obtenerToken(): string | null {
  return localStorage.getItem(CLAVE)
}

export function guardarToken(token: string): void {
  localStorage.setItem(CLAVE, token)
}

export function borrarToken(): void {
  localStorage.removeItem(CLAVE)
}

/**
 * Borra token + usuario guardados de una sola vez. Se usa al cerrar
 * sesión manualmente y también cuando el backend rechaza el token por
 * inválido o expirado (ver cliente.ts) — en ambos casos el estado de
 * "sesión iniciada" en el navegador deja de ser válido, así que hay que
 * limpiar las dos claves juntas para no dejar una a medias.
 */
export function limpiarSesion(): void {
  localStorage.removeItem(CLAVE)
  localStorage.removeItem(CLAVE_USUARIO)
}
