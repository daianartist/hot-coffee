package validate

import (
	"hot-coffee/internal/util"
	"hot-coffee/models"
	"net/http"
)

func ValidateMenuItem(w http.ResponseWriter, item models.MenuItem) bool {
	if item.ID == "" {
		util.SendError(w, util.StatusBadRequest, "menu_id is required")
		return false
	}

	if item.Name == "" {
		util.SendError(w, util.StatusBadRequest, "menu name cannot be empty")
		return false
	}

	if item.Description == "" {
		util.SendError(w, util.StatusBadRequest, "description cannot be empty")
		return false
	}

	if item.Price <= 0 {
		util.SendError(w, util.StatusBadRequest, "price must be greater than zero")
		return false
	}

	if len(item.Ingredients) == 0 {
		util.SendError(w, util.StatusBadRequest, "at least one ingredient is required")
		return false
	}

	return true
}
