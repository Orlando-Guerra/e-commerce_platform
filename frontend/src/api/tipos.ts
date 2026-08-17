/**
 * Tipos que reflejan EXACTAMENTE los DTOs del backend
 * (backend/internal/api/dto/*.go). Cada campo, cada nombre en snake_case,
 * cada opcionalidad, se copia tal cual del lado Go — este archivo es el
 * "contrato" escrito en TypeScript de lo que la API realmente envía y
 * espera recibir.
 *
 * Por qué esto importa: sin tipos que reflejen la API real, un error de
 * "renombraron un campo en el backend" solo se nota en producción, cuando
 * algo en pantalla sale `undefined`. Con estos tipos, el mismo error lo
 * marca el compilador de TypeScript en el momento de escribir el código.
 */

// ---------- Comunes ----------

export interface ErrorResponse {
  error: string
}

export type Rol = 'cliente' | 'administrador'

export type EstadoPedido =
  | 'pendiente'
  | 'pagado'
  | 'preparando'
  | 'enviado'
  | 'entregado'
  | 'cancelado'
  | 'reembolsado'

// ---------- Auth ----------

export interface RegistroRequest {
  nombre: string
  email: string
  contrasena: string
}

export interface LoginRequest {
  email: string
  contrasena: string
}

export interface UsuarioResponse {
  id: string
  nombre: string
  email: string
  rol: Rol
}

export interface LoginResponse {
  token: string
  usuario: UsuarioResponse
}

// ---------- Catálogo ----------

export interface CategoriaResponse {
  id: string
  nombre: string
  slug: string
  descripcion: string
}

export interface CategoriaRequest {
  nombre: string
  slug: string
  descripcion: string
}

export interface VarianteResponse {
  id: string
  sku: string
  talla: string
  color: string
  precio_centavos: number
  stock_disponible: number
}

export interface VarianteRequest {
  /** vacío = variante nueva; no vacío = editar conservando su historial de stock */
  id: string
  sku: string
  talla: string
  color: string
  precio_centavos: number
}

export interface ProductoResponse {
  id: string
  categoria_id: string
  nombre: string
  descripcion: string
  imagen_url: string
  variantes: VarianteResponse[]
}

export interface ProductoRequest {
  categoria_id: string
  nombre: string
  descripcion: string
  imagen_url: string
  variantes: VarianteRequest[]
}

export interface PaginaProductosResponse {
  productos: ProductoResponse[]
  /** vacío = no hay más páginas */
  cursor_siguiente: string
}

export interface VarianteDetalleResponse {
  id: string
  producto_id: string
  nombre_producto: string
  imagen_url: string
  sku: string
  talla: string
  color: string
  precio_centavos: number
  stock_disponible: number
}

export interface FiltroProductos {
  categoriaId?: string
  precioMin?: number
  precioMax?: number
  busqueda?: string
  cursor?: string
  limite?: number
}

// ---------- Carrito ----------

export interface ItemCarritoResponse {
  variante_id: string
  cantidad: number
}

export interface CarritoResponse {
  id: string
  items: ItemCarritoResponse[]
}

export interface AgregarItemRequest {
  variante_id: string
  cantidad: number
}

export interface ActualizarCantidadRequest {
  cantidad: number
}

// ---------- Pedidos y checkout ----------

export interface DireccionEnvioDTO {
  nombre_destinatario: string
  linea1: string
  linea2: string
  ciudad: string
  provincia: string
  codigo_postal: string
  pais: string
  telefono: string
}

export interface LineaPedidoResponse {
  variante_id: string
  nombre_producto: string
  descripcion_variante: string
  sku: string
  precio_unitario_centavos: number
  cantidad: number
}

export interface PedidoResponse {
  id: string
  numero_pedido: string
  email_contacto: string
  direccion_envio: DireccionEnvioDTO
  estado: EstadoPedido
  total_centavos: number
  lineas: LineaPedidoResponse[]
  creado_en: string
}

export interface IniciarCheckoutRequest {
  carrito_id: string
  email_contacto: string
  direccion_envio: DireccionEnvioDTO
}

export interface IniciarCheckoutResponse {
  pedido: PedidoResponse
  cliente_secreto: string
}

// ---------- Administración de pedidos ----------

export interface PaginaPedidosResponse {
  pedidos: PedidoResponse[]
  cursor_siguiente: string
}

export interface FiltroPedidos {
  estado?: EstadoPedido
  desde?: string // "AAAA-MM-DD"
  hasta?: string // "AAAA-MM-DD"
  cursor?: string
  limite?: number
}

/** Los únicos estados a los que un admin puede mover un pedido a mano — ver docs/PAGOS.md. */
export const ESTADOS_CAMBIABLES_MANUALMENTE: EstadoPedido[] = ['preparando', 'enviado', 'entregado']
