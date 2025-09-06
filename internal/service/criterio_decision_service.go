package service

import (
	"fmt"

	"toma-decisiones-aprovisionamiento/internal/models"
	"toma-decisiones-aprovisionamiento/internal/repository"
	"toma-decisiones-aprovisionamiento/internal/utils"
)

// CriterioDecisionService maneja la lógica de negocio para criterios de decisión
type CriterioDecisionService struct {
	repo *repository.CriterioDecisionRepository
}

// NewCriterioDecisionService crea una nueva instancia del servicio
func NewCriterioDecisionService(repo *repository.CriterioDecisionRepository) *CriterioDecisionService {
	return &CriterioDecisionService{repo: repo}
}

// CreateCriterio crea un nuevo criterio de decisión
func (s *CriterioDecisionService) CreateCriterio(req *models.CriterioDecisionRequest) (*models.CriterioDecision, error) {
	// Validar que el peso esté en el rango correcto
	if req.Peso < 0 || req.Peso > 1 {
		return nil, fmt.Errorf("el peso debe estar entre 0 y 1")
	}

	// Validar que el valor sea positivo
	if req.Valor < 0 {
		return nil, fmt.Errorf("el valor debe ser positivo")
	}

	criterio := &models.CriterioDecision{
		CriterioID:  utils.GenerateID(),
		Tipo:        req.Tipo,
		Peso:        req.Peso,
		Valor:       req.Valor,
		Descripcion: req.Descripcion,
	}

	if err := s.repo.Create(criterio); err != nil {
		return nil, fmt.Errorf("error al crear criterio: %w", err)
	}

	return criterio, nil
}

// GetCriterio obtiene un criterio por ID
func (s *CriterioDecisionService) GetCriterio(id string) (*models.CriterioDecision, error) {
	criterio, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("error al obtener criterio: %w", err)
	}

	return criterio, nil
}

// GetAllCriterios obtiene todos los criterios
func (s *CriterioDecisionService) GetAllCriterios() ([]*models.CriterioDecision, error) {
	criterios, err := s.repo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("error al obtener criterios: %w", err)
	}

	return criterios, nil
}

// UpdateCriterio actualiza un criterio
func (s *CriterioDecisionService) UpdateCriterio(id string, req *models.CriterioDecisionRequest) (*models.CriterioDecision, error) {
	// Validar que el peso esté en el rango correcto
	if req.Peso < 0 || req.Peso > 1 {
		return nil, fmt.Errorf("el peso debe estar entre 0 y 1")
	}

	// Validar que el valor sea positivo
	if req.Valor < 0 {
		return nil, fmt.Errorf("el valor debe ser positivo")
	}

	// Obtener el criterio existente
	criterio, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("error al obtener criterio existente: %w", err)
	}

	// Actualizar los campos
	criterio.Tipo = req.Tipo
	criterio.Peso = req.Peso
	criterio.Valor = req.Valor
	criterio.Descripcion = req.Descripcion

	if err := s.repo.Update(criterio); err != nil {
		return nil, fmt.Errorf("error al actualizar criterio: %w", err)
	}

	return criterio, nil
}

// DeleteCriterio elimina un criterio
func (s *CriterioDecisionService) DeleteCriterio(id string) error {
	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("error al eliminar criterio: %w", err)
	}

	return nil
}

// GetCriteriosByTipo obtiene criterios por tipo
func (s *CriterioDecisionService) GetCriteriosByTipo(tipo models.TipoCriterio) ([]*models.CriterioDecision, error) {
	criterios, err := s.repo.GetByTipo(tipo)
	if err != nil {
		return nil, fmt.Errorf("error al obtener criterios por tipo: %w", err)
	}

	return criterios, nil
}

// CalcularPuntuacionTotal calcula la puntuación total de una lista de criterios
func (s *CriterioDecisionService) CalcularPuntuacionTotal(criterios []*models.CriterioDecision) float64 {
	total := 0.0
	for _, criterio := range criterios {
		total += criterio.CalcularPuntuacion()
	}
	return total
}

// ValidarCriterios valida que la suma de pesos no exceda 1.0
func (s *CriterioDecisionService) ValidarCriterios(criterios []*models.CriterioDecision) error {
	totalPeso := 0.0
	for _, criterio := range criterios {
		totalPeso += criterio.Peso
	}

	if totalPeso > 1.0 {
		return fmt.Errorf("la suma de pesos de los criterios no puede exceder 1.0, actual: %.2f", totalPeso)
	}

	return nil
}
