import fs from 'fs'
import path from 'path'
import dotenv from 'dotenv'
import { Pool } from 'pg'

/**
 * Conexión directa a la MISMA Postgres real que usa el backend en
 * desarrollo (lee DATABASE_URL de backend/.env, igual que hace el propio
 * servidor Go al arrancar). Estas pruebas la usan solo para dos cosas que
 * no tienen (ni deberían tener) una ruta HTTP: promover un usuario a
 * administrador (no existe — ni debería existir — un endpoint para
 * autopromoverse) y limpiar los datos que cada test crea al terminar.
 * Cualquier otra interacción con los datos pasa por la API real o por la
 * UI, nunca por SQL directo.
 */
const envBackend = dotenv.parse(fs.readFileSync(path.resolve(__dirname, '../../backend/.env')))
const databaseUrl = process.env.DATABASE_URL ?? envBackend.DATABASE_URL
if (!databaseUrl) {
  throw new Error('No se encontró DATABASE_URL — revisa que backend/.env exista (ver docs/PRUEBAS.md).')
}

export const pool = new Pool({ connectionString: databaseUrl })

export async function promoverAAdmin(email: string): Promise<void> {
  await pool.query(`UPDATE usuarios SET rol='administrador' WHERE email=$1`, [email])
}

/**
 * Borra un usuario de prueba y, primero, sus carritos — desde que el
 * carrito exige sesión iniciada (ver docs/CONTEXTO.md), TODO carrito
 * tiene un usuario_id, y la llave foránea carritos.usuario_id impide
 * borrar el usuario mientras le quede alguno (items_carrito sí tiene
 * ON DELETE CASCADE hacia carritos, así que basta con borrar la fila del
 * carrito). Los pedidos NO se tocan aquí a propósito: cada test que crea
 * un pedido lo limpia por su cuenta con borrarPedidoDePrueba, en el
 * orden correcto, antes de llamar a esta función.
 */
export async function borrarUsuario(email: string): Promise<void> {
  await pool.query(
    `DELETE FROM carritos WHERE usuario_id = (SELECT id FROM usuarios WHERE email=$1)`,
    [email],
  )
  await pool.query(`DELETE FROM usuarios WHERE email=$1`, [email])
}

/** Borra un producto/categoría de prueba, en el orden correcto por las llaves foráneas. */
export async function borrarCatalogoDePrueba(categoriaId: string): Promise<void> {
  await pool.query(
    `DELETE FROM movimientos_inventario
     WHERE variante_id IN (SELECT id FROM variantes WHERE producto_id IN (SELECT id FROM productos WHERE categoria_id=$1))`,
    [categoriaId],
  )
  await pool.query(`DELETE FROM productos WHERE categoria_id=$1`, [categoriaId])
  await pool.query(`DELETE FROM categorias WHERE id=$1`, [categoriaId])
}

/** Borra un pedido de prueba (y su pago y su carrito de origen), sin tocar el catálogo. */
export async function borrarPedidoDePrueba(pedidoId: string, carritoId: string): Promise<void> {
  await pool.query(`DELETE FROM pagos WHERE pedido_id=$1`, [pedidoId])
  await pool.query(`DELETE FROM movimientos_inventario WHERE pedido_id=$1`, [pedidoId])
  await pool.query(`DELETE FROM pedidos WHERE id=$1`, [pedidoId])
  await pool.query(`DELETE FROM items_carrito WHERE carrito_id=$1`, [carritoId])
  await pool.query(`DELETE FROM carritos WHERE id=$1`, [carritoId])
}

/** Borra un carrito huérfano (uno que un test creó desde la UI y nunca llegó a pedido). */
export async function borrarCarrito(carritoId: string): Promise<void> {
  await pool.query(`DELETE FROM items_carrito WHERE carrito_id=$1`, [carritoId])
  await pool.query(`DELETE FROM carritos WHERE id=$1`, [carritoId])
}

export async function obtenerStock(varianteId: string): Promise<{ disponible: number; reservado: number }> {
  const { rows } = await pool.query<{ disponible: number; reservado: number }>(
    `SELECT disponible, reservado FROM stock_variantes WHERE variante_id=$1`,
    [varianteId],
  )
  return rows[0] ?? { disponible: 0, reservado: 0 }
}

export async function obtenerEstadoPedido(pedidoId: string): Promise<string | null> {
  const { rows } = await pool.query<{ estado: string }>(`SELECT estado FROM pedidos WHERE id=$1`, [pedidoId])
  return rows[0]?.estado ?? null
}

/** Encuentra el pedido más reciente de un email — útil quando el test nunca vio el ID en la URL (ej. un pago rechazado nunca llega a /confirmacion). */
export async function obtenerPedidoMasRecientePorEmail(
  emailContacto: string,
): Promise<{ id: string; estado: string } | null> {
  const { rows } = await pool.query<{ id: string; estado: string }>(
    `SELECT id, estado FROM pedidos WHERE email_contacto=$1 ORDER BY creado_en DESC LIMIT 1`,
    [emailContacto],
  )
  return rows[0] ?? null
}
