package service

import (
	"fmt"
	"time"

	"toma-decisiones-aprovisionamiento/internal/models"
	"toma-decisiones-aprovisionamiento/internal/repository"
	"toma-decisiones-aprovisionamiento/internal/utils"
)

// TomaDecisionesService maneja la lógica de negocio para toma de decisiones
type TomaDecisionesService struct {
	repo         *repository.TomaDecisionesRepository
	eventService *EventService
}

// NewTomaDecisionesService crea una nueva instancia del servicio
func NewTomaDecisionesService(repo *repository.TomaDecisionesRepository, eventService *EventService) *TomaDecisionesService {
	return &TomaDecisionesService{
		repo:         repo,
		eventService: eventService,
	}
}

// CreateDecision crea una nueva decisión de aprovisionamiento
func (s *TomaDecisionesService) CreateDecision(req *models.TomaDecisionesRequest) (*models.TomaDecisionesAprovisionamiento, error) {
	decision := &models.TomaDecisionesAprovisionamiento{
		DecisionID:        utils.GenerateID(),
		CentroLogisticoID: req.CentroLogisticoID,
		Estado:            models.EstadoDecisionPendiente,
		FechaCreacion:     time.Now(),
		Prioridad:         req.Prioridad,
	}

	if err := s.repo.Create(decision); err != nil {
		return nil, fmt.Errorf("error al crear decisión: %w", err)
	}

	// Enviar evento de creación de decisión
	if s.eventService != nil {
		if err := s.eventService.SendDecisionEvent(decision); err != nil {
			// Log del error pero no fallar la creación de la decisión
			fmt.Printf("Warning: Error al enviar evento de decisión: %v\n", err)
		}
	}

	return decision, nil
}

// GetDecision obtiene una decisión por ID
func (s *TomaDecisionesService) GetDecision(id string) (*models.TomaDecisionesAprovisionamiento, error) {
	decision, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("error al obtener decisión: %w", err)
	}

	return decision, nil
}

// GetAllDecisions obtiene todas las decisiones
func (s *TomaDecisionesService) GetAllDecisions() ([]*models.TomaDecisionesAprovisionamiento, error) {
	decisiones, err := s.repo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("error al obtener decisiones: %w", err)
	}

	return decisiones, nil
}

// UpdateDecision actualiza una decisión
func (s *TomaDecisionesService) UpdateDecision(id string, req *models.TomaDecisionesRequest) (*models.TomaDecisionesAprovisionamiento, error) {
	// Obtener la decisión existente
	decision, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("error al obtener decisión existente: %w", err)
	}

	// Actualizar los campos
	decision.CentroLogisticoID = req.CentroLogisticoID
	decision.Prioridad = req.Prioridad

	if err := s.repo.Update(decision); err != nil {
		return nil, fmt.Errorf("error al actualizar decisión: %w", err)
	}

	return decision, nil
}

// DeleteDecision elimina una decisión
func (s *TomaDecisionesService) DeleteDecision(id string) error {
	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("error al eliminar decisión: %w", err)
	}

	return nil
}

// GetDecisionsByEstado obtiene decisiones por estado
func (s *TomaDecisionesService) GetDecisionsByEstado(estado models.EstadoDecision) ([]*models.TomaDecisionesAprovisionamiento, error) {
	decisiones, err := s.repo.GetByEstado(estado)
	if err != nil {
		return nil, fmt.Errorf("error al obtener decisiones por estado: %w", err)
	}

	return decisiones, nil
}

// GetDecisionsByCentroLogistico obtiene decisiones por centro logístico
func (s *TomaDecisionesService) GetDecisionsByCentroLogistico(centroLogisticoID string) ([]*models.TomaDecisionesAprovisionamiento, error) {
	decisiones, err := s.repo.GetByCentroLogistico(centroLogisticoID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener decisiones por centro logístico: %w", err)
	}

	return decisiones, nil
}

// ConfirmarDecision confirma una decisión
func (s *TomaDecisionesService) ConfirmarDecision(id string) (*models.TomaDecisionesAprovisionamiento, error) {
	decision, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("error al obtener decisión: %w", err)
	}

	if decision.Estado != models.EstadoDecisionPendiente {
		return nil, fmt.Errorf("solo se pueden confirmar decisiones en estado PENDIENTE")
	}

	previousState := decision.Estado
	decision.ConfirmarDecision()

	if err := s.repo.UpdateEstado(id, decision.Estado); err != nil {
		return nil, fmt.Errorf("error al confirmar decisión: %w", err)
	}

	// Enviar evento de cambio de estado
	if s.eventService != nil {
		if err := s.eventService.SendDecisionStateChangeEvent(decision, previousState); err != nil {
			fmt.Printf("Warning: Error al enviar evento de cambio de estado: %v\n", err)
		}
	}

	return decision, nil
}

// EjecutarDecision ejecuta una decisión
func (s *TomaDecisionesService) EjecutarDecision(id string) (*models.TomaDecisionesAprovisionamiento, error) {
	decision, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("error al obtener decisión: %w", err)
	}

	if decision.Estado != models.EstadoDecisionConfirmada {
		return nil, fmt.Errorf("solo se pueden ejecutar decisiones en estado CONFIRMADA")
	}

	decision.EjecutarDecision()

	if err := s.repo.UpdateEstado(id, decision.Estado); err != nil {
		return nil, fmt.Errorf("error al ejecutar decisión: %w", err)
	}

	if err := s.repo.SetFechaEjecucion(id, time.Now()); err != nil {
		return nil, fmt.Errorf("error al establecer fecha de ejecución: %w", err)
	}

	return decision, nil
}

// CancelarDecision cancela una decisión
func (s *TomaDecisionesService) CancelarDecision(id string, motivo string) (*models.TomaDecisionesAprovisionamiento, error) {
	decision, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("error al obtener decisión: %w", err)
	}

	if decision.Estado == models.EstadoDecisionCompletada {
		return nil, fmt.Errorf("no se pueden cancelar decisiones completadas")
	}

	decision.CancelarDecision(motivo)

	if err := s.repo.UpdateEstado(id, decision.Estado); err != nil {
		return nil, fmt.Errorf("error al cancelar decisión: %w", err)
	}

	return decision, nil
}

// CompletarDecision marca una decisión como completada
func (s *TomaDecisionesService) CompletarDecision(id string) (*models.TomaDecisionesAprovisionamiento, error) {
	decision, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("error al obtener decisión: %w", err)
	}

	if decision.Estado != models.EstadoDecisionEjecutandose {
		return nil, fmt.Errorf("solo se pueden completar decisiones en estado EJECUTANDOSE")
	}

	decision.Estado = models.EstadoDecisionCompletada

	if err := s.repo.UpdateEstado(id, decision.Estado); err != nil {
		return nil, fmt.Errorf("error al completar decisión: %w", err)
	}

	return decision, nil
}

// EvaluarRiesgos evalúa los riesgos de una decisión
func (s *TomaDecisionesService) EvaluarRiesgos(id string) (map[string]string, error) {
	decision, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("error al obtener decisión: %w", err)
	}

	riesgos := decision.EvaluarRiesgos()
	return riesgos, nil
}

// NotificarStakeholders genera notificación para stakeholders
func (s *TomaDecisionesService) NotificarStakeholders(id string) (string, error) {
	decision, err := s.repo.GetByID(id)
	if err != nil {
		return "", fmt.Errorf("error al obtener decisión: %w", err)
	}

	notificacion := decision.NotificarStakeholders()
	return notificacion, nil
}
