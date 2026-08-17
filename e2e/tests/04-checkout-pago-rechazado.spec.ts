import { expect, test } from '@playwright/test'
import { crearCuentaYIniciarSesion } from '../helpers/auth'
import { borrarCatalogoDePrueba, borrarPedidoDePrueba, borrarUsuario, obtenerPedidoMasRecientePorEmail, obtenerStock } from '../helpers/db'
import { sembrarCatalogo, type CatalogoSembrado } from '../helpers/seed'
import { CLAVES_STRIPE_REALES_DISPONIBLES, MOTIVO_SIN_CLAVES_STRIPE } from '../helpers/stripe'

/**
 * Escenario 4 del plan original: un checkout con una tarjeta rechazada
 * muestra un error. Igual que el escenario 3 (ver ese archivo), no se
 * pudo ejecutar contra Stripe real todavía — se salta automáticamente
 * sin claves reales configuradas.
 *
 * Tarjeta 4000 0000 0000 0002: el número de prueba OFICIAL de Stripe
 * para "la tarjeta es rechazada" (generic_decline) — nunca hace ningún
 * cobro real, ni siquiera con una cuenta en modo test conectada a datos
 * reales.
 *
 * Una aclaración importante sobre lo que se puede afirmar aquí: el plan
 * original decía "...y el stock se libera". Eso NO es lo que hace el
 * sistema (y es el comportamiento correcto, ya probado en
 * aplicacion/procesar_webhook_mock_test.go —
 * TestProcesarWebhook_PagoFallido_PedidoSiguePendiente): un pago
 * rechazado deja el pedido "pendiente" con su stock TODAVÍA reservado,
 * por si el cliente quiere reintentar con otra tarjeta en los próximos
 * minutos. El stock solo se libera cuando la reserva de 15 minutos vence
 * de verdad (job de la Fase 6) — liberarlo de inmediato en el primer
 * rechazo sería peor experiencia, no mejor. Esta prueba verifica el
 * comportamiento REAL: error visible al usuario, pedido sigue
 * "pendiente", stock sigue reservado (no disponible).
 */
test.skip(!CLAVES_STRIPE_REALES_DISPONIBLES, MOTIVO_SIN_CLAVES_STRIPE)

let fixture: CatalogoSembrado
const sufijo = Date.now().toString(36)
const nombreProducto = `Reloj E2E Pago Rechazado ${sufijo}`
const emailCuenta = `e2e-pago-rechazado-cuenta-${sufijo}@example.com`
const emailContacto = `e2e-pago-rechazado-${sufijo}@example.com`
let carritoIdCreado: string | undefined

test.beforeAll(() => {
  fixture = sembrarCatalogo(nombreProducto, 3)
})

test.afterAll(async () => {
  const pedido = await obtenerPedidoMasRecientePorEmail(emailContacto)
  if (pedido && carritoIdCreado) {
    await borrarPedidoDePrueba(pedido.id, carritoIdCreado)
  }
  await borrarCatalogoDePrueba(fixture.categoriaId)
  await borrarUsuario(emailCuenta)
})

test('una tarjeta rechazada muestra un error y NO marca el pedido como pagado', async ({ page }) => {
  await crearCuentaYIniciarSesion(page, emailCuenta)
  await page.getByLabel('Buscar').fill(nombreProducto)
  await page.locator('a[href^="/productos/"]', { hasText: nombreProducto }).click()
  await page.getByLabel('Variante').selectOption({ index: 1 })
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

  const marcoStripe = page.frameLocator('iframe[title="Secure payment input frame"]')
  await marcoStripe.locator('[placeholder="Card number"]').fill('4000000000000002')
  await marcoStripe.locator('[placeholder="MM / YY"]').fill('12/34')
  await marcoStripe.locator('[placeholder="CVC"]').fill('123')

  await page.getByRole('button', { name: 'Pagar' }).click()

  // Stripe rechaza la tarjeta EN el propio formulario (antes de
  // redirigir a ningún lado): el error aparece ahí mismo, en la página
  // de pago, no en /confirmacion.
  await expect(page.locator('text=declined').or(page.locator('text=rechaz'))).toBeVisible({ timeout: 15_000 })
  await expect(page).not.toHaveURL(/\/confirmacion\//)

  // El pedido se creó igualmente en el paso 1 del checkout (antes de
  // llegar a Stripe, ver aplicacion/checkout.go) — sigue "pendiente" con
  // su stock reservado, esperando a que el cliente reintente o a que la
  // reserva de 15 minutos venza.
  const pedido = await obtenerPedidoMasRecientePorEmail(emailContacto)
  expect(pedido?.estado).toBe('pendiente')

  const stock = await obtenerStock(fixture.varianteId)
  expect(stock.disponible).toBe(2) // sigue reservada la unidad del intento rechazado
  expect(stock.reservado).toBe(1)
})
