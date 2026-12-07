package handler

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"lighting-equipment/internal/app/ds"
	"net/http"
	"strings"
	"unicode/utf8"
)

func validateLightingEquipmentAttributes(attributes []ds.LightingEquipmentAttributeInput) error {
	if len(attributes) > 50 {
		return errors.New("attributes: не более 50 характеристик")
	}
	seen := map[string]bool{}
	for i := range attributes {
		a := &attributes[i]
		a.AttributeName = strings.TrimSpace(a.AttributeName)
		a.AttributeValue = strings.TrimSpace(a.AttributeValue)
		if a.AttributeName == "" || utf8.RuneCountInString(a.AttributeName) > 100 {
			return fmt.Errorf("attributes[%d].attributeName: от 1 до 100 символов", i)
		}
		if a.AttributeValue == "" || utf8.RuneCountInString(a.AttributeValue) > 500 {
			return fmt.Errorf("attributes[%d].attributeValue: от 1 до 500 символов", i)
		}
		if seen[a.AttributeName] {
			return fmt.Errorf("attributes: повторяется характеристика %s", a.AttributeName)
		}
		seen[a.AttributeName] = true
	}
	return nil
}

// GetLightingAttributes godoc
// @Summary Справочник характеристик светильников
// @Description Наименования произвольных атрибутов. Значения находятся в подробном ответе ленты.
// @Tags lighting-equipment
// @Produce json
// @Success 200 {array} ds.LightingAttributeSerializer
// @Router /lighting-equipment/attributes [get]
func (h *Handler) GetLightingAttributes(ctx *gin.Context) {
	attributes, err := h.Repository.GetLightingAttributes()
	if err != nil {
		h.repositoryErrorHandler(ctx, err)
		return
	}
	result := make([]ds.LightingAttributeSerializer, 0, len(attributes))
	for _, a := range attributes {
		result = append(result, ds.LightingAttributeSerializer{AttributeID: a.AttributeID, AttributeName: a.AttributeName})
	}
	ctx.JSON(http.StatusOK, result)
}

// SetLightingEquipmentAttributes godoc
// @Summary Заменить характеристики своего светильника
// @Description Полная замена набора у своего черновика или опубликованного светильника; пустой массив удаляет все его значения. Новые имена добавляются в общий справочник. Ответ включает весь справочник, для незаполненных атрибутов значение пустое.
// @Tags lighting-equipment
// @Accept json
// @Produce json
// @Param equipment_id path int true "Ид светильника"
// @Param request body ds.SetLightingEquipmentAttributesSerializer true "Наименования и значения; attributes обязателен, [] очищает набор"
// @Success 200 {array} ds.LightingEquipmentAttributeSerializer
// @Failure 400 {object} ds.StatusSerializer
// @Failure 401 {object} ds.StatusSerializer
// @Failure 403 {object} ds.StatusSerializer
// @Failure 404 {object} ds.StatusSerializer
// @Security BearerAuth
// @Router /lighting-equipment/{equipment_id}/attributes [put]
func (h *Handler) SetLightingEquipmentAttributes(ctx *gin.Context) {
	id, err := parseEquipmentID(ctx)
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}
	var request ds.SetLightingEquipmentAttributesSerializer
	if err = ctx.ShouldBindJSON(&request); err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, errInvalidJSON)
		return
	}
	if request.Attributes == nil {
		h.errorHandler(ctx, http.StatusBadRequest, errors.New("attributes: укажите массив; [] удаляет все значения"))
		return
	}
	if err = validateLightingEquipmentAttributes(*request.Attributes); err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}
	result, err := h.Repository.SetLightingEquipmentAttributes(getCurrentLightingUserID(ctx), id, *request.Attributes)
	if err != nil {
		h.repositoryErrorHandler(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, result)
}
