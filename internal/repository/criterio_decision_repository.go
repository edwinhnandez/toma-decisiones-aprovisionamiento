package repository

import (
	"database/sql"
	"fmt"

	"toma-decisiones-aprovisionamiento/internal/models"
)

// CriterioDecisionRepository maneja las operaciones de base de datos para criterios de decisión
type CriterioDecisionRepository struct {
	db *sql.DB
}

// NewCriterioDecisionRepository crea una nueva instancia del repositorio
func NewCriterioDecisionRepository(db *sql.DB) *CriterioDecisionRepository {
	return &CriterioDecisionRepository{db: db}
}

// Create crea un nuevo criterio de decisión
func (r *CriterioDecisionRepository) Create(criterio *models.CriterioDecision) error {
	query := `
		INSERT INTO criterios_decision (criterio_id, tipo, peso, valor, descripcion)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.Exec(query, criterio.CriterioID, criterio.Tipo, criterio.Peso, criterio.Valor, criterio.Descripcion)
	if err != nil {
		return fmt.Errorf("error al crear criterio de decisión: %w", err)
	}

	return nil
}

// GetByID obtiene un criterio por su ID
func (r *CriterioDecisionRepository) GetByID(id string) (*models.CriterioDecision, error) {
	query := `
		SELECT criterio_id, tipo, peso, valor, descripcion, created_at, updated_at
		FROM criterios_decision
		WHERE criterio_id = $1
	`

	criterio := &models.CriterioDecision{}
	err := r.db.QueryRow(query, id).Scan(
		&criterio.CriterioID,
		&criterio.Tipo,
		&criterio.Peso,
		&criterio.Valor,
		&criterio.Descripcion,
		&criterio.CreatedAt,
		&criterio.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("criterio de decisión no encontrado")
		}
		return nil, fmt.Errorf("error al obtener criterio de decisión: %w", err)
	}

	return criterio, nil
}

// GetAll obtiene todos los criterios de decisión
func (r *CriterioDecisionRepository) GetAll() ([]*models.CriterioDecision, error) {
	query := `
		SELECT criterio_id, tipo, peso, valor, descripcion, created_at, updated_at
		FROM criterios_decision
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error al obtener criterios de decisión: %w", err)
	}
	defer rows.Close()

	var criterios []*models.CriterioDecision
	for rows.Next() {
		criterio := &models.CriterioDecision{}
		err := rows.Scan(
			&criterio.CriterioID,
			&criterio.Tipo,
			&criterio.Peso,
			&criterio.Valor,
			&criterio.Descripcion,
			&criterio.CreatedAt,
			&criterio.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error al escanear criterio de decisión: %w", err)
		}
		criterios = append(criterios, criterio)
	}

	return criterios, nil
}

// Update actualiza un criterio de decisión
func (r *CriterioDecisionRepository) Update(criterio *models.CriterioDecision) error {
	query := `
		UPDATE criterios_decision
		SET tipo = $2, peso = $3, valor = $4, descripcion = $5, updated_at = CURRENT_TIMESTAMP
		WHERE criterio_id = $1
	`

	result, err := r.db.Exec(query, criterio.CriterioID, criterio.Tipo, criterio.Peso, criterio.Valor, criterio.Descripcion)
	if err != nil {
		return fmt.Errorf("error al actualizar criterio de decisión: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("criterio de decisión no encontrado")
	}

	return nil
}

// Delete elimina un criterio de decisión
func (r *CriterioDecisionRepository) Delete(id string) error {
	query := `DELETE FROM criterios_decision WHERE criterio_id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("error al eliminar criterio de decisión: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("criterio de decisión no encontrado")
	}

	return nil
}

// GetByTipo obtiene criterios por tipo
func (r *CriterioDecisionRepository) GetByTipo(tipo models.TipoCriterio) ([]*models.CriterioDecision, error) {
	query := `
		SELECT criterio_id, tipo, peso, valor, descripcion, created_at, updated_at
		FROM criterios_decision
		WHERE tipo = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, tipo)
	if err != nil {
		return nil, fmt.Errorf("error al obtener criterios por tipo: %w", err)
	}
	defer rows.Close()

	var criterios []*models.CriterioDecision
	for rows.Next() {
		criterio := &models.CriterioDecision{}
		err := rows.Scan(
			&criterio.CriterioID,
			&criterio.Tipo,
			&criterio.Peso,
			&criterio.Valor,
			&criterio.Descripcion,
			&criterio.CreatedAt,
			&criterio.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error al escanear criterio de decisión: %w", err)
		}
		criterios = append(criterios, criterio)
	}

	return criterios, nil
}
