import { expect, test } from '@playwright/test'
import { crearCuentaYIniciarSesion } from '../helpers/auth'
import { borrarCatalogoDePrueba, borrarPedidoDePrueba, borrarUsuario, obtenerStock } from '../helpers/db'
import { sembrarCatalogo, type CatalogoSembrado } from '../helpers/seed'
import { CLAVES_STRIPE_REALES_DISPONIBLES, MOTIVO_SIN_CLAVES_STRIPE } from '../helpers/stripe'

/**
 * Escenario 3 del plan original: un cliente completa el checkout con una
 * tarjeta de prueba y ve la confirmación.
 *
 * NO se pudo ejecutar ni una sola vez contra Stripe real en este
 * proyecto: no hay todavía una cuenta de Stripe con claves de test
 * configuradas (ver docs/PRUEBAS.md — decisión tomada explícitamente al
 * empezar la Fase 9, para no bloquear el resto del testeo en conseguir
 * una cuenta). El test.skip de abajo lo salta automáticamente mientras
 * eso siga así; el código que sigue está escrito para ser correcto en
 * cuanto haya claves reales, siguiendo el patrón oficial de Stripe para
 * automatizar Payment Element con Playwright (iframe con
 * title="Secure payment input frame").
 *
 * Además de las claves, para que el webhook llegue de verdad en
 * desarrollo local hace falta `stripe listen --forward-to
 * localhost:8080/api/webhooks/stripe` corriendo aparte (Stripe no puede
 * llamar a "localhost" desde sus servidores) — ver docs/PAGOS.md.
 */
test.skip(!CLAVES_STRIPE_REALES_DISPONIBLES, MOTIVO_SIN_CLAVES_STRIPE)

let fixture: CatalogoSembrado
const sufijo = Date.now().toString(36)
const nombreProducto = `Lámpara E2E Pago Exitoso ${sufijo}`
const emailCuenta = `e2e-pago-exitoso-cuenta-${sufijo}@example.com`
let pedidoIdCreado: string | undefined
let carritoIdCreado: string | undefined

test.beforeAll(() => {
  fixture = sembrarCatalogo(nombreProducto, 3)
})

test.afterAll(async () => {
  if (pedidoIdCreado && carritoIdCreado) {
    await borrarPedidoDePrueba(pedidoIdCreado, carritoIdCreado)
  }
  await borrarCatalogoDePrueba(fixture.categoriaId)
  await borrarUsuario(emailCuenta)
})

test('completar el checkout con la tarjeta de prueba 4242 lleva a la confirmación como "pagado"', async ({ page }) => {
  await crearCuentaYIniciarSesion(page, emailCuenta)
  await page.getByLabel('Buscar').fill(nombreProducto)
  await page.locator('a[href^="/productos/"]', { hasText: nombreProducto }).click()
  await page.getByLabel('Variante').selectOption({ index: 1 })
  await page.getByRole('button', { name: 'Agregar al carrito' }).click()
  await expect(page.getByText('Agregado al carrito.')).toBeVisible()

  carritoIdCreado = (await page.evaluate(() => localStorage.getItem('ecommerce_carrito_id'))) ?? undefined

  await page.goto('/checkout')
  await page.getByLabel('Email de contacto').fill('e2e-pago-exitoso@example.com')
  await page.getByLabel('Nombre del destinatario').fill('Cliente E2E')
  await page.getByLabel('Dirección', { exact: false }).first().fill('Calle Falsa 123')
  await page.getByLabel('Ciudad').fill('Ciudad de Prueba')
  await page.getByLabel('País').fill('US')
  await page.getByRole('button', { name: 'Continuar al pago' }).click()

  // Payment Element de Stripe vive dentro de un iframe — patrón oficial
  // recomendado por Stripe para pruebas automatizadas.
  const marcoStripe = page.frameLocator('iframe[title="Secure payment input frame"]')
  await marcoStripe.locator('[placeholder="Card number"]').fill('4242424242424242')
  await marcoStripe.locator('[placeholder="MM / YY"]').fill('12/34')
  await marcoStripe.locator('[placeholder="CVC"]').fill('123')

  await page.getByRole('button', { name: 'Pagar' }).click()

  await expect(page).toHaveURL(/\/confirmacion\//)
  pedidoIdCreado = page.url().split('/confirmacion/')[1]

  // ConfirmacionPage sondea el estado real cada 3s hasta que el webhook
  // (asíncrono) confirme el pago — nunca asume éxito solo por haber
  // llegado a esta página (ver docs/PAGOS.md, regla 2).
  await expect(page.getByRole('heading', { name: '¡Pago confirmado!' })).toBeVisible({ timeout: 15_000 })

  const stock = await obtenerStock(fixture.varianteId)
  expect(stock.disponible).toBe(2) // 3 sembradas - 1 comprada
  expect(stock.reservado).toBe(0) // ya no "reservado": salió de verdad por la venta
})
