package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"toma-decisiones-aprovisionamiento/internal/models"
)

// EventService maneja el envío de eventos a otros microservicios
type EventService struct {
	eventServiceURL string
	httpClient      *http.Client
}

// EventRequest representa la estructura del evento a enviar
type EventRequest struct {
	ProductoID        string `json:"producto_id"`
	TipoEvento        string `json:"tipo_evento"`
	FechaEvento       string `json:"fecha_evento"`
	DescripcionEvento string `json:"descripcion_evento"`
}

// EventResponse representa la respuesta del servicio de eventos
type EventResponse struct {
	Mensaje string `json:"mensaje"`
}

// NewEventService crea una nueva instancia del servicio de eventos
func NewEventService(eventServiceURL string) *EventService {
	return &EventService{
		eventServiceURL: eventServiceURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// SendDecisionEvent envía un evento cuando se crea una decisión
func (s *EventService) SendDecisionEvent(decision *models.TomaDecisionesAprovisionamiento) error {
	event := EventRequest{
		ProductoID:  decision.CentroLogisticoID,
		TipoEvento:  "DECISIÓN",
		FechaEvento: time.Now().Format("2006-01-02T15:04:05Z"),
		DescripcionEvento: fmt.Sprintf("Decisión de aprovisionamiento creada - ID: %s, Estado: %s, Prioridad: %s",
			decision.DecisionID, decision.Estado, decision.Prioridad),
	}

	return s.sendEvent(event)
}

// SendDecisionStateChangeEvent envía un evento cuando cambia el estado de una decisión
func (s *EventService) SendDecisionStateChangeEvent(decision *models.TomaDecisionesAprovisionamiento, previousState models.EstadoDecision) error {
	event := EventRequest{
		ProductoID:  decision.CentroLogisticoID,
		TipoEvento:  "CAMBIO_ESTADO_DECISIÓN",
		FechaEvento: time.Now().Format("2006-01-02T15:04:05Z"),
		DescripcionEvento: fmt.Sprintf("Estado de decisión cambiado de %s a %s - ID: %s",
			previousState, decision.Estado, decision.DecisionID),
	}

	return s.sendEvent(event)
}

// sendEvent envía el evento al microservicio de eventos
func (s *EventService) sendEvent(event EventRequest) error {
	jsonData, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("error al serializar evento: %w", err)
	}

	req, err := http.NewRequest("POST", s.eventServiceURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("error al crear request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("error al enviar evento: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("error en respuesta del servicio de eventos: status %d", resp.StatusCode)
	}

	// Leer y validar la respuesta
	var eventResponse EventResponse
	if err := json.NewDecoder(resp.Body).Decode(&eventResponse); err != nil {
		return fmt.Errorf("error al decodificar respuesta del servicio de eventos: %w", err)
	}

	// Validar que el mensaje sea el esperado
	expectedMessage := "Evento recibido y guardado en DynamoDB"
	if eventResponse.Mensaje != expectedMessage {
		return fmt.Errorf("respuesta inesperada del servicio de eventos: %s", eventResponse.Mensaje)
	}

	return nil
}

// SendEventWithRetry envía un evento con reintentos en caso de fallo
func (s *EventService) SendEventWithRetry(event EventRequest, maxRetries int) error {
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		if err := s.sendEvent(event); err != nil {
			lastErr = err
			if i < maxRetries-1 {
				time.Sleep(time.Duration(i+1) * time.Second) // Backoff exponencial
				continue
			}
		} else {
			return nil // Éxito
		}
	}

	return fmt.Errorf("error después de %d reintentos: %w", maxRetries, lastErr)
}
