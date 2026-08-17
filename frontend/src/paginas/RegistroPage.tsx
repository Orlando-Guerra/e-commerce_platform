import { type FormEvent, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { MensajeError } from '../componentes/MensajeError'
import { useAuth } from '../estado/AuthContext'

export function RegistroPage() {
  const { registrar, cargando } = useAuth()
  const navigate = useNavigate()
  const [nombre, setNombre] = useState('')
  const [email, setEmail] = useState('')
  const [contrasena, setContrasena] = useState('')
  const [error, setError] = useState<unknown>(null)

  async function manejarSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    try {
      await registrar(nombre, email, contrasena)
      navigate('/')
    } catch (err) {
      setError(err)
    }
  }

  return (
    <div className="mx-auto flex max-w-sm flex-col gap-4 rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
      <h1 className="text-2xl font-bold tracking-tight text-slate-800">Crear cuenta</h1>
      <form onSubmit={manejarSubmit} className="flex flex-col gap-3">
        <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
          Nombre
          <input
            type="text"
            value={nombre}
            onChange={(e) => setNombre(e.target.value)}
            required
            className="rounded-lg border border-slate-300 px-3 py-2 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          />
        </label>
        <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
          Email
          <input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
            className="rounded-lg border border-slate-300 px-3 py-2 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          />
        </label>
        <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
          Contraseña (mínimo 8 caracteres)
          <input
            type="password"
            value={contrasena}
            onChange={(e) => setContrasena(e.target.value)}
            minLength={8}
            required
            className="rounded-lg border border-slate-300 px-3 py-2 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          />
        </label>

        {error !== null && <MensajeError error={error} />}

        <button
          type="submit"
          disabled={cargando}
          className="rounded-lg bg-slate-900 px-4 py-2 text-white shadow-sm transition-all hover:bg-slate-700 hover:shadow-md disabled:opacity-50 disabled:shadow-none"
        >
          {cargando ? 'Creando cuenta…' : 'Crear cuenta'}
        </button>
      </form>
      <p className="text-sm text-slate-500">
        ¿Ya tienes cuenta?{' '}
        <Link to="/iniciar-sesion" className="font-medium text-slate-700 underline-offset-2 hover:underline">
          Inicia sesión
        </Link>
      </p>
    </div>
  )
}
