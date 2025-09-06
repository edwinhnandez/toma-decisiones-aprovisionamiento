package models

import (
	"strings"
	"time"
)

// ResultadoEjecucion representa el resultado de la ejecución de una decisión
type ResultadoEjecucion struct {
	EjecucionID      string          `json:"ejecucion_id" db:"ejecucion_id"`
	Estado           EstadoEjecucion `json:"estado" db:"estado"`
	FechaInicio      time.Time       `json:"fecha_inicio" db:"fecha_inicio"`
	FechaFin         *time.Time      `json:"fecha_fin" db:"fecha_fin"`
	MensajeResultado string          `json:"mensaje_resultado" db:"mensaje_resultado"`
	Errores          []string        `json:"errores" db:"errores"`
	CreatedAt        time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at" db:"updated_at"`
}

// RegistrarExito registra una ejecución exitosa
func (r *ResultadoEjecucion) RegistrarExito() {
	r.Estado = EstadoEjecucionExitosa
	now := time.Now()
	r.FechaFin = &now
	r.MensajeResultado = "Ejecución completada exitosamente"
}

// RegistrarError registra un error en la ejecución
func (r *ResultadoEjecucion) RegistrarError(errorMsg string) {
	r.Errores = append(r.Errores, errorMsg)
	if r.Estado == EstadoEjecucionPendiente {
		r.Estado = EstadoEjecucionFallida
	} else {
		r.Estado = EstadoEjecucionParcial
	}
	now := time.Now()
	r.FechaFin = &now
}

// GenerarReporte genera un reporte de la ejecución
func (r *ResultadoEjecucion) GenerarReporte() string {
	reporte := strings.Builder{}
	reporte.WriteString("=== REPORTE DE EJECUCIÓN ===\n")
	reporte.WriteString("ID de Ejecución: " + r.EjecucionID + "\n")
	reporte.WriteString("Estado: " + string(r.Estado) + "\n")
	reporte.WriteString("Fecha de Inicio: " + r.FechaInicio.Format("2006-01-02 15:04:05") + "\n")

	if r.FechaFin != nil {
		reporte.WriteString("Fecha de Fin: " + r.FechaFin.Format("2006-01-02 15:04:05") + "\n")
	}

	reporte.WriteString("Mensaje: " + r.MensajeResultado + "\n")

	if len(r.Errores) > 0 {
		reporte.WriteString("Errores:\n")
		for i, err := range r.Errores {
			reporte.WriteString("  " + string(rune(i+1)) + ". " + err + "\n")
		}
	}

	return reporte.String()
}

// ResultadoEjecucionRequest representa la estructura para crear un resultado de ejecución
type ResultadoEjecucionRequest struct {
	MensajeResultado string `json:"mensaje_resultado" binding:"required"`
}
