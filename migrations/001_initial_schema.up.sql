-- Crear tabla de criterios de decisión
CREATE TABLE IF NOT EXISTS criterios_decision (
    criterio_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tipo VARCHAR(50) NOT NULL CHECK (tipo IN ('COSTO', 'TIEMPO_ENTREGA', 'CALIDAD', 'DISPONIBILIDAD', 'CONFIABILIDAD')),
    peso DECIMAL(3,2) NOT NULL CHECK (peso >= 0 AND peso <= 1),
    valor DECIMAL(10,2) NOT NULL CHECK (valor >= 0),
    descripcion TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Crear tabla de proveedores recomendados
CREATE TABLE IF NOT EXISTS proveedores_recomendados (
    proveedor_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    puntuacion INTEGER NOT NULL CHECK (puntuacion >= 1 AND puntuacion <= 100),
    costo_unitario DECIMAL(10,2) NOT NULL CHECK (costo_unitario >= 0),
    tiempo_entrega_dias INTEGER NOT NULL CHECK (tiempo_entrega_dias >= 1),
    confiabilidad DECIMAL(3,2) NOT NULL CHECK (confiabilidad >= 0 AND confiabilidad <= 1),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Crear tabla de recomendaciones de aprovisionamiento
CREATE TABLE IF NOT EXISTS recomendaciones_aprovisionamiento (
    recomendacion_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tipo VARCHAR(50) NOT NULL CHECK (tipo IN ('REABASTECIMIENTO_NORMAL', 'REABASTECIMIENTO_URGENTE', 'PREVENTIVO', 'POR_PROMOCION')),
    producto_id VARCHAR(100) NOT NULL,
    cantidad_recomendada INTEGER NOT NULL CHECK (cantidad_recomendada > 0),
    proveedor_id UUID NOT NULL REFERENCES proveedores_recomendados(proveedor_id),
    fecha_recomendacion TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    justificacion TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Crear tabla de toma de decisiones de aprovisionamiento
CREATE TABLE IF NOT EXISTS toma_decisiones_aprovisionamiento (
    decision_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    centro_logistico_id VARCHAR(100) NOT NULL,
    estado VARCHAR(50) NOT NULL CHECK (estado IN ('PENDIENTE', 'CONFIRMADA', 'EJECUTANDOSE', 'COMPLETADA', 'CANCELADA')),
    fecha_creacion TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    fecha_ejecucion TIMESTAMP WITH TIME ZONE,
    prioridad VARCHAR(50) NOT NULL CHECK (prioridad IN ('BAJA', 'MEDIA', 'ALTA', 'CRITICA')),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Crear tabla de items de decisión
CREATE TABLE IF NOT EXISTS items_decision (
    item_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    decision_id UUID NOT NULL REFERENCES toma_decisiones_aprovisionamiento(decision_id) ON DELETE CASCADE,
    producto_id VARCHAR(100) NOT NULL,
    cantidad INTEGER NOT NULL CHECK (cantidad > 0),
    unidad_medida VARCHAR(50) NOT NULL,
    proveedor_seleccionado VARCHAR(100) NOT NULL,
    fecha_esperada_entrega TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Crear tabla de resultados de ejecución
CREATE TABLE IF NOT EXISTS resultados_ejecucion (
    ejecucion_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    decision_id UUID NOT NULL REFERENCES toma_decisiones_aprovisionamiento(decision_id) ON DELETE CASCADE,
    estado VARCHAR(50) NOT NULL CHECK (estado IN ('PENDIENTE', 'EXITOSA', 'FALLIDA', 'PARCIAL')),
    fecha_inicio TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    fecha_fin TIMESTAMP WITH TIME ZONE,
    mensaje_resultado TEXT NOT NULL,
    errores TEXT[], -- Array de strings para los errores
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Crear tabla de relación entre decisiones y criterios
CREATE TABLE IF NOT EXISTS decisiones_criterios (
    decision_id UUID NOT NULL REFERENCES toma_decisiones_aprovisionamiento(decision_id) ON DELETE CASCADE,
    criterio_id UUID NOT NULL REFERENCES criterios_decision(criterio_id) ON DELETE CASCADE,
    PRIMARY KEY (decision_id, criterio_id)
);

-- Crear tabla de relación entre decisiones y recomendaciones
CREATE TABLE IF NOT EXISTS decisiones_recomendaciones (
    decision_id UUID NOT NULL REFERENCES toma_decisiones_aprovisionamiento(decision_id) ON DELETE CASCADE,
    recomendacion_id UUID NOT NULL REFERENCES recomendaciones_aprovisionamiento(recomendacion_id) ON DELETE CASCADE,
    PRIMARY KEY (decision_id, recomendacion_id)
);

-- Crear índices para mejorar el rendimiento
CREATE INDEX IF NOT EXISTS idx_toma_decisiones_estado ON toma_decisiones_aprovisionamiento(estado);
CREATE INDEX IF NOT EXISTS idx_toma_decisiones_prioridad ON toma_decisiones_aprovisionamiento(prioridad);
CREATE INDEX IF NOT EXISTS idx_toma_decisiones_centro_logistico ON toma_decisiones_aprovisionamiento(centro_logistico_id);
CREATE INDEX IF NOT EXISTS idx_items_decision_decision_id ON items_decision(decision_id);
CREATE INDEX IF NOT EXISTS idx_resultados_ejecucion_decision_id ON resultados_ejecucion(decision_id);
CREATE INDEX IF NOT EXISTS idx_recomendaciones_producto_id ON recomendaciones_aprovisionamiento(producto_id);
CREATE INDEX IF NOT EXISTS idx_recomendaciones_tipo ON recomendaciones_aprovisionamiento(tipo);

-- Crear función para actualizar updated_at automáticamente
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Crear triggers para actualizar updated_at
CREATE TRIGGER update_criterios_decision_updated_at BEFORE UPDATE ON criterios_decision FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_proveedores_recomendados_updated_at BEFORE UPDATE ON proveedores_recomendados FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_recomendaciones_aprovisionamiento_updated_at BEFORE UPDATE ON recomendaciones_aprovisionamiento FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_toma_decisiones_aprovisionamiento_updated_at BEFORE UPDATE ON toma_decisiones_aprovisionamiento FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_items_decision_updated_at BEFORE UPDATE ON items_decision FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_resultados_ejecucion_updated_at BEFORE UPDATE ON resultados_ejecucion FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
