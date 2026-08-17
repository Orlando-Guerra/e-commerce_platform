import { expect, test } from '@playwright/test'
import { borrarCatalogoDePrueba } from '../helpers/db'
import { sembrarCatalogo, type CatalogoSembrado } from '../helpers/seed'

/**
 * Escenario 1 del plan original: un visitante navega el catálogo, filtra
 * por categoría y busca por texto.
 *
 * Se crea un producto con un nombre único de prueba (en vez de asumir
 * cosas sobre el catálogo real de 100 productos sembrado desde
 * dummyjson.com en la Fase 5) para poder afirmar con certeza "aparece" o
 * "no aparece" sin depender de qué productos existan hoy en la base de
 * datos de desarrollo.
 */
let fixture: CatalogoSembrado
const sufijo = Date.now().toString(36)
const nombreProducto = `Bicicleta E2E Exclusiva ${sufijo}`

test.beforeAll(() => {
  fixture = sembrarCatalogo(nombreProducto, 5)
})

test.afterAll(async () => {
  await borrarCatalogoDePrueba(fixture.categoriaId)
})

test('el catálogo carga con productos visibles', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Catálogo' })).toBeVisible()
  // El catálogo real (Fase 5) tiene 100 productos sembrados — la primera
  // página nunca debería estar vacía.
  await expect(page.locator('a[href^="/productos/"]').first()).toBeVisible()
})

test('buscar por texto muestra solo los productos que coinciden', async ({ page }) => {
  await page.goto('/')
  await page.getByLabel('Buscar').fill(nombreProducto)

  const tarjeta = page.locator('a[href^="/productos/"]', { hasText: nombreProducto })
  await expect(tarjeta).toBeVisible()
  await expect(tarjeta).toContainText('Desde $25.00')
  await expect(tarjeta).toContainText('5 en stock')

  // Y ningún otro producto del catálogo real (que no contenga este texto
  // tan específico) debería seguir visible.
  await expect(page.locator('a[href^="/productos/"]')).toHaveCount(1)
})

test('filtrar por categoría muestra el producto de esa categoría', async ({ page }) => {
  await page.goto('/')
  // Se selecciona por el VALUE de la opción (el ID de la categoría, ver
  // CatalogoPage.tsx), no por su texto: el texto lo eligió el programa
  // de siembra (backend/cmd/e2eseed) con su propio sufijo aleatorio, que
  // este test no controla — el ID sí lo conocemos con certeza.
  await page.getByLabel('Categoría').selectOption({ value: fixture.categoriaId })

  await expect(page.locator('a[href^="/productos/"]', { hasText: nombreProducto })).toBeVisible()
})

test('buscar un texto que no existe muestra el mensaje de "sin resultados"', async ({ page }) => {
  await page.goto('/')
  await page.getByLabel('Buscar').fill('xyz-producto-que-nunca-existira-123')

  await expect(page.getByText('No se encontraron productos con estos filtros.')).toBeVisible()
})
