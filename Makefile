# Makefile para el microservicio de toma de decisiones de aprovisionamiento

# Variables
APP_NAME=toma-decisiones-aprovisionamiento
DOCKER_IMAGE=$(APP_NAME):latest
DOCKER_CONTAINER=$(APP_NAME)-container

# Colores para output
RED=\033[0;31m
GREEN=\033[0;32m
YELLOW=\033[1;33m
NC=\033[0m # No Color

.PHONY: help build run test clean docker-build docker-run docker-stop docker-logs migrate-up migrate-down

# Ayuda por defecto
help: ## Mostrar esta ayuda
	@echo "$(GREEN)Microservicio de Toma de Decisiones de Aprovisionamiento$(NC)"
	@echo ""
	@echo "$(YELLOW)Comandos disponibles:$(NC)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(GREEN)%-20s$(NC) %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Desarrollo local
build: ## Construir la aplicación
	@echo "$(GREEN)Construyendo aplicación...$(NC)"
	go build -o bin/$(APP_NAME) ./cmd/main.go

run: ## Ejecutar la aplicación localmente
	@echo "$(GREEN)Ejecutando aplicación...$(NC)"
	go run ./cmd/main.go

test: ## Ejecutar tests
	@echo "$(GREEN)Ejecutando tests...$(NC)"
	go test -v ./...

test-coverage: ## Ejecutar tests con cobertura
	@echo "$(GREEN)Ejecutando tests con cobertura...$(NC)"
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Cobertura generada en coverage.html$(NC)"

clean: ## Limpiar archivos generados
	@echo "$(GREEN)Limpiando archivos...$(NC)"
	rm -rf bin/
	rm -f coverage.out coverage.html
	go clean

# Docker
docker-build: ## Construir imagen Docker
	@echo "$(GREEN)Construyendo imagen Docker...$(NC)"
	docker build -t $(DOCKER_IMAGE) .

docker-run: ## Ejecutar contenedor Docker
	@echo "$(GREEN)Ejecutando contenedor Docker...$(NC)"
	docker run -d --name $(DOCKER_CONTAINER) -p 8080:8080 $(DOCKER_IMAGE)

docker-stop: ## Detener contenedor Docker
	@echo "$(GREEN)Deteniendo contenedor Docker...$(NC)"
	docker stop $(DOCKER_CONTAINER) || true
	docker rm $(DOCKER_CONTAINER) || true

docker-logs: ## Ver logs del contenedor Docker
	@echo "$(GREEN)Mostrando logs del contenedor...$(NC)"
	docker logs -f $(DOCKER_CONTAINER)

# Docker Compose
compose-up: ## Levantar servicios con Docker Compose
	@echo "$(GREEN)Levantando servicios con Docker Compose...$(NC)"
	docker-compose up --build

compose-up-detached: ## Levantar servicios en segundo plano
	@echo "$(GREEN)Levantando servicios en segundo plano...$(NC)"
	docker-compose up -d --build

compose-down: ## Detener servicios de Docker Compose
	@echo "$(GREEN)Deteniendo servicios...$(NC)"
	docker-compose down

compose-logs: ## Ver logs de Docker Compose
	@echo "$(GREEN)Mostrando logs de servicios...$(NC)"
	docker-compose logs -f

compose-restart: ## Reiniciar servicios
	@echo "$(GREEN)Reiniciando servicios...$(NC)"
	docker-compose restart

# Base de datos
migrate-up: ## Ejecutar migraciones hacia arriba
	@echo "$(GREEN)Ejecutando migraciones...$(NC)"
	docker-compose exec app migrate -path /migrations -database "postgres://postgres:password@postgres:5432/toma_decisiones_db?sslmode=disable" up

migrate-down: ## Ejecutar migraciones hacia abajo
	@echo "$(GREEN)Revirtiendo migraciones...$(NC)"
	docker-compose exec app migrate -path /migrations -database "postgres://postgres:password@postgres:5432/toma_decisiones_db?sslmode=disable" down

# Desarrollo
dev-setup: ## Configurar entorno de desarrollo
	@echo "$(GREEN)Configurando entorno de desarrollo...$(NC)"
	@if [ ! -f .env ]; then cp config.env.example .env; echo "$(YELLOW)Archivo .env creado desde config.env.example$(NC)"; fi
	go mod download
	@echo "$(GREEN)Entorno de desarrollo configurado$(NC)"

dev: ## Ejecutar en modo desarrollo
	@echo "$(GREEN)Ejecutando en modo desarrollo...$(NC)"
	ENVIRONMENT=development go run ./cmd/main.go

# Linting y formateo
fmt: ## Formatear código
	@echo "$(GREEN)Formateando código...$(NC)"
	go fmt ./...

lint: ## Ejecutar linter
	@echo "$(GREEN)Ejecutando linter...$(NC)"
	golangci-lint run

# Dependencias
deps: ## Descargar dependencias
	@echo "$(GREEN)Descargando dependencias...$(NC)"
	go mod download
	go mod tidy

deps-update: ## Actualizar dependencias
	@echo "$(GREEN)Actualizando dependencias...$(NC)"
	go get -u ./...
	go mod tidy

# Información del sistema
info: ## Mostrar información del sistema
	@echo "$(GREEN)Información del sistema:$(NC)"
	@echo "Go version: $(shell go version)"
	@echo "Docker version: $(shell docker --version)"
	@echo "Docker Compose version: $(shell docker-compose --version)"

# Health check
health: ## Verificar salud del servicio
	@echo "$(GREEN)Verificando salud del servicio...$(NC)"
	@curl -s http://localhost:8080/health | jq . || echo "$(RED)Servicio no disponible$(NC)"

# API testing
test-api: ## Probar endpoints de la API
	@echo "$(GREEN)Probando endpoints de la API...$(NC)"
	@echo "$(YELLOW)Health Check:$(NC)"
	@curl -s http://localhost:8080/health | jq .
	@echo "$(YELLOW)Criterios:$(NC)"
	@curl -s http://localhost:8080/api/v1/criterios | jq .
	@echo "$(YELLOW)Decisiones:$(NC)"
	@curl -s http://localhost:8080/api/v1/decisiones | jq .
