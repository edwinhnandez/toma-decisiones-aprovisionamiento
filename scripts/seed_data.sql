-- Script para insertar datos de ejemplo en la base de datos
-- Este script se puede ejecutar después de las migraciones para tener datos de prueba

-- Insertar criterios de decisión de ejemplo
INSERT INTO criterios_decision (criterio_id, tipo, peso, valor, descripcion) VALUES
('550e8400-e29b-41d4-a716-446655440001', 'COSTO', 0.3, 85.5, 'Criterio de evaluación basado en el costo del producto'),
('550e8400-e29b-41d4-a716-446655440002', 'TIEMPO_ENTREGA', 0.25, 90.0, 'Criterio de evaluación basado en el tiempo de entrega'),
('550e8400-e29b-41d4-a716-446655440003', 'CALIDAD', 0.2, 88.0, 'Criterio de evaluación basado en la calidad del producto'),
('550e8400-e29b-41d4-a716-446655440004', 'DISPONIBILIDAD', 0.15, 92.0, 'Criterio de evaluación basado en la disponibilidad del proveedor'),
('550e8400-e29b-41d4-a716-446655440005', 'CONFIABILIDAD', 0.1, 95.0, 'Criterio de evaluación basado en la confiabilidad del proveedor');

-- Insertar proveedores recomendados de ejemplo
INSERT INTO proveedores_recomendados (proveedor_id, puntuacion, costo_unitario, tiempo_entrega_dias, confiabilidad) VALUES
('660e8400-e29b-41d4-a716-446655440001', 85, 25.50, 7, 0.9),
('660e8400-e29b-41d4-a716-446655440002', 78, 22.30, 5, 0.85),
('660e8400-e29b-41d4-a716-446655440003', 92, 28.75, 10, 0.95),
('660e8400-e29b-41d4-a716-446655440004', 80, 24.00, 6, 0.88),
('660e8400-e29b-41d4-a716-446655440005', 88, 26.20, 8, 0.92);

-- Insertar recomendaciones de aprovisionamiento de ejemplo
INSERT INTO recomendaciones_aprovisionamiento (recomendacion_id, tipo, producto_id, cantidad_recomendada, proveedor_id, justificacion) VALUES
('770e8400-e29b-41d4-a716-446655440001', 'REABASTECIMIENTO_NORMAL', 'PROD001', 100, '660e8400-e29b-41d4-a716-446655440001', 'Reabastecimiento normal basado en demanda histórica'),
('770e8400-e29b-41d4-a716-446655440002', 'REABASTECIMIENTO_URGENTE', 'PROD002', 50, '660e8400-e29b-41d4-a716-446655440002', 'Reabastecimiento urgente por agotamiento de stock'),
('770e8400-e29b-41d4-a716-446655440003', 'PREVENTIVO', 'PROD003', 200, '660e8400-e29b-41d4-a716-446655440003', 'Reabastecimiento preventivo para temporada alta'),
('770e8400-e29b-41d4-a716-446655440004', 'POR_PROMOCION', 'PROD004', 150, '660e8400-e29b-41d4-a716-446655440004', 'Reabastecimiento por promoción especial');

-- Insertar decisiones de aprovisionamiento de ejemplo
INSERT INTO toma_decisiones_aprovisionamiento (decision_id, centro_logistico_id, estado, fecha_creacion, prioridad) VALUES
('880e8400-e29b-41d4-a716-446655440001', 'CL001', 'PENDIENTE', CURRENT_TIMESTAMP, 'ALTA'),
('880e8400-e29b-41d4-a716-446655440002', 'CL002', 'CONFIRMADA', CURRENT_TIMESTAMP, 'MEDIA'),
('880e8400-e29b-41d4-a716-446655440003', 'CL001', 'EJECUTANDOSE', CURRENT_TIMESTAMP, 'CRITICA'),
('880e8400-e29b-41d4-a716-446655440004', 'CL003', 'COMPLETADA', CURRENT_TIMESTAMP, 'BAJA'),
('880e8400-e29b-41d4-a716-446655440005', 'CL002', 'CANCELADA', CURRENT_TIMESTAMP, 'MEDIA');

