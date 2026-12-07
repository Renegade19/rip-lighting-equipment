package ds

// LightingAttribute — справочник произвольных характеристик; единицу указывают в названии.
type LightingAttribute struct {
	AttributeID   int    `gorm:"column:attribute_id;primaryKey;size:32"`
	AttributeName string `gorm:"column:attribute_name;type:varchar(100);not null;uniqueIndex"`
}

func (LightingAttribute) TableName() string { return "lighting_attributes" }

// LightingEquipmentAttributeValue — вертикальная таблица связи м-м.
// Один атрибут имеет одно значение у конкретного светильника.
type LightingEquipmentAttributeValue struct {
	EquipmentID    int               `gorm:"column:equipment_id;primaryKey;size:32;autoIncrement:false"`
	AttributeID    int               `gorm:"column:attribute_id;primaryKey;size:32;autoIncrement:false"`
	AttributeValue string            `gorm:"column:attribute_value;type:varchar(500);not null"`
	Equipment      LightingEquipment `gorm:"belongsTo:Equipment;foreignKey:EquipmentID;references:EquipmentID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	Attribute      LightingAttribute `gorm:"belongsTo:Attribute;foreignKey:AttributeID;references:AttributeID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
}

func (LightingEquipmentAttributeValue) TableName() string {
	return "lighting_equipment_attribute_values"
}

type LightingAttributeSerializer struct {
	AttributeID   int    `json:"attributeId"`
	AttributeName string `json:"attributeName"`
}

// LightingEquipmentAttributeSerializer содержит имя из общего справочника и значение выбранной модели.
type LightingEquipmentAttributeSerializer struct {
	AttributeID    int    `json:"attributeId"`
	AttributeName  string `json:"attributeName"`
	AttributeValue string `json:"attributeValue"` // В ответе пустая строка означает отсутствие значения.
}

// Идентификатор справочника назначается сервером; клиент передаёт имя и значение.
type LightingEquipmentAttributeInput struct {
	AttributeName  string `json:"attributeName"`
	AttributeValue string `json:"attributeValue"`
}
type SetLightingEquipmentAttributesSerializer struct {
	Attributes *[]LightingEquipmentAttributeInput `json:"attributes"`
}
