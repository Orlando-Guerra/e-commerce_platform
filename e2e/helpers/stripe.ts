import fs from 'fs'
import path from 'path'
import dotenv from 'dotenv'

function leerEnvSiExiste(ruta: string): Record<string, string> {
  if (!fs.existsSync(ruta)) return {}
  return dotenv.parse(fs.readFileSync(ruta))
}

const backendEnv = leerEnvSiExiste(path.resolve(__dirname, '../../backend/.env'))
// El frontend usa .env.local (ver frontend/.env.example) para no subir
// claves a git; si no existe, no hay claves reales configuradas.
const frontendEnv = leerEnvSiExiste(path.resolve(__dirname, '../../frontend/.env.local'))

function esValorReal(valor: string | undefined): boolean {
  return !!valor && !valor.includes('reemplazar')
}

/**
 * true solo si backend/.env y frontend/.env.local tienen claves de
 * Stripe que NO son el valor de ejemplo ("...reemplazar"). Ver
 * docs/PRUEBAS.md: sin esto en true, los escenarios de checkout con
 * tarjeta real (aprobada o rechazada) no pueden completarse — Stripe
 * respondería con un error de autenticación antes de llegar siquiera a
 * mostrar el formulario de tarjeta.
 */
export const CLAVES_STRIPE_REALES_DISPONIBLES =
  esValorReal(backendEnv.STRIPE_SECRET_KEY) && esValorReal(frontendEnv.VITE_STRIPE_PUBLISHABLE_KEY)

export const MOTIVO_SIN_CLAVES_STRIPE =
  'Requiere STRIPE_SECRET_KEY (backend/.env) y VITE_STRIPE_PUBLISHABLE_KEY (frontend/.env.local) reales de una cuenta de Stripe en modo test — ver docs/PRUEBAS.md.'
