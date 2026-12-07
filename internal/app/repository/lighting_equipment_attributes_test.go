package repository

import (
	"errors"
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"lighting-equipment/internal/app/ds"
	"os"
	"testing"
	"time"
)

// Проверка на настоящем PostgreSQL; все тестовые записи откатываются.
func TestLightingEquipmentAttributesPostgres(t *testing.T) {
	dsn := os.Getenv("LIGHTING_TEST_DSN")
	if dsn == "" {
		t.Skip("set LIGHTING_TEST_DSN for PostgreSQL integration")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	r := &Repository{db: tx}
	u := ds.LightingUser{Login: fmt.Sprintf("attr-test-%d", time.Now().UnixNano()), FullName: "Тест"}
	if err = tx.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	equipment := ds.LightingEquipment{EquipmentName: "Тест характеристик", CreatorID: u.UserID, EquipmentStatus: ds.LightingEquipmentStatusPublished, ImageName: "test.jpg", VideoName: "test.mp4"}
	if err = tx.Omit("Creator").Create(&equipment).Error; err != nil {
		t.Fatal(err)
	}
	input := []ds.LightingEquipmentAttributeInput{{AttributeName: "Тестовый цоколь", AttributeValue: "E27"}, {AttributeName: "Тестовая температура, К", AttributeValue: "2700"}}
	assertValues := func(attributes []ds.LightingEquipmentAttributeSerializer, socket, temperature string) {
		t.Helper()
		values := make(map[string]string, len(attributes))
		for _, attribute := range attributes {
			values[attribute.AttributeName] = attribute.AttributeValue
		}
		for name, want := range map[string]string{input[0].AttributeName: socket, input[1].AttributeName: temperature} {
			if got, ok := values[name]; !ok || got != want {
				t.Fatalf("attribute %q: found=%v, got %q, want %q", name, ok, got, want)
			}
		}
	}
	result, err := r.SetLightingEquipmentAttributes(u.UserID, equipment.EquipmentID, input)
	if err != nil {
		t.Fatal(err)
	}
	assertValues(result, "E27", "2700")
	if _, err = r.SetLightingEquipmentAttributes(u.UserID+10000, equipment.EquipmentID, nil); !errors.Is(err, ErrForeignLightingEquipment) {
		t.Fatalf("foreign owner: %v", err)
	}
	unchanged, err := loadLightingEquipmentAttributes(tx, equipment.EquipmentID)
	if err != nil {
		t.Fatal(err)
	}
	assertValues(unchanged, "E27", "2700")
	result, err = r.SetLightingEquipmentAttributes(u.UserID, equipment.EquipmentID, input[:1])
	if err != nil {
		t.Fatal(err)
	}
	assertValues(result, "E27", "")
	feed, err := r.GetLightingEquipmentForFeed(0, equipment.EquipmentID, false)
	if err != nil {
		t.Fatal(err)
	}
	assertValues(feed.Attributes, "E27", "")
	result, err = r.SetLightingEquipmentAttributes(u.UserID, equipment.EquipmentID, []ds.LightingEquipmentAttributeInput{})
	if err != nil {
		t.Fatal(err)
	}
	assertValues(result, "", "")
	var total int64
	tx.Model(&ds.LightingAttribute{}).Where("attribute_name IN ?", []string{input[0].AttributeName, input[1].AttributeName}).Count(&total)
	if total != 2 {
		t.Fatal("dictionary removed")
	}
	if err = r.DeleteLightingEquipment(u.UserID, equipment.EquipmentID); err != nil {
		t.Fatal(err)
	}
	if _, err = r.SetLightingEquipmentAttributes(u.UserID, equipment.EquipmentID, input); !errors.Is(err, ErrLightingEquipmentNotFound) {
		t.Fatalf("deleted: %v", err)
	}
	draft, err := r.CreateDraftLightingEquipment(u.UserID, "Черновик с характеристиками", "test.jpg", "test.mp4")
	if err != nil {
		t.Fatal(err)
	}
	assertValues(draft.Attributes, "", "")
	published, err := r.PublishLightingEquipment(u.UserID, draft.EquipmentID, "Описание", 4.8, 300, &input)
	if err != nil {
		t.Fatal(err)
	}
	assertValues(published.Attributes, "E27", "2700")
	otherAttributes, err := loadLightingEquipmentAttributes(tx, equipment.EquipmentID)
	if err != nil {
		t.Fatal(err)
	}
	assertValues(otherAttributes, "", "")
	_, err = r.PublishLightingEquipment(u.UserID, draft.EquipmentID, "Повтор", 4.8, 300, &[]ds.LightingEquipmentAttributeInput{})
	if !errors.Is(err, ErrLightingEquipmentNotDraft) {
		t.Fatalf("repeat publish: %v", err)
	}
	unchanged, err = loadLightingEquipmentAttributes(tx, draft.EquipmentID)
	if err != nil {
		t.Fatal(err)
	}
	assertValues(unchanged, "E27", "2700")
}
