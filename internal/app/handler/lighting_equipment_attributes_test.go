package handler

import (
	"lighting-equipment/internal/app/ds"
	"strings"
	"testing"
)

func TestValidateLightingEquipmentAttributes(t *testing.T) {
	cases := []struct {
		name    string
		rows    []ds.LightingEquipmentAttributeInput
		invalid bool
	}{
		{"пустой набор", nil, false},
		{"пробелы", []ds.LightingEquipmentAttributeInput{{AttributeName: " Цоколь ", AttributeValue: " E27 "}}, false},
		{"пустое имя", []ds.LightingEquipmentAttributeInput{{AttributeName: " ", AttributeValue: "E27"}}, true},
		{"пустое значение", []ds.LightingEquipmentAttributeInput{{AttributeName: "Цоколь", AttributeValue: " "}}, true},
		{"повтор имени после trim", []ds.LightingEquipmentAttributeInput{{AttributeName: "Цоколь", AttributeValue: "E27"}, {AttributeName: " Цоколь ", AttributeValue: "E14"}}, true},
		{"unicode 100 символов", []ds.LightingEquipmentAttributeInput{{AttributeName: strings.Repeat("я", 100), AttributeValue: "Да"}}, false},
		{"слишком длинное имя", []ds.LightingEquipmentAttributeInput{{AttributeName: strings.Repeat("я", 101), AttributeValue: "Да"}}, true},
		{"слишком длинное значение", []ds.LightingEquipmentAttributeInput{{AttributeName: "Описание", AttributeValue: strings.Repeat("я", 501)}}, true},
		{"51 строка", make([]ds.LightingEquipmentAttributeInput, 51), true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := validateLightingEquipmentAttributes(c.rows)
			if (err != nil) != c.invalid {
				t.Fatalf("unexpected validation: %v", err)
			}
		})
	}
}
