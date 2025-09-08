package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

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

// Decision representa una decisión de ejemplo
type Decision struct {
	DecisionID        string `json:"decision_id"`
	CentroLogisticoID string `json:"centro_logistico_id"`
	Estado            string `json:"estado"`
	Prioridad         string `json:"prioridad"`
}

func main() {
	fmt.Println("🧪 Probando integración de eventos...")

	// URL del servicio de eventos
	eventServiceURL := "http://localhost:8000/eventos"

	// Crear una decisión de ejemplo
	decision := Decision{
		DecisionID:        "test-decision-123",
		CentroLogisticoID: "CL_TEST_EVENT",
		Estado:            "PENDIENTE",
		Prioridad:         "ALTA",
	}

	// Crear evento de decisión
	event := EventRequest{
		ProductoID:  decision.CentroLogisticoID,
		TipoEvento:  "DECISIÓN",
		FechaEvento: time.Now().Format("2006-01-02T15:04:05Z"),
		DescripcionEvento: fmt.Sprintf("Decisión de aprovisionamiento creada - ID: %s, Estado: %s, Prioridad: %s",
			decision.DecisionID, decision.Estado, decision.Prioridad),
	}

	// Enviar evento
	fmt.Printf("📤 Enviando evento a %s\n", eventServiceURL)
	fmt.Printf("📋 Datos del evento:\n")
	eventJSON, _ := json.MarshalIndent(event, "", "  ")
	fmt.Printf("%s\n", eventJSON)

	if err := sendEvent(eventServiceURL, event); err != nil {
		fmt.Printf("❌ Error al enviar evento: %v\n", err)
		return
	}

	fmt.Println("✅ Evento enviado exitosamente!")

	// Esperar un momento y consultar eventos
	time.Sleep(1 * time.Second)
	fmt.Println("\n📋 Consultando eventos recibidos...")

	if err := getEvents(eventServiceURL); err != nil {
		fmt.Printf("❌ Error al consultar eventos: %v\n", err)
	}
}

func sendEvent(url string, event EventRequest) error {
	jsonData, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("error al serializar evento: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("error al crear request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error al enviar evento: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("error en respuesta: status %d, body: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error al leer respuesta: %w", err)
	}

	// Decodificar la respuesta
	var eventResponse EventResponse
	if err := json.Unmarshal(body, &eventResponse); err != nil {
		return fmt.Errorf("error al decodificar respuesta: %w", err)
	}

	fmt.Printf("📨 Respuesta del servidor: %s\n", eventResponse.Mensaje)

	// Validar que el mensaje sea el esperado
	expectedMessage := "Evento recibido y guardado en DynamoDB"
	if eventResponse.Mensaje != expectedMessage {
		return fmt.Errorf("respuesta inesperada: %s (esperado: %s)", eventResponse.Mensaje, expectedMessage)
	}

	return nil
}

func getEvents(url string) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("error al consultar eventos: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error al leer respuesta: %w", err)
	}

	fmt.Printf("📋 Eventos recibidos:\n%s\n", string(body))
	return nil
}
