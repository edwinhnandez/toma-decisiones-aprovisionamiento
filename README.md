# Microservicio de Toma de Decisiones de Aprovisionamiento

Este microservicio implementa un sistema para la toma de decisiones de aprovisionamiento basado en criterios de evaluación, recomendaciones y gestión de proveedores.

## Arquitectura

El sistema está basado en el diagrama UML proporcionado y implementa las siguientes entidades principales:

- **CriterioDecision**: Criterios para evaluar decisiones (costo, tiempo, calidad, etc.)
- **TomaDecisionesAprovisionamiento**: Entidad principal que gestiona el proceso de toma de decisiones
- **RecomendacionAprovisionamiento**: Recomendaciones basadas en análisis
- **ProveedorRecomendado**: Proveedores evaluados y recomendados
- **ItemDecision**: Items específicos de cada decisión
- **ResultadoEjecucion**: Resultados de la ejecución de decisiones

## Tecnologías Utilizadas

- **Go 1.21**: Lenguaje de programación
- **Gin**: Framework web para Go
- **PostgreSQL**: Base de datos relacional
- **Docker**: Containerización
- **Docker Compose**: Orquestación de contenedores

## Estructura del Proyecto

```
toma-decisiones-aprovisionamiento/
├── cmd/
│   └── main.go                 # Punto de entrada de la aplicación
├── internal/
│   ├── config/
│   │   └── config.go          # Configuración de la aplicación
│   ├── database/
│   │   └── database.go        # Conexión a la base de datos
│   ├── handler/
│   │   ├── criterio_decision_handler.go
│   │   └── toma_decisiones_handler.go
│   ├── models/
│   │   ├── enums.go
│   │   ├── criterio_decision.go
│   │   ├── proveedor_recomendado.go
│   │   ├── recomendacion_aprovisionamiento.go
│   │   ├── item_decision.go
│   │   ├── resultado_ejecucion.go
│   │   └── toma_decisiones_aprovisionamiento.go
│   ├── repository/
│   │   ├── criterio_decision_repository.go
│   │   └── toma_decisiones_repository.go
│   ├── router/
│   │   └── router.go          # Configuración de rutas
│   ├── service/
│   │   ├── criterio_decision_service.go
│   │   └── toma_decisiones_service.go
│   └── utils/
│       └── utils.go           # Utilidades
├── migrations/
│   ├── 001_initial_schema.up.sql
│   └── 001_initial_schema.down.sql
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

## Instalación y Configuración

### Prerrequisitos

- Docker y Docker Compose
- Go 1.21+ (para desarrollo local)

### Configuración

1. Clona el repositorio:
```bash
git clone <repository-url>
cd toma-decisiones-aprovisionamiento
```

2. Copia el archivo de configuración:
```bash
cp config.env.example .env
```

3. Edita las variables de entorno según tus necesidades:
```bash
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=toma_decisiones_db
DB_SSLMODE=disable

# Server Configuration
SERVER_PORT=8080
SERVER_HOST=0.0.0.0

# Environment
ENVIRONMENT=development
```

## Ejecución

### Con Docker Compose (Recomendado)

```bash
# Construir y ejecutar todos los servicios
docker-compose up --build

# Ejecutar en segundo plano
docker-compose up -d --build

# Ver logs
docker-compose logs -f

