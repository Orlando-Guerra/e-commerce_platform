import { expect, test } from '@playwright/test'
import { registrar } from '../helpers/api'
import { borrarCatalogoDePrueba, borrarPedidoDePrueba, borrarUsuario, promoverAAdmin } from '../helpers/db'
import { sembrarPedidoPagado, type PedidoPagadoSembrado } from '../helpers/seed'

/**
 * Escenario 5 del plan original: un administrador inicia sesión, ve el
 * pedido nuevo, y le cambia el estado.
 *
 * El pedido de prueba se crea "pagado" directamente con
 * backend/cmd/e2eseed (ver ese archivo): sin claves reales de Stripe
 * (ver docs/PRUEBAS.md) no hay forma de que un pedido llegue a "pagado"
 * completando un pago real, y el panel de administración solo permite
 * cambiar el estado a mano a partir de "pagado" en adelante (nunca desde
 * "pendiente" — ver SIGUIENTE_ESTADO_MANUAL en AdminPedidosPage.tsx, que
 * refleja la misma regla de negocio del backend). Esta prueba SÍ se
 * puede verificar completa ahora mismo, a diferencia de los escenarios 3
 * y 4: lo que prueba es el panel de administración, no el cobro de
 * Stripe en sí.
 */
const sufijo = Date.now().toString(36)
const emailAdmin = `admin-e2e-${sufijo}@example.com`
const contrasenaAdmin = 'claveSeguraE2E123'

let pedido: PedidoPagadoSembrado

test.beforeAll(async () => {
  pedido = sembrarPedidoPagado()
  await registrar('Admin E2E', emailAdmin, contrasenaAdmin)
  await promoverAAdmin(emailAdmin)
})

test.afterAll(async () => {
  await borrarPedidoDePrueba(pedido.pedidoId, pedido.carritoId)
  await borrarCatalogoDePrueba(pedido.categoriaId)
  await borrarUsuario(emailAdmin)
})

test('el administrador inicia sesión, ve el pedido pagado y lo avanza a "preparando"', async ({ page }) => {
  await page.goto('/iniciar-sesion')
  await page.getByLabel('Email').fill(emailAdmin)
  await page.getByLabel('Contraseña').fill(contrasenaAdmin)
  await page.getByRole('button', { name: 'Entrar' }).click()

  // Tras iniciar sesión como administrador, el enlace "Administración"
  // aparece en el header (ProtegidoAdmin + el propio Layout, ver
  // componentes/Layout.tsx) — no aparece para un cliente normal.
  await page.getByRole('link', { name: 'Administración' }).click()
  // exact: true porque el header también tiene un enlace "Mis pedidos"
  // (cualquier cuenta autenticada lo ve) — sin esto, "Pedidos" hace
  // match parcial con los dos y Playwright se niega a elegir uno.
  await page.getByRole('link', { name: 'Pedidos', exact: true }).click()

  const fila = page.getByRole('row', { name: new RegExp(pedido.numeroPedido) })
  await expect(fila).toBeVisible()
  await expect(fila).toContainText('pagado')

  await fila.getByRole('button', { name: 'Marcar como preparando' }).click()

  await expect(fila).toContainText('preparando')
  await expect(fila.getByRole('button', { name: 'Marcar como enviado' })).toBeVisible()
})
