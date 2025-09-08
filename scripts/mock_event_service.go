package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

// Event representa un evento recibido
type Event struct {
	ProductoID         string `json:"producto_id"`
	TipoEvento         string `json:"tipo_evento"`
	FechaEvento        string `json:"fecha_evento"`
	DescripcionEvento  string `json:"descripcion_evento"`
	TimestampRecepcion string `json:"timestamp_recepcion"`
}

var events []Event

func main() {
	fmt.Println("🚀 Iniciando Mock Event Service en http://localhost:8000")
	fmt.Println("📋 Endpoints disponibles:")
	fmt.Println("  POST /eventos - Recibir eventos")
	fmt.Println("  GET  /eventos - Ver todos los eventos")
	fmt.Println("  POST /eventos/clear - Limpiar eventos")
	fmt.Println("  GET  /health - Health check")
	fmt.Println(strings.Repeat("=", 50))

	http.HandleFunc("/eventos", handleEventos)
	http.HandleFunc("/eventos/clear", handleClear)
	http.HandleFunc("/health", handleHealth)

	log.Fatal(http.ListenAndServe(":8000", nil))
}

func handleEventos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "POST":
		handlePostEvent(w, r)
	case "GET":
		handleGetEvents(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handlePostEvent(w http.ResponseWriter, r *http.Request) {
	var event Event
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, "Error al decodificar JSON", http.StatusBadRequest)
		return
	}

	// Agregar timestamp de recepción
	event.TimestampRecepcion = time.Now().Format("2006-01-02T15:04:05Z")

	// Almacenar el evento
	events = append(events, event)

	fmt.Printf("✅ Evento recibido: %+v\n", event)

	response := map[string]string{
		"mensaje": "Evento recibido y guardado en DynamoDB",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func handleGetEvents(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"total_events": len(events),
		"events":       events,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func handleClear(w http.ResponseWriter, r *http.Request) {
	events = []Event{}
	response := map[string]string{
		"message": "Eventos limpiados exitosamente",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status":       "ok",
		"service":      "mock-event-service",
		"events_count": len(events),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
