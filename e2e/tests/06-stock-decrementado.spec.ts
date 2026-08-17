import { expect, test } from '@playwright/test'
import { crearCuentaYIniciarSesion } from '../helpers/auth'
import { borrarCatalogoDePrueba, borrarPedidoDePrueba, borrarUsuario, obtenerPedidoMasRecientePorEmail, obtenerStock } from '../helpers/db'
import { sembrarCatalogo, type CatalogoSembrado } from '../helpers/seed'

/**
 * Escenario 6 del plan original: el stock se descontó correctamente
 * después de la compra.
 *
 * Desde que existe el pago simulado (`infraestructura/pagos/simulada.go`,
 * ver docs/PAGOS.md) este escenario se puede probar COMPLETO, de punta a
 * punta, sin necesitar todavía una cuenta real de Stripe: sin una clave
 * real configurada, el backend usa la pasarela simulada automáticamente,
 * así que el checkout se completa de verdad —el pedido llega a "pagado"
 * en el mismo POST /api/checkout— en vez de quedarse a medias esperando
 * un pago que nunca llega. Es la misma lógica de negocio que un pago real
 * (aplicacion.ProcesarWebhookPago), solo que el evento lo dispara el
 * propio backend en vez de Stripe.
 */
let fixture: CatalogoSembrado
const sufijo = Date.now().toString(36)
const nombreProducto = `Mochila E2E Stock ${sufijo}`
const emailCuenta = `e2e-stock-cuenta-${sufijo}@example.com`
const emailContacto = `e2e-stock-${sufijo}@example.com`
const stockInicial = 5
const cantidadComprada = 2
let carritoIdCreado: string | undefined

test.beforeAll(() => {
  fixture = sembrarCatalogo(nombreProducto, stockInicial)
})

test.afterAll(async () => {
  const pedido = await obtenerPedidoMasRecientePorEmail(emailContacto)
  if (pedido && carritoIdCreado) {
    await borrarPedidoDePrueba(pedido.id, carritoIdCreado)
  }
  await borrarCatalogoDePrueba(fixture.categoriaId)
  await borrarUsuario(emailCuenta)
})

test('completar el checkout (con pago simulado) descuenta el stock reservado de verdad', async ({ page }) => {
  const antes = await obtenerStock(fixture.varianteId)
  expect(antes.disponible).toBe(stockInicial)
  expect(antes.reservado).toBe(0)

  await crearCuentaYIniciarSesion(page, emailCuenta)
  await page.getByLabel('Buscar').fill(nombreProducto)
  await page.locator('a[href^="/productos/"]', { hasText: nombreProducto }).click()
  await page.getByLabel('Variante').selectOption({ index: 1 })
  await page.getByLabel('Cantidad').fill(String(cantidadComprada))
  await page.getByRole('button', { name: 'Agregar al carrito' }).click()
  await expect(page.getByText('Agregado al carrito.')).toBeVisible()
  carritoIdCreado = (await page.evaluate(() => localStorage.getItem('ecommerce_carrito_id'))) ?? undefined

  await page.goto('/checkout')
  await page.getByLabel('Email de contacto').fill(emailContacto)
  await page.getByLabel('Nombre del destinatario').fill('Cliente E2E')
  await page.getByLabel('Dirección', { exact: false }).first().fill('Calle Falsa 123')
  await page.getByLabel('Ciudad').fill('Ciudad de Prueba')
  await page.getByLabel('País').fill('US')
  await page.getByRole('button', { name: 'Continuar al pago' }).click()

  // Sin formulario de tarjeta que llenar (modo simulado): el checkout
  // lleva directo a la confirmación, ya como "pagado".
  await expect(page).toHaveURL(/\/confirmacion\//)
  await expect(page.getByRole('heading', { name: '¡Pago confirmado!' })).toBeVisible()

  const despues = await obtenerStock(fixture.varianteId)
  expect(despues.disponible).toBe(stockInicial - cantidadComprada) // ya se descontó al reservar, en el checkout
  expect(despues.reservado).toBe(0) // y ahora también salió de "reservado": la venta se confirmó de verdad

  // Y se puede encontrar por "Buscar pedido", ya como pagado — el mismo
  // camino que seguiría alguien probando el sistema manualmente.
  const pedido = await obtenerPedidoMasRecientePorEmail(emailContacto)
  expect(pedido?.estado).toBe('pagado')
})
