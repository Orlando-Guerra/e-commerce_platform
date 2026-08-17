import { expect, test } from '@playwright/test'
import { crearCuentaYIniciarSesion } from '../helpers/auth'
import { borrarCarrito, borrarCatalogoDePrueba, borrarUsuario } from '../helpers/db'
import { sembrarCatalogo, type CatalogoSembrado } from '../helpers/seed'

/**
 * Regresión directa de un reporte real: (1) un visitante sin cuenta
 * podía agregar productos al carrito y pagar como invitado, y (2) al
 * registrarse/iniciar sesión con una cuenta nueva, aparecían productos
 * que en realidad venían de otra sesión en el mismo navegador. Las dos
 * cosas se decidieron explícitamente como comportamiento incorrecto (ver
 * docs/CONTEXTO.md): comprar exige cuenta, y cada cuenta tiene su propio
 * carrito, sin heredar nada de otra sesión del mismo navegador.
 */
let fixture: CatalogoSembrado
const sufijo = Date.now().toString(36)
const nombreProducto = `Gorra E2E Invitado ${sufijo}`
const emailCuentaA = `e2e-invitado-a-${sufijo}@example.com`
const emailCuentaB = `e2e-invitado-b-${sufijo}@example.com`
let carritoIdCuentaA: string | undefined

test.beforeAll(() => {
  fixture = sembrarCatalogo(nombreProducto, 5)
})

test.afterAll(async () => {
  if (carritoIdCuentaA) await borrarCarrito(carritoIdCuentaA)
  await borrarCatalogoDePrueba(fixture.categoriaId)
  await borrarUsuario(emailCuentaA)
  await borrarUsuario(emailCuentaB)
})

test('un visitante sin sesión no puede agregar al carrito ni entrar a pagar', async ({ page }) => {
  await page.goto('/')
  await page.getByLabel('Buscar').fill(nombreProducto)
  await page.locator('a[href^="/productos/"]', { hasText: nombreProducto }).click()
  await page.getByLabel('Variante').selectOption({ index: 1 })

  // El botón invita a iniciar sesión, no a comprar, y al hacer clic
  // redirige — nunca llega a llamar a la API de carrito.
  await page.getByRole('button', { name: 'Inicia sesión para comprar' }).click()
  await expect(page).toHaveURL(/\/iniciar-sesion/)

  // Navegar a mano a /carrito o /checkout tampoco funciona sin sesión.
  await page.goto('/carrito')
  await expect(page).toHaveURL(/\/iniciar-sesion/)
  await page.goto('/checkout')
  await expect(page).toHaveURL(/\/iniciar-sesion/)
})

test('el carrito de una cuenta no se mezcla con el de otra en el mismo navegador', async ({ page }) => {
  // Cuenta A: agrega un producto al carrito.
  await crearCuentaYIniciarSesion(page, emailCuentaA)
  await page.getByLabel('Buscar').fill(nombreProducto)
  await page.locator('a[href^="/productos/"]', { hasText: nombreProducto }).click()
  await page.getByLabel('Variante').selectOption({ index: 1 })
  await page.getByRole('button', { name: 'Agregar al carrito' }).click()
  await expect(page.getByText('Agregado al carrito.')).toBeVisible()
  carritoIdCuentaA = (await page.evaluate(() => localStorage.getItem('ecommerce_carrito_id'))) ?? undefined

  await page.goto('/carrito')
  await expect(page.getByText(nombreProducto)).toBeVisible()

  // Cuenta B inicia sesión en el MISMO navegador, SIN cerrar sesión de A
  // primero (el caso más exigente: nada obliga a pasar por "Salir").
  await crearCuentaYIniciarSesion(page, emailCuentaB)
  await page.goto('/carrito')

  // El carrito de B debe estar vacío — nunca debería ver el producto que
  // agregó A.
  await expect(page.getByText('Tu carrito está vacío.')).toBeVisible()
  await expect(page.getByText(nombreProducto)).not.toBeVisible()
})
