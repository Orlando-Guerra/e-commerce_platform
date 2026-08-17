/**
 * Persistencia del ID del carrito — y SOLO el ID, nunca su contenido.
 *
 * El carrito vive enteramente en el servidor (Fase 5): sus productos,
 * cantidades y precios los maneja el backend. Lo único que el navegador
 * necesita recordar entre visitas es "cuál era MI carrito" — un solo
 * string — para poder seguir pidiéndoselo al servidor. Esto es
 * deliberadamente distinto de guardar los PRODUCTOS del carrito en
 * localStorage (un patrón común en tutoriales de e-commerce): aquí no
 * hay nada que sincronizar entre "lo que dice el navegador" y "lo que
 * dice el servidor", porque el navegador nunca tiene su propia copia de
 * los datos — siempre pregunta.
 */

const CLAVE = 'ecommerce_carrito_id'

export function obtenerCarritoId(): string | null {
  return localStorage.getItem(CLAVE)
}

export function guardarCarritoId(id: string): void {
  localStorage.setItem(CLAVE, id)
}

export function borrarCarritoId(): void {
  localStorage.removeItem(CLAVE)
}
