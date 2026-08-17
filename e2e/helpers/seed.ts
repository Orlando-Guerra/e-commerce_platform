import { execFileSync } from 'child_process'
import path from 'path'

/**
 * Invoca backend/cmd/e2eseed (ver ese archivo para el porqué): un
 * pequeño programa Go que usa los MISMOS casos de uso y repositorios
 * reales que usa el servidor en producción para crear datos de prueba
 * (categoría, producto, variante con stock, y opcionalmente un pedido ya
 * "pagado") directamente en la Postgres real de desarrollo — sin pasar
 * por Stripe, porque este proyecto todavía no tiene claves reales (ver
 * docs/PRUEBAS.md).
 *
 * Se ejecuta con `go run` (no un binario precompilado) por simplicidad:
 * es lento la primera vez (compila) pero instantáneo después gracias a
 * la caché de compilación de Go.
 */
const BACKEND_DIR = path.resolve(__dirname, '../../backend')

export interface CatalogoSembrado {
  categoriaId: string
  productoId: string
  varianteId: string
}

export interface PedidoPagadoSembrado extends CatalogoSembrado {
  carritoId: string
  pedidoId: string
  numeroPedido: string
  email: string
}

function correrSeed(args: string[]): string {
  const salida = execFileSync('go', ['run', './cmd/e2eseed', ...args], { cwd: BACKEND_DIR, encoding: 'utf-8' })
  // stdout contiene EXACTAMENTE una línea JSON (los logs de progreso van
  // a stderr, ver cmd/e2eseed/main.go) — tomar la última línea no vacía
  // es una precaución extra por si algo más llegara a escribir en stdout.
  const lineas = salida.trim().split('\n').filter(Boolean)
  return lineas[lineas.length - 1]
}

/** Crea una categoría + producto + variante con stock, sin carrito ni pedido. */
export function sembrarCatalogo(nombreProducto: string, stock = 10): CatalogoSembrado {
  return JSON.parse(correrSeed(['-solo-catalogo', '-nombre', nombreProducto, '-stock', String(stock)]))
}

/** Crea todo lo anterior, MÁS un carrito, un checkout y un webhook de pago exitoso ya procesado. */
export function sembrarPedidoPagado(): PedidoPagadoSembrado {
  return JSON.parse(correrSeed([]))
}
