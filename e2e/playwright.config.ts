import { defineConfig, devices } from '@playwright/test'

/**
 * Configuración de las pruebas end-to-end (Fase 9, ver docs/PRUEBAS.md).
 *
 * A diferencia de los tests de Vitest (que renderizan componentes React
 * en memoria, con fetch simulado) y de los tests de integración de Go
 * (que llaman al backend real pero no abren un navegador), estas pruebas
 * abren un navegador Chromium DE VERDAD y hacen clic en botones reales,
 * contra el frontend Y el backend corriendo de verdad — es el nivel más
 * alto (y más lento y más frágil) de la pirámide de pruebas del proyecto,
 * así que hay deliberadamente solo un puñado de escenarios completos, no
 * decenas de casos sueltos.
 *
 * Requiere, antes de correr `npm run test` en esta carpeta:
 *   - Postgres levantado (`make up`) con el catálogo sembrado (`make seed`)
 *   - El backend corriendo (`make be-run`), escuchando en :8080
 * El frontend (:5173) lo arranca este archivo automáticamente si no está
 * ya corriendo (ver "webServer" más abajo).
 */
export default defineConfig({
  testDir: './tests',

  // Todos los tests comparten la MISMA base de datos Postgres real (no
  // una de prueba aislada por test) — correr varios a la vez podría
  // hacer que, por ejemplo, dos checkouts compitan por el stock de un
  // producto sembrado por otro test que todavía no terminó. Un solo
  // worker es la forma más simple de evitarlo sin tener que aislar cada
  // test en su propia base de datos, algo que no vale la pena para un
  // proyecto de aprendizaje con un puñado de escenarios.
  fullyParallel: false,
  workers: 1,
  retries: 0,

  reporter: [['html', { open: 'never' }], ['list']],

  use: {
    baseURL: process.env.E2E_BASE_URL ?? 'http://localhost:5173',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },

  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],

  // Arranca el frontend automáticamente si no está corriendo ya
  // (reuseExistingServer: true evita un segundo "npm run dev" si ya lo
  // tienes abierto en otra terminal durante el desarrollo). El backend
  // NO se arranca aquí a propósito: necesita Postgres levantado primero,
  // y orquestar eso desde Playwright sería más complicado que pedirle al
  // desarrollador que lo tenga corriendo (ver docs/PRUEBAS.md).
  webServer: {
    command: 'npm run dev',
    cwd: '../frontend',
    url: 'http://localhost:5173',
    reuseExistingServer: true,
    timeout: 60_000,
  },
})
