package repository

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"lighting-equipment/internal/app/ds"
)

func (r *Repository) GetLightingAttributes() ([]ds.LightingAttribute, error) {
	attributes := []ds.LightingAttribute{}
	err := r.db.Order("attribute_name ASC").Find(&attributes).Error
	return attributes, err
}
func loadLightingEquipmentAttributes(db *gorm.DB, equipmentID int) ([]ds.LightingEquipmentAttributeSerializer, error) {
	attributes := []ds.LightingEquipmentAttributeSerializer{}
	err := db.Table("lighting_attributes AS a").
		Select("a.attribute_id, a.attribute_name, COALESCE(v.attribute_value, '') AS attribute_value").
		Joins("LEFT JOIN lighting_equipment_attribute_values AS v ON v.attribute_id = a.attribute_id AND v.equipment_id = ?", equipmentID).
		Order("a.attribute_name ASC").Scan(&attributes).Error
	return attributes, err
}

// Полная замена набора внутри транзакции: [] удаляет все значения конкретной модели.
// Общий справочник и характеристики других светильников не удаляются.
func replaceLightingEquipmentAttributes(tx *gorm.DB, equipmentID int, attributes []ds.LightingEquipmentAttributeInput) error {
	if err := tx.Where("equipment_id = ?", equipmentID).Delete(&ds.LightingEquipmentAttributeValue{}).Error; err != nil {
		return err
	}
	for _, input := range attributes {
		attribute := ds.LightingAttribute{AttributeName: input.AttributeName}
		if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "attribute_name"}}, DoNothing: true}).Create(&attribute).Error; err != nil {
			return err
		}
		if err := tx.Where("attribute_name = ?", input.AttributeName).Take(&attribute).Error; err != nil {
			return err
		}
		value := ds.LightingEquipmentAttributeValue{EquipmentID: equipmentID, AttributeID: attribute.AttributeID, AttributeValue: input.AttributeValue}
		if err := tx.Omit(clause.Associations).Create(&value).Error; err != nil {
			return err
		}
	}
	return nil
}
func (r *Repository) SetLightingEquipmentAttributes(creatorID, equipmentID int, attributes []ds.LightingEquipmentAttributeInput) ([]ds.LightingEquipmentAttributeSerializer, error) {
	var result []ds.LightingEquipmentAttributeSerializer
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if _, err := lockOwnLightingEquipment(tx, creatorID, equipmentID); err != nil {
			return err
		}
		if err := replaceLightingEquipmentAttributes(tx, equipmentID, attributes); err != nil {
			return err
		}
		var err error
		result, err = loadLightingEquipmentAttributes(tx, equipmentID)
		return err
	})
	return result, err
}
