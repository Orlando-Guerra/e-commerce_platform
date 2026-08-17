/**
 * Llamadas directas a la API REST del backend (sin pasar por el
 * navegador), usadas solo para PREPARAR el estado que un test necesita
 * antes de abrir la página (ej. "que exista una cuenta de administrador
 * con la que iniciar sesión") — nunca para reemplazar lo que el test en
 * sí debe verificar haciendo clic en la UI real.
 */
const API_URL = process.env.E2E_API_URL ?? 'http://localhost:8080'

export async function registrar(nombre: string, email: string, contrasena: string): Promise<void> {
  const resp = await fetch(`${API_URL}/api/auth/registro`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ nombre, email, contrasena }),
  })
  if (!resp.ok) {
    throw new Error(`registro de prueba falló: ${resp.status} ${await resp.text()}`)
  }
}
