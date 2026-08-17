import { expect, type Page } from '@playwright/test'
import { registrar } from './api'

/**
 * Crea una cuenta y la usa para iniciar sesión de verdad por la UI (no
 * solo por API): el carrito y el checkout exigen sesión iniciada (ver
 * docs/CONTEXTO.md — comprar como invitado ya no está permitido), así
 * que casi cualquier escenario que toque el carrito necesita esto antes.
 * Pasar por el formulario real de login, en vez de inyectar un token a
 * mano, también verifica de paso que el login funciona.
 */
export async function crearCuentaYIniciarSesion(
  page: Page,
  email: string,
  contrasena = 'claveSeguraE2E123',
): Promise<void> {
  await registrar('Cliente E2E', email, contrasena)
  await page.goto('/iniciar-sesion')
  await page.getByLabel('Email').fill(email)
  await page.getByLabel('Contraseña').fill(contrasena)
  await page.getByRole('button', { name: 'Entrar' }).click()
  await expect(page).toHaveURL('/')
}
