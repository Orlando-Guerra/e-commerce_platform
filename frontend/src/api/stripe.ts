import { loadStripe } from '@stripe/stripe-js'

/**
 * loadStripe se llama UNA sola vez a nivel de módulo, no dentro de un
 * componente — es la recomendación explícita de Stripe: abre la conexión
 * con sus servidores una vez y la reutiliza, en vez de crear una nueva
 * cada vez que un componente se vuelve a renderizar.
 *
 * La clave es PUBLICABLE (pk_test_...), no la secreta — está pensada para
 * vivir en el navegador; es la única clave de Stripe que puede estar en
 * el frontend (ver docs/PAGOS.md, regla 4).
 */
export const stripePromise = loadStripe(import.meta.env.VITE_STRIPE_PUBLISHABLE_KEY ?? '')