-- Insertar items de decisión de ejemplo
INSERT INTO items_decision (item_id, decision_id, producto_id, cantidad, unidad_medida, proveedor_seleccionado, fecha_esperada_entrega) VALUES
('990e8400-e29b-41d4-a716-446655440001', '880e8400-e29b-41d4-a716-446655440001', 'PROD001', 100, 'UNIDADES', 'PROV001', CURRENT_TIMESTAMP + INTERVAL '7 days'),
('990e8400-e29b-41d4-a716-446655440002', '880e8400-e29b-41d4-a716-446655440002', 'PROD002', 50, 'UNIDADES', 'PROV002', CURRENT_TIMESTAMP + INTERVAL '5 days'),
('990e8400-e29b-41d4-a716-446655440003', '880e8400-e29b-41d4-a716-446655440003', 'PROD003', 200, 'UNIDADES', 'PROV003', CURRENT_TIMESTAMP + INTERVAL '10 days'),
('990e8400-e29b-41d4-a716-446655440004', '880e8400-e29b-41d4-a716-446655440004', 'PROD004', 150, 'UNIDADES', 'PROV004', CURRENT_TIMESTAMP + INTERVAL '6 days');

-- Insertar resultados de ejecución de ejemplo
INSERT INTO resultados_ejecucion (ejecucion_id, decision_id, estado, fecha_inicio, fecha_fin, mensaje_resultado, errores) VALUES
('aa0e8400-e29b-41d4-a716-446655440001', '880e8400-e29b-41d4-a716-446655440003', 'EXITOSA', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP + INTERVAL '2 hours', 'Ejecución completada exitosamente', '{}'),
('aa0e8400-e29b-41d4-a716-446655440002', '880e8400-e29b-41d4-a716-446655440004', 'EXITOSA', CURRENT_TIMESTAMP - INTERVAL '1 day', CURRENT_TIMESTAMP - INTERVAL '1 day' + INTERVAL '1 hour', 'Decisión ejecutada y completada', '{}'),
('aa0e8400-e29b-41d4-a716-446655440003', '880e8400-e29b-41d4-a716-446655440005', 'FALLIDA', CURRENT_TIMESTAMP - INTERVAL '2 days', CURRENT_TIMESTAMP - INTERVAL '2 days' + INTERVAL '30 minutes', 'Ejecución fallida por problemas de proveedor', '{"Proveedor no disponible", "Error de comunicación"}');

-- Insertar relaciones entre decisiones y criterios
INSERT INTO decisiones_criterios (decision_id, criterio_id) VALUES
('880e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001'),
('880e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440002'),
('880e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440003'),
('880e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440001'),
('880e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440004'),
('880e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440002'),
('880e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440005');

-- Insertar relaciones entre decisiones y recomendaciones
INSERT INTO decisiones_recomendaciones (decision_id, recomendacion_id) VALUES
('880e8400-e29b-41d4-a716-446655440001', '770e8400-e29b-41d4-a716-446655440001'),
('880e8400-e29b-41d4-a716-446655440002', '770e8400-e29b-41d4-a716-446655440002'),
('880e8400-e29b-41d4-a716-446655440003', '770e8400-e29b-41d4-a716-446655440003'),
('880e8400-e29b-41d4-a716-446655440004', '770e8400-e29b-41d4-a716-446655440004');

-- Mostrar resumen de datos insertados
SELECT 'Criterios de decisión' as tabla, COUNT(*) as registros FROM criterios_decision
UNION ALL
SELECT 'Proveedores recomendados', COUNT(*) FROM proveedores_recomendados
UNION ALL
SELECT 'Recomendaciones de aprovisionamiento', COUNT(*) FROM recomendaciones_aprovisionamiento
UNION ALL
SELECT 'Decisiones de aprovisionamiento', COUNT(*) FROM toma_decisiones_aprovisionamiento
UNION ALL
SELECT 'Items de decisión', COUNT(*) FROM items_decision
UNION ALL
SELECT 'Resultados de ejecución', COUNT(*) FROM resultados_ejecucion
UNION ALL
SELECT 'Relaciones decisión-criterio', COUNT(*) FROM decisiones_criterios
UNION ALL
SELECT 'Relaciones decisión-recomendación', COUNT(*) FROM decisiones_recomendaciones;
