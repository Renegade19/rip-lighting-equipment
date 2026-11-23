-- Добавление примеров характеристик в существующую БД без изменения светильников.
-- Повторный запуск сохраняет ранее установленные значения.
BEGIN;
INSERT INTO lighting_attributes(attribute_name) VALUES ('Цоколь'), ('Управление'), ('Колба')
ON CONFLICT (attribute_name) DO NOTHING;
INSERT INTO lighting_equipment_attribute_values(equipment_id, attribute_id, attribute_value)
SELECT e.equipment_id, a.attribute_id, sample.value
FROM (VALUES
 (1, 'Цоколь', 'E27'), (1, 'Управление', 'Matter'),
 (2, 'Цоколь', 'E27'), (2, 'Колба', 'Золотистая'),
 (3, 'Цоколь', 'E27'), (3, 'Колба', 'Дымчатая'),
 (4, 'Цоколь', 'E14'), (7, 'Цоколь', 'E27')
) AS sample(equipment_id, name, value)
JOIN lighting_equipment e ON e.equipment_id=sample.equipment_id
JOIN lighting_attributes a ON a.attribute_name=sample.name
ON CONFLICT (equipment_id, attribute_id) DO NOTHING;
COMMIT;
