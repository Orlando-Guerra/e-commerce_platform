/**
 * Códigos telefónicos de país para el selector del checkout. Venezuela
 * va primero porque es el país por defecto de la tienda — el resto,
 * alfabético.
 */
export interface PaisTelefono {
  iso: string
  nombre: string
  codigo: string
}

export const PAISES_TELEFONO: PaisTelefono[] = [
  { iso: 'VE', nombre: 'Venezuela', codigo: '+58' },
  { iso: 'AR', nombre: 'Argentina', codigo: '+54' },
  { iso: 'BO', nombre: 'Bolivia', codigo: '+591' },
  { iso: 'BR', nombre: 'Brasil', codigo: '+55' },
  { iso: 'CL', nombre: 'Chile', codigo: '+56' },
  { iso: 'CO', nombre: 'Colombia', codigo: '+57' },
  { iso: 'CR', nombre: 'Costa Rica', codigo: '+506' },
  { iso: 'EC', nombre: 'Ecuador', codigo: '+593' },
  { iso: 'SV', nombre: 'El Salvador', codigo: '+503' },
  { iso: 'ES', nombre: 'España', codigo: '+34' },
  { iso: 'US', nombre: 'Estados Unidos', codigo: '+1' },
  { iso: 'GT', nombre: 'Guatemala', codigo: '+502' },
  { iso: 'HN', nombre: 'Honduras', codigo: '+504' },
  { iso: 'MX', nombre: 'México', codigo: '+52' },
  { iso: 'NI', nombre: 'Nicaragua', codigo: '+505' },
  { iso: 'PA', nombre: 'Panamá', codigo: '+507' },
  { iso: 'PY', nombre: 'Paraguay', codigo: '+595' },
  { iso: 'PE', nombre: 'Perú', codigo: '+51' },
  { iso: 'DO', nombre: 'República Dominicana', codigo: '+1' },
  { iso: 'UY', nombre: 'Uruguay', codigo: '+598' },
]

export const PAIS_TELEFONO_POR_DEFECTO = PAISES_TELEFONO[0]