# Detener servicios
docker-compose down
```

### Desarrollo Local

1. Instalar dependencias:
```bash
go mod download
```

2. Ejecutar migraciones:
```bash
# Asegúrate de que PostgreSQL esté ejecutándose
go run cmd/main.go
```

3. Ejecutar la aplicación:
```bash
go run cmd/main.go
```

## API Endpoints

### Health Check
- `GET /health` - Verificar estado del servicio

### Criterios de Decisión
- `POST /api/v1/criterios` - Crear criterio
- `GET /api/v1/criterios` - Obtener todos los criterios
- `GET /api/v1/criterios/:id` - Obtener criterio por ID
- `PUT /api/v1/criterios/:id` - Actualizar criterio
- `DELETE /api/v1/criterios/:id` - Eliminar criterio
- `GET /api/v1/criterios/tipo/:tipo` - Obtener criterios por tipo
- `POST /api/v1/criterios/calcular-puntuacion` - Calcular puntuación total

### Toma de Decisiones
- `POST /api/v1/decisiones` - Crear decisión
- `GET /api/v1/decisiones` - Obtener todas las decisiones
- `GET /api/v1/decisiones/:id` - Obtener decisión por ID
- `PUT /api/v1/decisiones/:id` - Actualizar decisión
- `DELETE /api/v1/decisiones/:id` - Eliminar decisión
- `GET /api/v1/decisiones/estado/:estado` - Obtener decisiones por estado
- `GET /api/v1/decisiones/centro-logistico/:centro_logistico_id` - Obtener decisiones por centro logístico

### Acciones de Decisiones
- `POST /api/v1/decisiones/:id/confirmar` - Confirmar decisión
- `POST /api/v1/decisiones/:id/ejecutar` - Ejecutar decisión
- `POST /api/v1/decisiones/:id/cancelar` - Cancelar decisión
- `POST /api/v1/decisiones/:id/completar` - Completar decisión
- `GET /api/v1/decisiones/:id/riesgos` - Evaluar riesgos
- `GET /api/v1/decisiones/:id/notificar` - Notificar stakeholders

## Estados de Decisión

- **PENDIENTE**: Decisión creada pero no confirmada
- **CONFIRMADA**: Decisión confirmada y lista para ejecutar
- **EJECUTANDOSE**: Decisión en proceso de ejecución
- **COMPLETADA**: Decisión ejecutada exitosamente
- **CANCELADA**: Decisión cancelada

## Tipos de Recomendación

- **REABASTECIMIENTO_NORMAL**: Reabastecimiento regular
- **REABASTECIMIENTO_URGENTE**: Reabastecimiento urgente
- **PREVENTIVO**: Reabastecimiento preventivo
- **POR_PROMOCION**: Reabastecimiento por promoción

## Prioridades

- **BAJA**: Prioridad baja
- **MEDIA**: Prioridad media
- **ALTA**: Prioridad alta
- **CRITICA**: Prioridad crítica

## Tipos de Criterio

- **COSTO**: Criterio basado en costo
- **TIEMPO_ENTREGA**: Criterio basado en tiempo de entrega
- **CALIDAD**: Criterio basado en calidad
- **DISPONIBILIDAD**: Criterio basado en disponibilidad
- **CONFIABILIDAD**: Criterio basado en confiabilidad

## Integración con Microservicio de Eventos

El microservicio está integrado con un sistema de eventos que se activa automáticamente cuando se crean o modifican decisiones. Los eventos se envían al endpoint configurado en `EVENT_SERVICE_URL`.

### Configuración de Eventos

```bash
# Variable de entorno
EVENT_SERVICE_URL=http://localhost:8000/eventos
```

### Estructura del Evento Enviado

```json
{
  "producto_id": "CL001",
  "tipo_evento": "DECISIÓN",
  "fecha_evento": "2025-09-07T18:56:11Z",
  "descripcion_evento": "Decisión de aprovisionamiento creada - ID: abc-123, Estado: PENDIENTE, Prioridad: ALTA"
}
```

### Respuesta Esperada del Servicio de Eventos

```json
{
  "mensaje": "Evento recibido y guardado en DynamoDB"
}
```

### Eventos Automáticos

- **Creación de decisión**: Se envía automáticamente al crear una decisión
- **Cambio de estado**: Se envía al confirmar, ejecutar o cambiar el estado de una decisión
- **Manejo de errores**: Si falla el envío del evento, la operación principal continúa

## Ejemplos de Uso

### Crear un Criterio de Decisión

```bash
curl -X POST http://localhost:8080/api/v1/criterios \
  -H "Content-Type: application/json" \
  -d '{
    "tipo": "COSTO",
    "peso": 0.3,
    "valor": 100.0,
    "descripcion": "Criterio de costo para evaluación"
  }'
```

### Crear una Decisión

```bash
curl -X POST http://localhost:8080/api/v1/decisiones \
  -H "Content-Type: application/json" \
  -d '{
    "centro_logistico_id": "CL001",
    "prioridad": "ALTA"
  }'
```

### Confirmar una Decisión

```bash
curl -X POST http://localhost:8080/api/v1/decisiones/{decision_id}/confirmar
```

## Desarrollo

### Estructura de Capas

El proyecto sigue una arquitectura en capas:

1. **Handler**: Maneja las peticiones HTTP
2. **Service**: Contiene la lógica de negocio
3. **Repository**: Maneja el acceso a datos
4. **Models**: Define las entidades del dominio

### Agregar Nuevas Funcionalidades

1. Crear el modelo en `internal/models/`
2. Implementar el repositorio en `internal/repository/`
3. Crear el servicio en `internal/service/`
4. Implementar el handler en `internal/handler/`
5. Agregar las rutas en `internal/router/`

## Testing

```bash
# Ejecutar tests
go test ./...

# Ejecutar tests con cobertura
go test -cover ./...
```

## Monitoreo y Logs

La aplicación incluye:
- Logging estructurado
- Health checks
- Manejo de señales del sistema para shutdown graceful

## Contribución

1. Fork el proyecto
2. Crea una rama para tu feature (`git checkout -b feature/AmazingFeature`)
3. Commit tus cambios (`git commit -m 'Add some AmazingFeature'`)
4. Push a la rama (`git push origin feature/AmazingFeature`)
5. Abre un Pull Request

## Licencia

Este proyecto está bajo la Licencia MIT. Ver el archivo `LICENSE` para más detalles.
