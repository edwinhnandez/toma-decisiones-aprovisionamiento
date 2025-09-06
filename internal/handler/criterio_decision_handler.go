package handler

import (
	"net/http"

	"toma-decisiones-aprovisionamiento/internal/models"
	"toma-decisiones-aprovisionamiento/internal/service"

	"github.com/gin-gonic/gin"
)

// CriterioDecisionHandler maneja las peticiones HTTP para criterios de decisión
type CriterioDecisionHandler struct {
	service *service.CriterioDecisionService
}

// NewCriterioDecisionHandler crea una nueva instancia del handler
func NewCriterioDecisionHandler(service *service.CriterioDecisionService) *CriterioDecisionHandler {
	return &CriterioDecisionHandler{service: service}
}

// CreateCriterio crea un nuevo criterio de decisión
func (h *CriterioDecisionHandler) CreateCriterio(c *gin.Context) {
	var req models.CriterioDecisionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	criterio, err := h.service.CreateCriterio(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Criterio creado exitosamente",
		"data":    criterio,
	})
}

// GetCriterio obtiene un criterio por ID
func (h *CriterioDecisionHandler) GetCriterio(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID es requerido"})
		return
	}

	criterio, err := h.service.GetCriterio(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": criterio,
	})
}

// GetAllCriterios obtiene todos los criterios
func (h *CriterioDecisionHandler) GetAllCriterios(c *gin.Context) {
	criterios, err := h.service.GetAllCriterios()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": criterios,
	})
}

// UpdateCriterio actualiza un criterio
func (h *CriterioDecisionHandler) UpdateCriterio(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID es requerido"})
		return
	}

	var req models.CriterioDecisionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	criterio, err := h.service.UpdateCriterio(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Criterio actualizado exitosamente",
		"data":    criterio,
	})
}

// DeleteCriterio elimina un criterio
func (h *CriterioDecisionHandler) DeleteCriterio(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID es requerido"})
		return
	}

	if err := h.service.DeleteCriterio(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Criterio eliminado exitosamente",
	})
}

// GetCriteriosByTipo obtiene criterios por tipo
func (h *CriterioDecisionHandler) GetCriteriosByTipo(c *gin.Context) {
	tipo := c.Param("tipo")
	if tipo == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tipo es requerido"})
		return
	}

	criterios, err := h.service.GetCriteriosByTipo(models.TipoCriterio(tipo))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": criterios,
	})
}

// CalcularPuntuacionTotal calcula la puntuación total de criterios
func (h *CriterioDecisionHandler) CalcularPuntuacionTotal(c *gin.Context) {
	var criterios []*models.CriterioDecision
	if err := c.ShouldBindJSON(&criterios); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.ValidarCriterios(criterios); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	puntuacionTotal := h.service.CalcularPuntuacionTotal(criterios)

	c.JSON(http.StatusOK, gin.H{
		"puntuacion_total": puntuacionTotal,
		"criterios_count":  len(criterios),
	})
}
