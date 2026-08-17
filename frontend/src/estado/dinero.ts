/**
 * Convierte centavos (la unidad en la que el backend guarda y envía TODO
 * precio, ver docs/PAGOS.md) a un texto legible en dólares, ej. 1999 ->
 * "$19.99". Es la única función del frontend que hace esta conversión —
 * mantiene la regla de "los precios son enteros en centavos" hasta el
 * último momento posible, justo antes de pintarlos en pantalla.
 */
export function formatearPrecio(centavos: number): string {
  return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' }).format(centavos / 100)
}
