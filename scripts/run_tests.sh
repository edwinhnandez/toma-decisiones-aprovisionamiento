#!/bin/bash

# Script para ejecutar tests del microservicio

set -e

# Colores para output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

print_message() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_header() {
    echo -e "${BLUE}================================${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}================================${NC}"
}

# Función para ejecutar tests unitarios
run_unit_tests() {
    print_header "Ejecutando Tests Unitarios"
    
    if [ ! -d "internal" ]; then
        print_error "Directorio 'internal' no encontrado. Ejecuta este script desde la raíz del proyecto."
        exit 1
    fi
    
    print_message "Ejecutando tests unitarios..."
    go test -v ./internal/...
    
    if [ $? -eq 0 ]; then
        print_message "Tests unitarios completados exitosamente"
    else
        print_error "Tests unitarios fallaron"
        exit 1
    fi
}

# Función para ejecutar tests con cobertura
run_coverage_tests() {
    print_header "Ejecutando Tests con Cobertura"
    
    print_message "Ejecutando tests con cobertura..."
    go test -coverprofile=coverage.out ./internal/...
    
    if [ $? -eq 0 ]; then
        print_message "Generando reporte de cobertura..."
        go tool cover -html=coverage.out -o coverage.html
        print_message "Reporte de cobertura generado en coverage.html"
        
        # Mostrar resumen de cobertura
        echo -e "${BLUE}Resumen de cobertura:${NC}"
        go tool cover -func=coverage.out | tail -1
    else
        print_error "Tests con cobertura fallaron"
        exit 1
    fi
}

# Función para ejecutar tests de integración
run_integration_tests() {
    print_header "Ejecutando Tests de Integración"
    
    # Verificar que los servicios estén ejecutándose
    if ! curl -s http://localhost:8080/health > /dev/null; then
        print_error "Servicios no están ejecutándose. Ejecuta 'docker-compose up -d' primero."
        exit 1
    fi
    
    print_message "Ejecutando tests de integración..."
    
    # Test 1: Health Check
    print_message "Probando health check..."
    response=$(curl -s http://localhost:8080/health)
    if echo "$response" | grep -q "ok"; then
        print_message "✅ Health check OK"
    else
        print_error "❌ Health check falló"
        exit 1
    fi
    
    # Test 2: Crear criterio
    print_message "Probando creación de criterio..."
    criterio_response=$(curl -s -X POST http://localhost:8080/api/v1/criterios \
        -H "Content-Type: application/json" \
        -d '{
            "tipo": "COSTO",
            "peso": 0.3,
            "valor": 100.0,
            "descripcion": "Test criterio"
        }')
    
    if echo "$criterio_response" | grep -q "Criterio creado exitosamente"; then
        print_message "✅ Creación de criterio OK"
    else
        print_error "❌ Creación de criterio falló"
        echo "Response: $criterio_response"
        exit 1
    fi
    
    # Test 3: Crear decisión
    print_message "Probando creación de decisión..."
    decision_response=$(curl -s -X POST http://localhost:8080/api/v1/decisiones \
        -H "Content-Type: application/json" \
        -d '{
            "centro_logistico_id": "CL_TEST",
            "prioridad": "ALTA"
        }')
    
    if echo "$decision_response" | grep -q "Decisión creada exitosamente"; then
        print_message "✅ Creación de decisión OK"
    else
        print_error "❌ Creación de decisión falló"
        echo "Response: $decision_response"
        exit 1
    fi
    
    print_message "Tests de integración completados exitosamente"
}

# Función para limpiar archivos de test
cleanup() {
    print_message "Limpiando archivos de test..."
    rm -f coverage.out coverage.html
}

# Función principal
main() {
    print_header "Ejecutando Tests del Microservicio"
    
    case "${1:-all}" in
        "unit")
            run_unit_tests
            ;;
        "coverage")
            run_coverage_tests
            ;;
        "integration")
            run_integration_tests
            ;;
        "all")
            run_unit_tests
            run_coverage_tests
            run_integration_tests
            ;;
        "clean")
            cleanup
            ;;
        *)
            echo "Uso: $0 [unit|coverage|integration|all|clean]"
            echo ""
            echo "Opciones:"
            echo "  unit        - Ejecutar solo tests unitarios"
            echo "  coverage    - Ejecutar tests con cobertura"
            echo "  integration - Ejecutar tests de integración"
            echo "  all         - Ejecutar todos los tests (por defecto)"
            echo "  clean       - Limpiar archivos de test"
            exit 1
            ;;
    esac
    
    print_message "Tests completados exitosamente"
}

# Ejecutar función principal
main "$@"
