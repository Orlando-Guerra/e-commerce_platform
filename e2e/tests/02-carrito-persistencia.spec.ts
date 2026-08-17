import { expect, test } from '@playwright/test'
import { crearCuentaYIniciarSesion } from '../helpers/auth'
import { borrarCarrito, borrarCatalogoDePrueba, borrarUsuario } from '../helpers/db'
import { sembrarCatalogo, type CatalogoSembrado } from '../helpers/seed'

/**
 * Escenario 2 del plan original: se agrega un producto al carrito, se
 * recarga la página, y el carrito sigue ahí.
 *
 * Es la prueba de la decisión de diseño de la Fase 5: el carrito NO vive
 * en localStorage (solo su ID vive ahí, ver estado/carritoId.ts) — su
 * contenido real vive en el servidor. Recargar la página pierde todo el
 * estado de React, así que si el carrito "sobrevive" un F5 de verdad, es
 * porque el navegador volvió a pedírselo al backend con el ID guardado,
 * no porque React "recordara" nada.
 */
let fixture: CatalogoSembrado
const sufijo = Date.now().toString(36)
const nombreProducto = `Chaqueta E2E Persistencia ${sufijo}`
const emailCliente = `e2e-carrito-${sufijo}@example.com`
let carritoIdCreado: string | undefined

test.beforeAll(() => {
  fixture = sembrarCatalogo(nombreProducto, 5)
})

test.afterAll(async () => {
  if (carritoIdCreado) await borrarCarrito(carritoIdCreado)
  await borrarCatalogoDePrueba(fixture.categoriaId)
  await borrarUsuario(emailCliente)
})

test('agregar un producto al carrito y recargar la página conserva el contenido', async ({ page }) => {
  await crearCuentaYIniciarSesion(page, emailCliente)

  await page.getByLabel('Buscar').fill(nombreProducto)
  await page.locator('a[href^="/productos/"]', { hasText: nombreProducto }).click()

  await expect(page.getByRole('heading', { name: nombreProducto })).toBeVisible()
  await page.getByLabel('Variante').selectOption({ index: 1 })
  await page.getByLabel('Cantidad').fill('2')
  await page.getByRole('button', { name: 'Agregar al carrito' }).click()
  await expect(page.getByText('Agregado al carrito.')).toBeVisible()

  // El badge del header ya debería reflejar las 2 unidades agregadas,
  // sin necesidad de navegar a ningún otro lado.
  await expect(page.getByRole('link', { name: /Carrito/ })).toContainText('2')

  carritoIdCreado = (await page.evaluate(() => localStorage.getItem('ecommerce_carrito_id'))) ?? undefined
  expect(carritoIdCreado).toBeTruthy()

  // El input de cantidad de CarritoPage no tiene un <label> propio (solo
  // el de la página de detalle lo tiene) — se ubica por su tipo, ya que
  // esta prueba solo agrega un producto, así que es el único en la
  // página.
  const campoCantidad = page.locator('input[type="number"]')

  await page.goto('/carrito')
  await expect(page.getByText(nombreProducto)).toBeVisible()
  await expect(campoCantidad).toHaveValue('2')
  await expect(page.getByText('Total: $50.00')).toBeVisible()

  // El corazón de la prueba: recargar de verdad (no una navegación de
  // React Router) y comprobar que el carrito sigue mostrando lo mismo.
  await page.reload()
  await expect(page.getByText(nombreProducto)).toBeVisible()
  await expect(campoCantidad).toHaveValue('2')
  await expect(page.getByText('Total: $50.00')).toBeVisible()

  const carritoIdTrasRecargar = await page.evaluate(() => localStorage.getItem('ecommerce_carrito_id'))
  expect(carritoIdTrasRecargar).toBe(carritoIdCreado)
})
