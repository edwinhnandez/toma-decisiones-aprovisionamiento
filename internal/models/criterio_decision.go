package models

import (
	"time"
)

// CriterioDecision representa un criterio para la toma de decisiones
type CriterioDecision struct {
	CriterioID  string       `json:"criterio_id" db:"criterio_id"`
	Tipo        TipoCriterio `json:"tipo" db:"tipo"`
	Peso        float64      `json:"peso" db:"peso"`
	Valor       float64      `json:"valor" db:"valor"`
	Descripcion string       `json:"descripcion" db:"descripcion"`
	CreatedAt   time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at" db:"updated_at"`
}

// CalcularPuntuacion calcula la puntuación del criterio
func (c *CriterioDecision) CalcularPuntuacion() float64 {
	return c.Valor * c.Peso
}

// CriterioDecisionRequest representa la estructura para crear/actualizar un criterio
type CriterioDecisionRequest struct {
	Tipo        TipoCriterio `json:"tipo" binding:"required"`
	Peso        float64      `json:"peso" binding:"required,min=0,max=1"`
	Valor       float64      `json:"valor" binding:"required,min=0"`
	Descripcion string       `json:"descripcion" binding:"required"`
}
