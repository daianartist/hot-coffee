package models

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var (
	validNameRegexp   = regexp.MustCompile(`^[A-Za-z ]+$`)
	validIngredientID = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
)

type InventoryItem struct {
	IngredientID string  `json:"ingredient_id"`
	Name         string  `json:"name"`
	Quantity     float64 `json:"quantity"`
	Unit         string  `json:"unit"`
}

func (i *InventoryItem) Validate() error {
	if err := i.validateFields(); err != nil {
		return fmt.Errorf("invalid inventory item: %v", err)
	}
	i.fmtFields()
	return nil
}

// IsValid сохраняет совместимость с обработчиками.
func (i *InventoryItem) IsValid() error {
	return i.Validate()
}

func (i *InventoryItem) validateFields() error {
	if i.IngredientID == "" || !validIngredientID.MatchString(i.IngredientID) {
		return errors.New("ingredient_id must be non-empty and alphanumeric with underscores only")
	}
	if i.Name == "" {
		return errors.New("inventory name cannot be empty")
	}
	if i.Quantity < 0 {
		return errors.New("quantity cannot be negative")
	}
	if !validNameRegexp.MatchString(i.Name) {
		return errors.New("name must contain only letters and spaces")
	}
	if !validateUnit(i.Unit) {
		return errors.New("unit can only be 'ml', 'g', or 'shots'")
	}
	return nil
}

func (i *InventoryItem) fmtFields() {
	i.Name = strings.Title(strings.TrimSpace(i.Name))
	i.Unit = strings.ToLower(strings.TrimSpace(i.Unit))
}

var validUnits = []string{"g", "ml", "shots"}

func validateUnit(unit string) bool {
	for _, u := range validUnits {
		if u == unit {
			return true
		}
	}
	return false
}
