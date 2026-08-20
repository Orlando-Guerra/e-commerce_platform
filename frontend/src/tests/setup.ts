// Se ejecuta antes de cada archivo de test. Añade los matchers de
// jest-dom (toBeInTheDocument, toHaveTextContent, etc.) a Vitest.
import '@testing-library/jest-dom/vitest'

// jsdom no implementa matchMedia (sí existe en cualquier navegador real):
// SweetAlert2 lo usa para detectar el esquema de color, así que sin este
// polyfill cualquier alerta revienta en los tests.
if (!window.matchMedia) {
  window.matchMedia = (query: string) => ({
    matches: false,
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  })
}
