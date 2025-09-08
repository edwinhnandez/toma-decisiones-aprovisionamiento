#!/usr/bin/env python3
"""
Mock Event Service para probar la integración con el microservicio de toma de decisiones.
Este script simula el endpoint http://localhost:8000/eventos
"""

from flask import Flask, request, jsonify
import json
from datetime import datetime

app = Flask(__name__)

# Lista para almacenar los eventos recibidos
events_received = []

@app.route('/eventos', methods=['POST'])
def receive_event():
    """Endpoint para recibir eventos del microservicio de toma de decisiones"""
    try:
        event_data = request.get_json()
        
        if not event_data:
            return jsonify({"error": "No se recibieron datos JSON"}), 400
        
        # Agregar timestamp de recepción
        event_data['timestamp_recepcion'] = datetime.now().isoformat()
        
        # Almacenar el evento
        events_received.append(event_data)
        
        print(f"✅ Evento recibido: {json.dumps(event_data, indent=2, ensure_ascii=False)}")
        
        return jsonify({
            "message": "Evento recibido exitosamente",
            "event_id": len(events_received),
            "timestamp": event_data['timestamp_recepcion']
        }), 200
        
    except Exception as e:
        print(f"❌ Error al procesar evento: {str(e)}")
        return jsonify({"error": str(e)}), 500

@app.route('/eventos', methods=['GET'])
def get_events():
    """Endpoint para consultar todos los eventos recibidos"""
    return jsonify({
        "total_events": len(events_received),
        "events": events_received
    }), 200

@app.route('/eventos/clear', methods=['POST'])
def clear_events():
    """Endpoint para limpiar todos los eventos"""
    global events_received
    events_received = []
    return jsonify({"message": "Eventos limpiados exitosamente"}), 200

@app.route('/health', methods=['GET'])
def health_check():
    """Health check del servicio mock"""
    return jsonify({
        "status": "ok",
        "service": "mock-event-service",
        "events_count": len(events_received)
    }), 200

if __name__ == '__main__':
    print("🚀 Iniciando Mock Event Service en http://localhost:8000")
    print("📋 Endpoints disponibles:")
    print("  POST /eventos - Recibir eventos")
    print("  GET  /eventos - Ver todos los eventos")
    print("  POST /eventos/clear - Limpiar eventos")
    print("  GET  /health - Health check")
    print("=" * 50)
    
    app.run(host='0.0.0.0', port=8000, debug=True)
