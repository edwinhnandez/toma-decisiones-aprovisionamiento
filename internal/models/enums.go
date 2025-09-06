package models

// EstadoDecision representa el estado de una decisión
type EstadoDecision string

const (
	EstadoDecisionPendiente    EstadoDecision = "PENDIENTE"
	EstadoDecisionConfirmada   EstadoDecision = "CONFIRMADA"
	EstadoDecisionEjecutandose EstadoDecision = "EJECUTANDOSE"
	EstadoDecisionCompletada   EstadoDecision = "COMPLETADA"
	EstadoDecisionCancelada    EstadoDecision = "CANCELADA"
)

// TipoRecomendacion representa el tipo de recomendación
type TipoRecomendacion string

const (
	TipoRecomendacionReabastecimientoNormal  TipoRecomendacion = "REABASTECIMIENTO_NORMAL"
	TipoRecomendacionReabastecimientoUrgente TipoRecomendacion = "REABASTECIMIENTO_URGENTE"
	TipoRecomendacionPreventivo              TipoRecomendacion = "PREVENTIVO"
	TipoRecomendacionPorPromocion            TipoRecomendacion = "POR_PROMOCION"
)

// Prioridad representa la prioridad de una decisión
type Prioridad string

const (
	PrioridadBaja    Prioridad = "BAJA"
	PrioridadMedia   Prioridad = "MEDIA"
	PrioridadAlta    Prioridad = "ALTA"
	PrioridadCritica Prioridad = "CRITICA"
)

// EstadoEjecucion representa el estado de ejecución
type EstadoEjecucion string

const (
	EstadoEjecucionPendiente EstadoEjecucion = "PENDIENTE"
	EstadoEjecucionExitosa   EstadoEjecucion = "EXITOSA"
	EstadoEjecucionFallida   EstadoEjecucion = "FALLIDA"
	EstadoEjecucionParcial   EstadoEjecucion = "PARCIAL"
)

// TipoCriterio representa el tipo de criterio de decisión
type TipoCriterio string

const (
	TipoCriterioCosto          TipoCriterio = "COSTO"
	TipoCriterioTiempoEntrega  TipoCriterio = "TIEMPO_ENTREGA"
	TipoCriterioCalidad        TipoCriterio = "CALIDAD"
	TipoCriterioDisponibilidad TipoCriterio = "DISPONIBILIDAD"
	TipoCriterioConfiabilidad  TipoCriterio = "CONFIABILIDAD"
)
