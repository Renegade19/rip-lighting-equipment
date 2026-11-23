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
	result, err := r.SetLightingEquipmentAttributes(u.UserID, equipment.EquipmentID, input)
	if err != nil || len(result) != 2 {
		t.Fatalf("create: %v %v", result, err)
	}
	if _, err = r.SetLightingEquipmentAttributes(u.UserID+10000, equipment.EquipmentID, nil); !errors.Is(err, ErrForeignLightingEquipment) {
		t.Fatalf("foreign owner: %v", err)
	}
	unchanged, _ := loadLightingEquipmentAttributes(tx, equipment.EquipmentID)
	if len(unchanged) != 2 {
		t.Fatal("foreign request changed values")
	}
	result, err = r.SetLightingEquipmentAttributes(u.UserID, equipment.EquipmentID, input[:1])
	if err != nil || len(result) != 1 {
		t.Fatalf("replace/remove: %v", err)
	}
	feed, err := r.GetLightingEquipmentForFeed(0, equipment.EquipmentID, false)
	if err != nil || len(feed.Attributes) != 1 || feed.Attributes[0].AttributeValue != "E27" {
		t.Fatalf("feed: %v %v", feed, err)
	}
	result, err = r.SetLightingEquipmentAttributes(u.UserID, equipment.EquipmentID, []ds.LightingEquipmentAttributeInput{})
	if err != nil || result == nil || len(result) != 0 {
		t.Fatalf("clear: %v %v", result, err)
	}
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
	published, err := r.PublishLightingEquipment(u.UserID, draft.EquipmentID, "Описание", 4.8, 300, &input)
	if err != nil || len(published.Attributes) != 2 {
		t.Fatalf("publish attributes: %v %v", published, err)
	}
	_, err = r.PublishLightingEquipment(u.UserID, draft.EquipmentID, "Повтор", 4.8, 300, &[]ds.LightingEquipmentAttributeInput{})
	if !errors.Is(err, ErrLightingEquipmentNotDraft) {
		t.Fatalf("repeat publish: %v", err)
	}
	unchanged, err = loadLightingEquipmentAttributes(tx, draft.EquipmentID)
	if err != nil || len(unchanged) != 2 {
		t.Fatal("failed publish changed attributes")
	}

}
