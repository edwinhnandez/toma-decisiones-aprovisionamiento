package models

import (
	"time"
)

// ProveedorRecomendado representa un proveedor recomendado
type ProveedorRecomendado struct {
	ProveedorID       string    `json:"proveedor_id" db:"proveedor_id"`
	Puntuacion        int       `json:"puntuacion" db:"puntuacion"`
	CostoUnitario     float64   `json:"costo_unitario" db:"costo_unitario"`
	TiempoEntregaDias int       `json:"tiempo_entrega_dias" db:"tiempo_entrega_dias"`
	Confiabilidad     float64   `json:"confiabilidad" db:"confiabilidad"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time `json:"updated_at" db:"updated_at"`
}

// CalcularScoreTotal calcula el score total del proveedor
func (p *ProveedorRecomendado) CalcularScoreTotal() float64 {
	// Fórmula simple para calcular el score total
	// Se puede ajustar según los criterios de negocio
	score := float64(p.Puntuacion) * p.Confiabilidad
	if p.CostoUnitario > 0 {
		score = score / p.CostoUnitario
	}
	if p.TiempoEntregaDias > 0 {
		score = score / float64(p.TiempoEntregaDias)
	}
	return score
}

// ProveedorRecomendadoRequest representa la estructura para crear/actualizar un proveedor
type ProveedorRecomendadoRequest struct {
	Puntuacion        int     `json:"puntuacion" binding:"required,min=1,max=100"`
	CostoUnitario     float64 `json:"costo_unitario" binding:"required,min=0"`
	TiempoEntregaDias int     `json:"tiempo_entrega_dias" binding:"required,min=1"`
	Confiabilidad     float64 `json:"confiabilidad" binding:"required,min=0,max=1"`
}
