package models

import (
	"time"
)

// RecomendacionAprovisionamiento representa una recomendación de aprovisionamiento
type RecomendacionAprovisionamiento struct {
	RecomendacionID     string            `json:"recomendacion_id" db:"recomendacion_id"`
	Tipo                TipoRecomendacion `json:"tipo" db:"tipo"`
	ProductoID          string            `json:"producto_id" db:"producto_id"`
	CantidadRecomendada int               `json:"cantidad_recomendada" db:"cantidad_recomendada"`
	ProveedorID         string            `json:"proveedor_id" db:"proveedor_id"`
	FechaRecomendacion  time.Time         `json:"fecha_recomendacion" db:"fecha_recomendacion"`
	Justificacion       string            `json:"justificacion" db:"justificacion"`
	CreatedAt           time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time         `json:"updated_at" db:"updated_at"`
}

// ValidarDisponibilidad valida la disponibilidad del producto
func (r *RecomendacionAprovisionamiento) ValidarDisponibilidad() bool {
	// Lógica de validación de disponibilidad
	// Por ahora retorna true, pero se puede implementar lógica más compleja
	return r.CantidadRecomendada > 0
}

// CalcularCostoEstimado calcula el costo estimado de la recomendación
func (r *RecomendacionAprovisionamiento) CalcularCostoEstimado(proveedor *ProveedorRecomendado) float64 {
	if proveedor == nil {
		return 0
	}
	return float64(r.CantidadRecomendada) * proveedor.CostoUnitario
}

// RecomendacionAprovisionamientoRequest representa la estructura para crear/actualizar una recomendación
type RecomendacionAprovisionamientoRequest struct {
	Tipo                TipoRecomendacion `json:"tipo" binding:"required"`
	ProductoID          string            `json:"producto_id" binding:"required"`
	CantidadRecomendada int               `json:"cantidad_recomendada" binding:"required,min=1"`
	ProveedorID         string            `json:"proveedor_id" binding:"required"`
	Justificacion       string            `json:"justificacion" binding:"required"`
}
