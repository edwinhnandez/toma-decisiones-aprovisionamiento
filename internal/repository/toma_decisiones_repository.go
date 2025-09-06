package repository

import (
	"database/sql"
	"fmt"
	"time"

	"toma-decisiones-aprovisionamiento/internal/models"
)

// TomaDecisionesRepository maneja las operaciones de base de datos para toma de decisiones
type TomaDecisionesRepository struct {
	db *sql.DB
}

// NewTomaDecisionesRepository crea una nueva instancia del repositorio
func NewTomaDecisionesRepository(db *sql.DB) *TomaDecisionesRepository {
	return &TomaDecisionesRepository{db: db}
}

// Create crea una nueva decisión de aprovisionamiento
func (r *TomaDecisionesRepository) Create(decision *models.TomaDecisionesAprovisionamiento) error {
	query := `
		INSERT INTO toma_decisiones_aprovisionamiento (decision_id, centro_logistico_id, estado, fecha_creacion, prioridad)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.Exec(query, decision.DecisionID, decision.CentroLogisticoID, decision.Estado, decision.FechaCreacion, decision.Prioridad)
	if err != nil {
		return fmt.Errorf("error al crear decisión de aprovisionamiento: %w", err)
	}

	return nil
}

// GetByID obtiene una decisión por su ID
func (r *TomaDecisionesRepository) GetByID(id string) (*models.TomaDecisionesAprovisionamiento, error) {
	query := `
		SELECT decision_id, centro_logistico_id, estado, fecha_creacion, fecha_ejecucion, prioridad, created_at, updated_at
		FROM toma_decisiones_aprovisionamiento
		WHERE decision_id = $1
	`

	decision := &models.TomaDecisionesAprovisionamiento{}
	var fechaEjecucion sql.NullTime

	err := r.db.QueryRow(query, id).Scan(
		&decision.DecisionID,
		&decision.CentroLogisticoID,
		&decision.Estado,
		&decision.FechaCreacion,
		&fechaEjecucion,
		&decision.Prioridad,
		&decision.CreatedAt,
		&decision.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("decisión no encontrada")
		}
		return nil, fmt.Errorf("error al obtener decisión: %w", err)
	}

	if fechaEjecucion.Valid {
		decision.FechaEjecucion = &fechaEjecucion.Time
	}

	return decision, nil
}

// GetAll obtiene todas las decisiones
func (r *TomaDecisionesRepository) GetAll() ([]*models.TomaDecisionesAprovisionamiento, error) {
	query := `
		SELECT decision_id, centro_logistico_id, estado, fecha_creacion, fecha_ejecucion, prioridad, created_at, updated_at
		FROM toma_decisiones_aprovisionamiento
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error al obtener decisiones: %w", err)
	}
	defer rows.Close()

	var decisiones []*models.TomaDecisionesAprovisionamiento
	for rows.Next() {
		decision := &models.TomaDecisionesAprovisionamiento{}
		var fechaEjecucion sql.NullTime

		err := rows.Scan(
			&decision.DecisionID,
			&decision.CentroLogisticoID,
			&decision.Estado,
			&decision.FechaCreacion,
			&fechaEjecucion,
			&decision.Prioridad,
			&decision.CreatedAt,
			&decision.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error al escanear decisión: %w", err)
		}

		if fechaEjecucion.Valid {
			decision.FechaEjecucion = &fechaEjecucion.Time
		}

		decisiones = append(decisiones, decision)
	}

	return decisiones, nil
}

