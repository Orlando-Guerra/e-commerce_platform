package dto

import "ecommerce/backend/internal/dominio/entidades"

type ItemCarritoResponse struct {
	VarianteID string `json:"variante_id"`
	Cantidad   int    `json:"cantidad"`
}

type CarritoResponse struct {
	ID    string                `json:"id"`
	Items []ItemCarritoResponse `json:"items"`
}

func DesdeCarrito(c entidades.Carrito) CarritoResponse {
	items := make([]ItemCarritoResponse, len(c.Items))
	for i, item := range c.Items {
		items[i] = ItemCarritoResponse{VarianteID: string(item.VarianteID), Cantidad: item.Cantidad}
	}
	return CarritoResponse{ID: string(c.ID), Items: items}
}

// AgregarItemRequest es el cuerpo de POST /api/carrito/{id}/items.
type AgregarItemRequest struct {
	VarianteID string `json:"variante_id"`
	Cantidad   int    `json:"cantidad"`
}

// ActualizarCantidadRequest es el cuerpo de PUT
// /api/carrito/{id}/items/{varianteId}.
type ActualizarCantidadRequest struct {
	Cantidad int `json:"cantidad"`
}
