package models

import (
	"time"
)

// ItemDecision representa un item de decisión
type ItemDecision struct {
	ItemID                string    `json:"item_id" db:"item_id"`
	ProductoID            string    `json:"producto_id" db:"producto_id"`
	Cantidad              int       `json:"cantidad" db:"cantidad"`
	UnidadMedida          string    `json:"unidad_medida" db:"unidad_medida"`
	ProveedorSeleccionado string    `json:"proveedor_seleccionado" db:"proveedor_seleccionado"`
	FechaEsperadaEntrega  time.Time `json:"fecha_esperada_entrega" db:"fecha_esperada_entrega"`
	CreatedAt             time.Time `json:"created_at" db:"created_at"`
	UpdatedAt             time.Time `json:"updated_at" db:"updated_at"`
}

// ActualizarCantidad actualiza la cantidad del item
func (i *ItemDecision) ActualizarCantidad(nuevaCantidad int) {
	if nuevaCantidad > 0 {
		i.Cantidad = nuevaCantidad
	}
}

// CambiarProveedor cambia el proveedor seleccionado
func (i *ItemDecision) CambiarProveedor(nuevoProveedor string) {
	if nuevoProveedor != "" {
		i.ProveedorSeleccionado = nuevoProveedor
	}
}

// ItemDecisionRequest representa la estructura para crear/actualizar un item de decisión
type ItemDecisionRequest struct {
	ProductoID            string    `json:"producto_id" binding:"required"`
	Cantidad              int       `json:"cantidad" binding:"required,min=1"`
	UnidadMedida          string    `json:"unidad_medida" binding:"required"`
	ProveedorSeleccionado string    `json:"proveedor_seleccionado" binding:"required"`
	FechaEsperadaEntrega  time.Time `json:"fecha_esperada_entrega" binding:"required"`
}
