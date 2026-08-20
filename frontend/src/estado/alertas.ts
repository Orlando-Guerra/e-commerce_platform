import Swal from 'sweetalert2'

/**
 * Punto único de configuración de SweetAlert2 para toda la app: los
 * mismos colores (slate-900, a juego con los botones del resto del
 * sitio) y el mismo estilo de toast en todos los mensajes, en vez de
 * repetir opciones en cada pantalla que muestra un error o confirmación.
 */
const swalToast = Swal.mixin({
  toast: true,
  position: 'top-end',
  timer: 3500,
  timerProgressBar: true,
  showConfirmButton: false,
  didOpen: (el) => {
    el.addEventListener('mouseenter', Swal.stopTimer)
    el.addEventListener('mouseleave', Swal.resumeTimer)
  },
})

export function alertaError(mensaje: string): void {
  swalToast.fire({ icon: 'error', title: mensaje })
}

export function alertaExito(mensaje: string): void {
  swalToast.fire({ icon: 'success', title: mensaje })
}
