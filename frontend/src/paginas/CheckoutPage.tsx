import { Elements, PaymentElement, useElements, useStripe } from '@stripe/react-stripe-js'
import { type FormEvent, useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { stripePromise } from '../api/stripe'
import { MensajeError } from '../componentes/MensajeError'
import type { DireccionEnvioDTO } from '../api/tipos'
import { useCarritoIdContext } from '../estado/CarritoIdContext'
import { PAIS_TELEFONO_POR_DEFECTO, PAISES_TELEFONO } from '../estado/paises'
import { useCarrito } from '../hooks/useCarrito'
import { useIniciarCheckout } from '../hooks/useCheckout'

/**
 * El backend antepone "simulado_" al cliente_secreto cuando no hay una
 * cuenta real de Stripe configurada (ver
 * infraestructura/pagos/simulada.go): en ese caso, el pedido YA quedó
 * marcado como pagado al responder este mismo POST /api/checkout — no
 * hay ningún formulario de tarjeta que mostrar, ni nada que confirmar en
 * el navegador.
 */
function esPagoSimulado(clienteSecreto: string): boolean {
  return clienteSecreto.startsWith('simulado_')
}

const DIRECCION_VACIA: DireccionEnvioDTO = {
  nombre_destinatario: '',
  linea1: '',
  linea2: '',
  ciudad: '',
  provincia: '',
  codigo_postal: '',
  pais: '',
  telefono: '',
}

/**
 * CheckoutPage tiene dos pasos:
 *  1. "datos": el formulario de contacto y envío. Al enviarlo, se llama a
 *     POST /api/checkout — el backend recalcula el total desde la base de
 *     datos, reserva el stock, y crea el PaymentIntent en Stripe (Fase 5).
 *  2. "pago": con el `cliente_secreto` que devolvió el paso 1, se monta
 *     <Elements> de Stripe, que dibuja el formulario de tarjeta real.
 *
 * Los dos pasos son secuenciales a propósito: Stripe Elements necesita el
 * client secret de un PaymentIntent YA CREADO para poder renderizarse —
 * no se puede mostrar el formulario de pago antes de saber cuánto cobrar.
 */
export function CheckoutPage() {
  const { carritoId, carrito } = useCarrito()
  const { limpiarCarritoId } = useCarritoIdContext()
  const iniciarCheckout = useIniciarCheckout()
  const navigate = useNavigate()
  const [email, setEmail] = useState('')
  const [direccion, setDireccion] = useState<DireccionEnvioDTO>(DIRECCION_VACIA)
  const [isoPais, setIsoPais] = useState(PAIS_TELEFONO_POR_DEFECTO.iso)
  const [numeroTelefono, setNumeroTelefono] = useState('')

  function actualizarTelefono(iso: string, numero: string) {
    const codigo = PAISES_TELEFONO.find((p) => p.iso === iso)?.codigo ?? PAIS_TELEFONO_POR_DEFECTO.codigo
    setDireccion((actual) => ({ ...actual, telefono: numero ? `${codigo} ${numero}` : '' }))
  }

  async function manejarSubmit(e: FormEvent) {
    e.preventDefault()
    if (!carritoId) return
    iniciarCheckout.mutate({ carrito_id: carritoId, email_contacto: email, direccion_envio: direccion })
  }

  // En modo simulado no hay nada que mostrar en esta página: el pedido
  // ya quedó pagado en el mismo POST /api/checkout, así que se salta
  // directo a la confirmación en vez de montar <Elements> de Stripe.
  //
  // En los dos casos (simulado o no) se descarta el carrito usado: sus
  // productos ya se convirtieron en un Pedido — dejar la misma
  // referencia de carrito activa haría que "/carrito" siguiera
  // mostrando, después de pagar, lo mismo que ya se compró (ver
  // docs/CONTEXTO.md).
  useEffect(() => {
    if (iniciarCheckout.isSuccess && esPagoSimulado(iniciarCheckout.data.cliente_secreto)) {
      limpiarCarritoId()
      navigate(`/confirmacion/${iniciarCheckout.data.pedido.id}`)
    }
  }, [iniciarCheckout.isSuccess, iniciarCheckout.data, limpiarCarritoId, navigate])

  if (!carrito || carrito.items.length === 0) {
    return <p className="py-12 text-center text-slate-500">Tu carrito está vacío — agrega productos antes de pagar.</p>
  }

  if (iniciarCheckout.isSuccess && esPagoSimulado(iniciarCheckout.data.cliente_secreto)) {
    // Vista de transición mientras el useEffect de arriba navega a la
    // confirmación — dura un instante, pero evita el parpadeo de volver
    // a mostrar el formulario de datos ya enviado.
    return <p className="py-12 text-center text-slate-500">Pago simulado, confirmando pedido…</p>
  }

  if (iniciarCheckout.isSuccess) {
    return (
      <Elements stripe={stripePromise} options={{ clientSecret: iniciarCheckout.data.cliente_secreto }}>
        <FormularioPago pedidoId={iniciarCheckout.data.pedido.id} />
      </Elements>
    )
  }

  return (
    <div className="mx-auto max-w-lg rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
      <h1 className="mb-2 text-2xl font-bold tracking-tight text-slate-800">Datos de envío</h1>
      <p className="mb-6 rounded-lg border border-sky-200 bg-sky-50 px-4 py-3 text-sm text-sky-800">
        Modo simulado: la tienda todavía no tiene una cuenta real de
        Stripe configurada, así que no se te va a pedir ninguna tarjeta.
        Al continuar, el pedido se marca como pagado automáticamente
        (con el mismo código que procesaría un pago real) y llega el
        correo de confirmación — perfecto para probar el resto del
        sistema mientras tanto.
      </p>
      <form onSubmit={manejarSubmit} className="flex flex-col gap-3">
        <Campo etiqueta="Email de contacto" valor={email} onCambio={setEmail} tipo="email" requerido />
        <Campo
          etiqueta="Nombre del destinatario"
          valor={direccion.nombre_destinatario}
          onCambio={(v) => setDireccion({ ...direccion, nombre_destinatario: v })}
          requerido
        />
        <Campo
          etiqueta="Dirección"
          valor={direccion.linea1}
          onCambio={(v) => setDireccion({ ...direccion, linea1: v })}
          requerido
        />
        <Campo
          etiqueta="Dirección (línea 2, opcional)"
          valor={direccion.linea2}
          onCambio={(v) => setDireccion({ ...direccion, linea2: v })}
        />
        <div className="grid grid-cols-2 gap-3">
          <Campo
            etiqueta="Ciudad"
            valor={direccion.ciudad}
            onCambio={(v) => setDireccion({ ...direccion, ciudad: v })}
            requerido
          />
          <Campo
            etiqueta="Provincia/Estado"
            valor={direccion.provincia}
            onCambio={(v) => setDireccion({ ...direccion, provincia: v })}
          />
        </div>
        <div className="grid grid-cols-2 gap-3">
          <Campo
            etiqueta="Código postal"
            valor={direccion.codigo_postal}
            onCambio={(v) => setDireccion({ ...direccion, codigo_postal: v })}
          />
          <Campo
            etiqueta="País"
            valor={direccion.pais}
            onCambio={(v) => setDireccion({ ...direccion, pais: v })}
            requerido
          />
        </div>
        <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
          Teléfono
          <div className="flex gap-2">
            <select
              value={isoPais}
              onChange={(e) => {
                setIsoPais(e.target.value)
                actualizarTelefono(e.target.value, numeroTelefono)
              }}
              className="w-32 shrink-0 rounded-lg border border-slate-300 px-2 py-2 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
            >
              {PAISES_TELEFONO.map((pais) => (
                <option key={pais.iso} value={pais.iso}>
                  {pais.nombre} ({pais.codigo})
                </option>
              ))}
            </select>
            <input
              type="tel"
              value={numeroTelefono}
              onChange={(e) => {
                setNumeroTelefono(e.target.value)
                actualizarTelefono(isoPais, e.target.value)
              }}
              placeholder="4121234567"
              className="w-full rounded-lg border border-slate-300 px-3 py-2 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
            />
          </div>
        </label>

        {iniciarCheckout.isError && <MensajeError error={iniciarCheckout.error} />}

        <button
          type="submit"
          disabled={iniciarCheckout.isPending}
          className="mt-2 rounded-lg bg-slate-900 px-4 py-2 text-white shadow-sm transition-all hover:bg-slate-700 hover:shadow-md disabled:opacity-50 disabled:shadow-none"
        >
          {iniciarCheckout.isPending ? 'Procesando…' : 'Continuar al pago'}
        </button>
      </form>
    </div>
  )
}

function Campo({
  etiqueta,
  valor,
  onCambio,
  tipo = 'text',
  requerido = false,
}: {
  etiqueta: string
  valor: string
  onCambio: (v: string) => void
  tipo?: string
  requerido?: boolean
}) {
  return (
    <label className="flex flex-col gap-1 text-sm font-medium text-slate-600">
      {etiqueta}
      <input
        type={tipo}
        value={valor}
        onChange={(e) => onCambio(e.target.value)}
        required={requerido}
        className="rounded-lg border border-slate-300 px-3 py-2 font-normal text-slate-800 outline-none transition focus:border-slate-400 focus:ring-2 focus:ring-slate-200"
      />
    </label>
  )
}

/**
 * FormularioPago vive DENTRO de <Elements>, porque useStripe/useElements
 * solo funcionan dentro de ese contexto — es por lo que este componente
 * está separado de CheckoutPage en vez de vivir en el mismo componente.
 */
function FormularioPago({ pedidoId }: { pedidoId: string }) {
  const stripe = useStripe()
  const elements = useElements()
  const navigate = useNavigate()
  const { limpiarCarritoId } = useCarritoIdContext()
  const [error, setError] = useState('')
  const [procesando, setProcesando] = useState(false)

  async function manejarSubmit(e: FormEvent) {
    e.preventDefault()
    if (!stripe || !elements) return

    setProcesando(true)
    setError('')

    // redirect: 'if_required' evita el salto de página completo a menos
    // que el método de pago elegido lo necesite de verdad (algunos
    // métodos, como ciertas billeteras, sí requieren autenticación fuera
    // del sitio) — para una tarjeta normal, el resultado vuelve aquí
    // mismo, sin recargar la página.
    const { error: errorConfirmacion } = await stripe.confirmPayment({
      elements,
      redirect: 'if_required',
    })

    if (errorConfirmacion) {
      setError(errorConfirmacion.message ?? 'No se pudo procesar el pago.')
      setProcesando(false)
      return
    }

    // IMPORTANTE: llegar aquí significa que Stripe aceptó la tarjeta en
    // el navegador, NO que el pedido ya está "pagado" — eso solo lo
    // decide el webhook (ver docs/PAGOS.md, regla 2). La página de
    // confirmación consulta el estado REAL al backend, no asume nada por
    // haber llegado hasta aquí.
    //
    // El carrito sí se descarta ya: sus productos se convirtieron en
    // este pedido en el paso anterior, tenga éxito el webhook o no.
    limpiarCarritoId()
    navigate(`/confirmacion/${pedidoId}`)
  }

  return (
    <div className="mx-auto max-w-lg rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
      <h1 className="mb-6 text-2xl font-bold tracking-tight text-slate-800">Pago</h1>
      <form onSubmit={manejarSubmit} className="flex flex-col gap-4">
        <PaymentElement />
        {error && <MensajeError error={new Error(error)} />}
        <button
          type="submit"
          disabled={!stripe || procesando}
          className="rounded-lg bg-slate-900 px-4 py-2 text-white shadow-sm transition-all hover:bg-slate-700 hover:shadow-md disabled:opacity-50 disabled:shadow-none"
        >
          {procesando ? 'Procesando…' : 'Pagar'}
        </button>
      </form>
    </div>
  )
}