// Update actualiza una decisión
func (r *TomaDecisionesRepository) Update(decision *models.TomaDecisionesAprovisionamiento) error {
	query := `
		UPDATE toma_decisiones_aprovisionamiento
		SET centro_logistico_id = $2, estado = $3, fecha_ejecucion = $4, prioridad = $5, updated_at = CURRENT_TIMESTAMP
		WHERE decision_id = $1
	`

	result, err := r.db.Exec(query, decision.DecisionID, decision.CentroLogisticoID, decision.Estado, decision.FechaEjecucion, decision.Prioridad)
	if err != nil {
		return fmt.Errorf("error al actualizar decisión: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("decisión no encontrada")
	}

	return nil
}

// Delete elimina una decisión
func (r *TomaDecisionesRepository) Delete(id string) error {
	query := `DELETE FROM toma_decisiones_aprovisionamiento WHERE decision_id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("error al eliminar decisión: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("decisión no encontrada")
	}

	return nil
}

// GetByEstado obtiene decisiones por estado
func (r *TomaDecisionesRepository) GetByEstado(estado models.EstadoDecision) ([]*models.TomaDecisionesAprovisionamiento, error) {
	query := `
		SELECT decision_id, centro_logistico_id, estado, fecha_creacion, fecha_ejecucion, prioridad, created_at, updated_at
		FROM toma_decisiones_aprovisionamiento
		WHERE estado = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, estado)
	if err != nil {
		return nil, fmt.Errorf("error al obtener decisiones por estado: %w", err)
	}
	defer rows.Close()

	var decisiones []*models.TomaDecisionesAprovisionamiento
	for rows.Next() {
		decision := &models.TomaDecisionesAprovisionamiento{}
		var fechaEjecucion sql.NullTime

		err := rows.Scan(
			&decision.DecisionID,
			&decision.CentroLogisticoID,
			&decision.Estado,
			&decision.FechaCreacion,
			&fechaEjecucion,
			&decision.Prioridad,
			&decision.CreatedAt,
			&decision.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error al escanear decisión: %w", err)
		}

		if fechaEjecucion.Valid {
			decision.FechaEjecucion = &fechaEjecucion.Time
		}

		decisiones = append(decisiones, decision)
	}

	return decisiones, nil
}

// GetByCentroLogistico obtiene decisiones por centro logístico
func (r *TomaDecisionesRepository) GetByCentroLogistico(centroLogisticoID string) ([]*models.TomaDecisionesAprovisionamiento, error) {
	query := `
		SELECT decision_id, centro_logistico_id, estado, fecha_creacion, fecha_ejecucion, prioridad, created_at, updated_at
		FROM toma_decisiones_aprovisionamiento
		WHERE centro_logistico_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, centroLogisticoID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener decisiones por centro logístico: %w", err)
	}
	defer rows.Close()

	var decisiones []*models.TomaDecisionesAprovisionamiento
	for rows.Next() {
		decision := &models.TomaDecisionesAprovisionamiento{}
		var fechaEjecucion sql.NullTime

		err := rows.Scan(
			&decision.DecisionID,
			&decision.CentroLogisticoID,
			&decision.Estado,
			&decision.FechaCreacion,
			&fechaEjecucion,
			&decision.Prioridad,
			&decision.CreatedAt,
			&decision.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error al escanear decisión: %w", err)
		}

		if fechaEjecucion.Valid {
			decision.FechaEjecucion = &fechaEjecucion.Time
		}

		decisiones = append(decisiones, decision)
	}

	return decisiones, nil
}

// UpdateEstado actualiza solo el estado de una decisión
func (r *TomaDecisionesRepository) UpdateEstado(id string, estado models.EstadoDecision) error {
	query := `
		UPDATE toma_decisiones_aprovisionamiento
		SET estado = $2, updated_at = CURRENT_TIMESTAMP
		WHERE decision_id = $1
	`

	result, err := r.db.Exec(query, id, estado)
	if err != nil {
		return fmt.Errorf("error al actualizar estado de decisión: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("decisión no encontrada")
	}

	return nil
}

// SetFechaEjecucion establece la fecha de ejecución de una decisión
func (r *TomaDecisionesRepository) SetFechaEjecucion(id string, fecha time.Time) error {
	query := `
		UPDATE toma_decisiones_aprovisionamiento
		SET fecha_ejecucion = $2, updated_at = CURRENT_TIMESTAMP
		WHERE decision_id = $1
	`

	result, err := r.db.Exec(query, id, fecha)
	if err != nil {
		return fmt.Errorf("error al establecer fecha de ejecución: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("decisión no encontrada")
	}

	return nil
}
