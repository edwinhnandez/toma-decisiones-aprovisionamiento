package handler

import (
	"net/http"

	"toma-decisiones-aprovisionamiento/internal/models"
	"toma-decisiones-aprovisionamiento/internal/service"

	"github.com/gin-gonic/gin"
)

// TomaDecisionesHandler maneja las peticiones HTTP para toma de decisiones
type TomaDecisionesHandler struct {
	service *service.TomaDecisionesService
}

// NewTomaDecisionesHandler crea una nueva instancia del handler
func NewTomaDecisionesHandler(service *service.TomaDecisionesService) *TomaDecisionesHandler {
	return &TomaDecisionesHandler{service: service}
}

// CreateDecision crea una nueva decisión
func (h *TomaDecisionesHandler) CreateDecision(c *gin.Context) {
	var req models.TomaDecisionesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	decision, err := h.service.CreateDecision(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Decisión creada exitosamente",
		"data":    decision,
	})
}

// GetDecision obtiene una decisión por ID
func (h *TomaDecisionesHandler) GetDecision(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID es requerido"})
		return
	}

	decision, err := h.service.GetDecision(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": decision,
	})
}

// GetAllDecisions obtiene todas las decisiones
func (h *TomaDecisionesHandler) GetAllDecisions(c *gin.Context) {
	decisiones, err := h.service.GetAllDecisions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": decisiones,
	})
}

// UpdateDecision actualiza una decisión
func (h *TomaDecisionesHandler) UpdateDecision(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID es requerido"})
		return
	}

	var req models.TomaDecisionesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	decision, err := h.service.UpdateDecision(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Decisión actualizada exitosamente",
		"data":    decision,
	})
}

// DeleteDecision elimina una decisión
func (h *TomaDecisionesHandler) DeleteDecision(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID es requerido"})
		return
	}

	if err := h.service.DeleteDecision(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Decisión eliminada exitosamente",
	})
}

// GetDecisionsByEstado obtiene decisiones por estado
func (h *TomaDecisionesHandler) GetDecisionsByEstado(c *gin.Context) {
	estado := c.Param("estado")
	if estado == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Estado es requerido"})
		return
	}

	decisiones, err := h.service.GetDecisionsByEstado(models.EstadoDecision(estado))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": decisiones,
	})
}

// GetDecisionsByCentroLogistico obtiene decisiones por centro logístico
func (h *TomaDecisionesHandler) GetDecisionsByCentroLogistico(c *gin.Context) {
	centroLogisticoID := c.Param("centro_logistico_id")
	if centroLogisticoID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Centro logístico ID es requerido"})
		return
	}

	decisiones, err := h.service.GetDecisionsByCentroLogistico(centroLogisticoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": decisiones,
	})
}

// ConfirmarDecision confirma una decisión
func (h *TomaDecisionesHandler) ConfirmarDecision(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID es requerido"})
		return
	}

	decision, err := h.service.ConfirmarDecision(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Decisión confirmada exitosamente",
		"data":    decision,
	})
}

// EjecutarDecision ejecuta una decisión
func (h *TomaDecisionesHandler) EjecutarDecision(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID es requerido"})
		return
	}

	decision, err := h.service.EjecutarDecision(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Decisión ejecutada exitosamente",
		"data":    decision,
	})
}

// CancelarDecision cancela una decisión
func (h *TomaDecisionesHandler) CancelarDecision(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID es requerido"})
		return
	}

	var req struct {
		Motivo string `json:"motivo" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	decision, err := h.service.CancelarDecision(id, req.Motivo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Decisión cancelada exitosamente",
		"data":    decision,
	})
}

// CompletarDecision marca una decisión como completada
func (h *TomaDecisionesHandler) CompletarDecision(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID es requerido"})
		return
	}

	decision, err := h.service.CompletarDecision(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Decisión completada exitosamente",
		"data":    decision,
	})
}

// EvaluarRiesgos evalúa los riesgos de una decisión
func (h *TomaDecisionesHandler) EvaluarRiesgos(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID es requerido"})
		return
	}

	riesgos, err := h.service.EvaluarRiesgos(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": riesgos,
	})
}

// NotificarStakeholders genera notificación para stakeholders
func (h *TomaDecisionesHandler) NotificarStakeholders(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID es requerido"})
		return
	}

	notificacion, err := h.service.NotificarStakeholders(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"notificacion": notificacion,
	})
}
