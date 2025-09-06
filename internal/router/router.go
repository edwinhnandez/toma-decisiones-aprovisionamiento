package router

import (
	"net/http"

	"toma-decisiones-aprovisionamiento/internal/handler"
	"toma-decisiones-aprovisionamiento/internal/service"

	"github.com/gin-gonic/gin"
)

// Router configura las rutas de la aplicación
type Router struct {
	criterioDecisionHandler *handler.CriterioDecisionHandler
	tomaDecisionesHandler   *handler.TomaDecisionesHandler
}

// NewRouter crea una nueva instancia del router
func NewRouter(
	criterioDecisionService *service.CriterioDecisionService,
	tomaDecisionesService *service.TomaDecisionesService,
) *Router {
	return &Router{
		criterioDecisionHandler: handler.NewCriterioDecisionHandler(criterioDecisionService),
		tomaDecisionesHandler:   handler.NewTomaDecisionesHandler(tomaDecisionesService),
	}
}

// SetupRoutes configura todas las rutas de la aplicación
func (r *Router) SetupRoutes() *gin.Engine {
	router := gin.Default()

	// Middleware para CORS
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	// Middleware para logging
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Ruta de health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "toma-decisiones-aprovisionamiento",
		})
	})

	// Grupo de rutas para la API v1
	v1 := router.Group("/api/v1")
	{
		// Rutas para criterios de decisión
		criterios := v1.Group("/criterios")
		{
			criterios.POST("", r.criterioDecisionHandler.CreateCriterio)
			criterios.GET("", r.criterioDecisionHandler.GetAllCriterios)
			criterios.GET("/:id", r.criterioDecisionHandler.GetCriterio)
			criterios.PUT("/:id", r.criterioDecisionHandler.UpdateCriterio)
			criterios.DELETE("/:id", r.criterioDecisionHandler.DeleteCriterio)
			criterios.GET("/tipo/:tipo", r.criterioDecisionHandler.GetCriteriosByTipo)
			criterios.POST("/calcular-puntuacion", r.criterioDecisionHandler.CalcularPuntuacionTotal)
		}

		// Rutas para toma de decisiones
		decisiones := v1.Group("/decisiones")
		{
			decisiones.POST("", r.tomaDecisionesHandler.CreateDecision)
			decisiones.GET("", r.tomaDecisionesHandler.GetAllDecisions)
			decisiones.GET("/:id", r.tomaDecisionesHandler.GetDecision)
			decisiones.PUT("/:id", r.tomaDecisionesHandler.UpdateDecision)
			decisiones.DELETE("/:id", r.tomaDecisionesHandler.DeleteDecision)
			decisiones.GET("/estado/:estado", r.tomaDecisionesHandler.GetDecisionsByEstado)
			decisiones.GET("/centro-logistico/:centro_logistico_id", r.tomaDecisionesHandler.GetDecisionsByCentroLogistico)

			// Rutas para acciones específicas de decisiones
			decisiones.POST("/:id/confirmar", r.tomaDecisionesHandler.ConfirmarDecision)
			decisiones.POST("/:id/ejecutar", r.tomaDecisionesHandler.EjecutarDecision)
			decisiones.POST("/:id/cancelar", r.tomaDecisionesHandler.CancelarDecision)
			decisiones.POST("/:id/completar", r.tomaDecisionesHandler.CompletarDecision)
			decisiones.GET("/:id/riesgos", r.tomaDecisionesHandler.EvaluarRiesgos)
			decisiones.GET("/:id/notificar", r.tomaDecisionesHandler.NotificarStakeholders)
		}
	}

	return router
}
