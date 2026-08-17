import { type FormEvent, useState } from 'react'
import { MensajeError } from '../componentes/MensajeError'
import { formatearPrecio } from '../estado/dinero'
import { useBuscarPedidoInvitado } from '../hooks/useCheckout'

/**
 * Página para que un comprador SIN CUENTA (invitado, decisión de la
 * Fase 0) consulte el estado de su pedido con solo el número y el email
 * que usó al comprar — sin necesitar iniciar sesión nunca.
 */
export function BuscarPedidoPage() {
  const [numero, setNumero] = useState('')
  const [email, setEmail] = useState('')
  const buscar = useBuscarPedidoInvitado()

  function manejarSubmit(e: FormEvent) {
    e.preventDefault()
    buscar.mutate({ numero, email })
  }

  return (
    <div className="mx-auto flex max-w-lg flex-col gap-6 rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
      <h1 className="text-2xl font-bold tracking-tight text-slate-800">Buscar mi pedido</h1>
      <form onSubmit={manejarSubmit} className="flex flex-col gap-3">
        <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
          Número de pedido
          <input
            type="text"
            value={numero}
            onChange={(e) => setNumero(e.target.value)}
            placeholder="PED-2026-XXXXXXXX"
            required
            className="rounded-lg border border-slate-300 px-3 py-2 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          />
        </label>
        <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
          Email usado en la compra
          <input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
            className="rounded-lg border border-slate-300 px-3 py-2 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
          />
        </label>
        <button
          type="submit"
          disabled={buscar.isPending}
          className="rounded-lg bg-slate-900 px-4 py-2 text-white shadow-sm transition-all hover:bg-slate-700 hover:shadow-md disabled:opacity-50 disabled:shadow-none"
        >
          {buscar.isPending ? 'Buscando…' : 'Buscar'}
        </button>
      </form>

      {buscar.isError && <MensajeError error={buscar.error} />}

      {buscar.isSuccess && (
        <div className="rounded-xl border border-slate-200 bg-slate-50 p-4 text-sm">
          <p>
            <strong className="text-slate-800">Estado:</strong> {buscar.data.estado}
          </p>
          <p>
            <strong className="text-slate-800">Total:</strong>{' '}
            <span className="font-semibold text-slate-900">{formatearPrecio(buscar.data.total_centavos)}</span>
          </p>
          <ul className="mt-2 flex flex-col gap-1">
            {buscar.data.lineas.map((linea) => (
              <li key={linea.variante_id}>
                {linea.cantidad}× {linea.nombre_producto}
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  )
}
