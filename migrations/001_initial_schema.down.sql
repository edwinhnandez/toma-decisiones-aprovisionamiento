-- Eliminar triggers
DROP TRIGGER IF EXISTS update_criterios_decision_updated_at ON criterios_decision;
DROP TRIGGER IF EXISTS update_proveedores_recomendados_updated_at ON proveedores_recomendados;
DROP TRIGGER IF EXISTS update_recomendaciones_aprovisionamiento_updated_at ON recomendaciones_aprovisionamiento;
DROP TRIGGER IF EXISTS update_toma_decisiones_aprovisionamiento_updated_at ON toma_decisiones_aprovisionamiento;
DROP TRIGGER IF EXISTS update_items_decision_updated_at ON items_decision;
DROP TRIGGER IF EXISTS update_resultados_ejecucion_updated_at ON resultados_ejecucion;

-- Eliminar función
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Eliminar índices
DROP INDEX IF EXISTS idx_criterios_decision_updated_at;
DROP INDEX IF EXISTS idx_proveedores_recomendados_updated_at;
DROP INDEX IF EXISTS idx_recomendaciones_aprovisionamiento_updated_at;
DROP INDEX IF EXISTS idx_toma_decisiones_aprovisionamiento_updated_at;
DROP INDEX IF EXISTS idx_items_decision_updated_at;
DROP INDEX IF EXISTS idx_resultados_ejecucion_updated_at;
DROP INDEX IF EXISTS idx_toma_decisiones_estado;
DROP INDEX IF EXISTS idx_toma_decisiones_prioridad;
DROP INDEX IF EXISTS idx_toma_decisiones_centro_logistico;
DROP INDEX IF EXISTS idx_items_decision_decision_id;
DROP INDEX IF EXISTS idx_resultados_ejecucion_decision_id;
DROP INDEX IF EXISTS idx_recomendaciones_producto_id;
DROP INDEX IF EXISTS idx_recomendaciones_tipo;

-- Eliminar tablas de relación
DROP TABLE IF EXISTS decisiones_recomendaciones;
DROP TABLE IF EXISTS decisiones_criterios;

-- Eliminar tablas principales
DROP TABLE IF EXISTS resultados_ejecucion;
DROP TABLE IF EXISTS items_decision;
DROP TABLE IF EXISTS toma_decisiones_aprovisionamiento;
DROP TABLE IF EXISTS recomendaciones_aprovisionamiento;
DROP TABLE IF EXISTS proveedores_recomendados;
DROP TABLE IF EXISTS criterios_decision;
