package validate

import (
	"hot-coffee/internal/util"
	"hot-coffee/models"
	"net/http"
	"regexp"
)

// ValidateInventoryItem performs field validation for inventory items.
// Returns true if valid; otherwise sends a JSON error response and returns false.
func ValidateInventoryItem(w http.ResponseWriter, item models.InventoryItem) bool {
	if item.IngredientID == "" {
		util.SendError(w, util.StatusBadRequest, "ingredient_id cannot be empty")
		return false
	}

	if item.Name == "" {
		util.SendError(w, util.StatusBadRequest, "name cannot be empty")
		return false
	}

	if item.Quantity <= 0 {
		util.SendError(w, util.StatusBadRequest, "quantity must be greater than zero")
		return false
	}

	if item.Unit == "" {
		util.SendError(w, util.StatusBadRequest, "unit is required (mg/g/kg/oz/lb/ml/l/dl/fl oz/pc/dozen/cup/tsp/tbsp/shots)")
		return false
	}

	if !IsValidUnit(item.Unit) {
		util.SendError(w, util.StatusBadRequest, "invalid unit of measurement")
		return false
	}

	return true
}

// IsValidIngredientID checks if ingredient_id follows allowed format.
func IsValidIngredientID(id string) bool {
	if id == "" {
		return false
	}

	// alphanumeric, 3–20 chars
	pattern := `^[a-zA-Z0-9]{3,20}$`
	match, _ := regexp.MatchString(pattern, id)
	return match
}

// IsValidUnit returns true if the unit is in the allowed list.
func IsValidUnit(unit string) bool {
	allowed := []string{
		"mg", "g", "kg", "oz", "lb",
		"ml", "l", "cl", "dl", "fl oz",
		"pc", "dozen", "cup", "tsp", "tbsp",
		"shots",
	}

	for _, u := range allowed {
		if u == unit {
			return true
		}
	}
	return false
}
