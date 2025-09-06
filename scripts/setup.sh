#!/bin/bash

# Script de configuración inicial para el microservicio de toma de decisiones de aprovisionamiento

set -e

# Colores para output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Función para imprimir mensajes con color
print_message() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_header() {
    echo -e "${BLUE}================================${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}================================${NC}"
}

# Verificar prerrequisitos
check_prerequisites() {
    print_header "Verificando prerrequisitos"
    
    # Verificar Docker
    if ! command -v docker &> /dev/null; then
        print_error "Docker no está instalado. Por favor instala Docker primero."
        exit 1
    fi
    print_message "Docker encontrado: $(docker --version)"
    
    # Verificar Docker Compose
    if ! command -v docker-compose &> /dev/null; then
        print_error "Docker Compose no está instalado. Por favor instala Docker Compose primero."
        exit 1
    fi
    print_message "Docker Compose encontrado: $(docker-compose --version)"
    
    # Verificar Go (opcional para desarrollo)
    if command -v go &> /dev/null; then
        print_message "Go encontrado: $(go version)"
    else
        print_warning "Go no está instalado. Solo podrás usar Docker."
    fi
}

# Configurar archivo de entorno
setup_env() {
    print_header "Configurando archivo de entorno"
    
    if [ ! -f .env ]; then
        if [ -f config.env.example ]; then
            cp config.env.example .env
            print_message "Archivo .env creado desde config.env.example"
        else
            print_error "Archivo config.env.example no encontrado"
            exit 1
        fi
    else
        print_warning "Archivo .env ya existe, no se sobrescribirá"
    fi
}

# Construir y ejecutar con Docker Compose
setup_docker() {
    print_header "Configurando Docker"
    
    print_message "Construyendo imágenes Docker..."
    docker-compose build
    
    print_message "Levantando servicios..."
    docker-compose up -d
    
    print_message "Esperando a que los servicios estén listos..."
    sleep 10
    
    # Verificar que los servicios estén ejecutándose
    if docker-compose ps | grep -q "Up"; then
        print_message "Servicios levantados exitosamente"
    else
        print_error "Error al levantar los servicios"
        docker-compose logs
        exit 1
    fi
}

# Ejecutar migraciones
run_migrations() {
    print_header "Ejecutando migraciones de base de datos"
    
    print_message "Esperando a que PostgreSQL esté listo..."
    sleep 5
    
    # Verificar que PostgreSQL esté listo
    if docker-compose exec -T postgres pg_isready -U postgres; then
        print_message "PostgreSQL está listo"
    else
        print_error "PostgreSQL no está listo"
        exit 1
    fi
    
    # Ejecutar migraciones usando el contenedor de migración
    print_message "Ejecutando migraciones..."
    docker-compose run --rm migrate migrate -path /migrations -database "postgres://postgres:password@postgres:5432/toma_decisiones_db?sslmode=disable" up
    
    print_message "Migraciones ejecutadas exitosamente"
}

# Verificar que la API esté funcionando
test_api() {
    print_header "Probando API"
    
    print_message "Esperando a que la API esté lista..."
    sleep 5
    
    # Verificar health check
    if curl -s http://localhost:8080/health > /dev/null; then
        print_message "API está funcionando correctamente"
        
        # Mostrar información del health check
        echo -e "${BLUE}Health Check Response:${NC}"
        curl -s http://localhost:8080/health | jq . 2>/dev/null || curl -s http://localhost:8080/health
    else
        print_error "API no está respondiendo"
        print_message "Logs de la aplicación:"
        docker-compose logs app
        exit 1
    fi
}

# Mostrar información final
show_final_info() {
    print_header "Configuración completada"
    
    echo -e "${GREEN}✅ Microservicio configurado exitosamente${NC}"
    echo ""
    echo -e "${BLUE}Información del servicio:${NC}"
    echo -e "  • API: http://localhost:8080"
    echo -e "  • Health Check: http://localhost:8080/health"
    echo -e "  • Base de datos: localhost:5432"
    echo ""
    echo -e "${BLUE}Comandos útiles:${NC}"
    echo -e "  • Ver logs: ${YELLOW}docker-compose logs -f${NC}"
    echo -e "  • Detener servicios: ${YELLOW}docker-compose down${NC}"
    echo -e "  • Reiniciar servicios: ${YELLOW}docker-compose restart${NC}"
    echo -e "  • Ver estado: ${YELLOW}docker-compose ps${NC}"
    echo ""
    echo -e "${BLUE}Endpoints principales:${NC}"
    echo -e "  • Criterios: http://localhost:8080/api/v1/criterios"
    echo -e "  • Decisiones: http://localhost:8080/api/v1/decisiones"
    echo ""
    echo -e "${GREEN}¡El microservicio está listo para usar!${NC}"
}

# Función principal
main() {
    print_header "Configuración del Microservicio de Toma de Decisiones de Aprovisionamiento"
    
    check_prerequisites
    setup_env
    setup_docker
    run_migrations
    test_api
    show_final_info
}

# Ejecutar función principal
main "$@"
