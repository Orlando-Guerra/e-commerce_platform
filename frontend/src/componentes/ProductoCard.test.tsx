import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { describe, expect, it } from 'vitest'
import { ProductoCard } from './ProductoCard'
import type { ProductoResponse } from '../api/tipos'

function productoBase(sobrescribir: Partial<ProductoResponse> = {}): ProductoResponse {
  return {
    id: 'prod-1',
    categoria_id: 'cat-1',
    nombre: 'Camiseta de prueba',
    descripcion: 'desc',
    imagen_url: '',
    variantes: [],
    ...sobrescribir,
  }
}

function renderCard(producto: ProductoResponse) {
  return render(
    <MemoryRouter>
      <ProductoCard producto={producto} />
    </MemoryRouter>,
  )
}

describe('ProductoCard', () => {
  it('muestra el precio de la variante más barata, con el prefijo "Desde"', () => {
    renderCard(
      productoBase({
        variantes: [
          { id: 'v1', sku: 'A', talla: 'M', color: 'Azul', precio_centavos: 2500, stock_disponible: 3 },
          { id: 'v2', sku: 'B', talla: 'L', color: 'Rojo', precio_centavos: 1999, stock_disponible: 5 },
        ],
      }),
    )
    expect(screen.getByText('Desde $19.99')).toBeInTheDocument()
  })

  it('suma el stock de todas las variantes', () => {
    renderCard(
      productoBase({
        variantes: [
          { id: 'v1', sku: 'A', talla: 'M', color: 'Azul', precio_centavos: 1000, stock_disponible: 3 },
          { id: 'v2', sku: 'B', talla: 'L', color: 'Rojo', precio_centavos: 1000, stock_disponible: 5 },
        ],
      }),
    )
    expect(screen.getByText('8 en stock')).toBeInTheDocument()
  })

  it('muestra "Sin variantes" cuando el producto no tiene ninguna', () => {
    renderCard(productoBase({ variantes: [] }))
    expect(screen.getByText('Sin variantes')).toBeInTheDocument()
  })

  it('muestra "Agotado" cuando el stock total es cero', () => {
    renderCard(
      productoBase({
        variantes: [{ id: 'v1', sku: 'A', talla: 'M', color: 'Azul', precio_centavos: 1000, stock_disponible: 0 }],
      }),
    )
    expect(screen.getByText('Agotado')).toBeInTheDocument()
  })

  it('enlaza a la página de detalle del producto', () => {
    renderCard(productoBase({ id: 'prod-42' }))
    expect(screen.getByRole('link')).toHaveAttribute('href', '/productos/prod-42')
  })
})
