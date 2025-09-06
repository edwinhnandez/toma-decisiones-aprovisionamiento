package models

import (
	"time"
)

// TomaDecisionesAprovisionamiento representa la entidad principal para la toma de decisiones
type TomaDecisionesAprovisionamiento struct {
	DecisionID        string         `json:"decision_id" db:"decision_id"`
	CentroLogisticoID string         `json:"centro_logistico_id" db:"centro_logistico_id"`
	Estado            EstadoDecision `json:"estado" db:"estado"`
	FechaCreacion     time.Time      `json:"fecha_creacion" db:"fecha_creacion"`
	FechaEjecucion    *time.Time     `json:"fecha_ejecucion" db:"fecha_ejecucion"`
	Prioridad         Prioridad      `json:"prioridad" db:"prioridad"`
	CreatedAt         time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at" db:"updated_at"`

	// Relaciones
	CriteriosDecision       []CriterioDecision              `json:"criterios_decision,omitempty"`
	RecomendacionAprovision *RecomendacionAprovisionamiento `json:"recomendacion_aprovision,omitempty"`
	ItemsDecision           []ItemDecision                  `json:"items_decision,omitempty"`
	ResultadoEjecucion      *ResultadoEjecucion             `json:"resultado_ejecucion,omitempty"`
}

// CrearDecision crea una nueva decisión basada en una recomendación
func (t *TomaDecisionesAprovisionamiento) CrearDecision(recomendacion *RecomendacionAprovisionamiento) {
	t.RecomendacionAprovision = recomendacion
	t.Estado = EstadoDecisionPendiente
	t.FechaCreacion = time.Now()
}

// EvaluarRiesgos evalúa los riesgos asociados a la decisión
func (t *TomaDecisionesAprovisionamiento) EvaluarRiesgos() map[string]string {
	riesgos := make(map[string]string)

	// Evaluación básica de riesgos
	if t.Prioridad == PrioridadCritica {
		riesgos["prioridad"] = "ALTO - Decisión de prioridad crítica"
	}

	if t.RecomendacionAprovision != nil && t.RecomendacionAprovision.Tipo == TipoRecomendacionReabastecimientoUrgente {
		riesgos["urgencia"] = "MEDIO - Reabastecimiento urgente requerido"
	}

	if len(t.ItemsDecision) == 0 {
		riesgos["items"] = "ALTO - No hay items definidos para la decisión"
	}

	return riesgos
}

// ConfirmarDecision confirma la decisión
func (t *TomaDecisionesAprovisionamiento) ConfirmarDecision() {
	if t.Estado == EstadoDecisionPendiente {
		t.Estado = EstadoDecisionConfirmada
	}
}

// EjecutarDecision ejecuta la decisión
func (t *TomaDecisionesAprovisionamiento) EjecutarDecision() {
	if t.Estado == EstadoDecisionConfirmada {
		t.Estado = EstadoDecisionEjecutandose
		now := time.Now()
		t.FechaEjecucion = &now
	}
}

// CancelarDecision cancela la decisión con un motivo
func (t *TomaDecisionesAprovisionamiento) CancelarDecision(motivo string) {
	if t.Estado != EstadoDecisionCompletada {
		t.Estado = EstadoDecisionCancelada
		// Se podría agregar un campo para almacenar el motivo
	}
}

// NotificarStakeholders notifica a los stakeholders sobre el estado de la decisión
func (t *TomaDecisionesAprovisionamiento) NotificarStakeholders() string {
	mensaje := "Notificación de Decisión de Aprovisionamiento\n"
	mensaje += "ID: " + t.DecisionID + "\n"
	mensaje += "Estado: " + string(t.Estado) + "\n"
	mensaje += "Prioridad: " + string(t.Prioridad) + "\n"
	mensaje += "Centro Logístico: " + t.CentroLogisticoID + "\n"

	return mensaje
}

// TomaDecisionesRequest representa la estructura para crear/actualizar una decisión
type TomaDecisionesRequest struct {
	CentroLogisticoID string    `json:"centro_logistico_id" binding:"required"`
	Prioridad         Prioridad `json:"prioridad" binding:"required"`
}

// TomaDecisionesResponse representa la respuesta completa de una decisión
type TomaDecisionesResponse struct {
	*TomaDecisionesAprovisionamiento
	Riesgos map[string]string `json:"riesgos,omitempty"`
}
