package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"hot-coffee/internal/dal"
	"hot-coffee/models"
	"log/slog"
)

type InvService interface {
	CreateInvItems(items *[]models.InventoryItem) error
	CreateInvItem(item *models.InventoryItem) error
	GetInvItem(id string) (*models.InventoryItem, error)
	GetAllInvItems() (*[]models.InventoryItem, error)
	UpdateInvItem(id string, item *models.InventoryItem) error
	DeleteInvItem(id string) error
	CheckIngredients(ingredients []models.MenuItemIngredient, quantity int) (bool, error)
	DeductIngredients(ingredients []models.MenuItemIngredient, quantity int) error
	IsIngredientUsed(id string) bool
	SetMenuService(menuService MenuService)
}

type invService struct {
	inventoryRepo dal.InvRepo
	menuService   MenuService
	log           *slog.Logger
}

var (
	ErrInvalidInput          = errors.New("invalid input parameter")
	ErrInsufficientQuantity  = errors.New("insufficient quantity in inventory")
	ErrInventoryItemExists   = errors.New("inventory item already exists")
	ErrInventoryItemNotFound = errors.New("inventory item not found")
)

func NewInvService(inventoryRepo dal.InvRepo, log *slog.Logger) *invService {
	return &invService{
		inventoryRepo: inventoryRepo,
		log:           log,
	}
}

func (s *invService) SetMenuService(menuService MenuService) {
	s.menuService = menuService
}

func generateID() string {
	bytes := make([]byte, 8)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func (s invService) CreateInvItems(items *[]models.InventoryItem) error {
	s.log.Info("creating multiple inventory items", "count", len(*items))

	for i := range *items {
		if err := s.CreateInvItem(&(*items)[i]); err != nil {
			return fmt.Errorf("failed to create item with id %s: %w", (*items)[i].IngredientID, err)
		}
	}
	return nil
}

func (s invService) CreateInvItem(item *models.InventoryItem) error {
	s.log.Info("creating inventory item", "id", item.IngredientID)

	if item.IngredientID == "" {
		item.IngredientID = "inv_" + generateID()
	}

	existingItem, err := s.inventoryRepo.Get(item.IngredientID)
	if err != nil {
		s.log.Error("failed to check existing item", "error", err, "id", item.IngredientID)
		return fmt.Errorf("failed to check existing item: %w", err)
	}

	if existingItem != nil {
		s.log.Info("item already exists", "id", item.IngredientID)
		return ErrInventoryItemExists
	}

	if err := s.inventoryRepo.Create(item); err != nil {
		s.log.Error("failed to create item", "error", err, "id", item.IngredientID)
		return fmt.Errorf("failed to create item: %w", err)
	}
	return nil
}

func (s invService) GetInvItem(id string) (*models.InventoryItem, error) {
	s.log.Info("retrieving inventory item", "id", id)

	item, err := s.inventoryRepo.Get(id)
	if err != nil {
		s.log.Error("failed to get item", "error", err, "id", id)
		return nil, fmt.Errorf("failed to get item: %w", err)
	}

	if item == nil {
		return nil, ErrInventoryItemNotFound
	}

	return item, nil
}

func (s *invService) GetAllInvItems() (*[]models.InventoryItem, error) {
	s.log.Info("retrieving all inventory items")

	items, err := s.inventoryRepo.GetAll()
	if err != nil {
		s.log.Error("failed to get all items", "error", err)
		return nil, fmt.Errorf("failed to get all items: %w", err)
	}
	return items, nil
}

func (s invService) UpdateInvItem(id string, item *models.InventoryItem) error {
	s.log.Info("updating inventory item", "id", id)

	existingItem, err := s.inventoryRepo.Get(id)
	if err != nil {
		s.log.Error("failed to check existing item", "error", err, "id", id)
		return fmt.Errorf("failed to check existing item: %w", err)
	}

	if existingItem == nil {
		return ErrInventoryItemNotFound
	}

	if err := s.inventoryRepo.Update(item); err != nil {
		s.log.Error("failed to update item", "error", err, "id", id)
		return fmt.Errorf("failed to update item: %w", err)
	}
	return nil
}

func (s invService) DeleteInvItem(id string) error {
	s.log.Info("deleting inventory item", "id", id)

	existingItem, err := s.inventoryRepo.Get(id)
	if err != nil {
		s.log.Error("failed to check existing item", "error", err, "id", id)
		return fmt.Errorf("failed to check existing item: %w", err)
	}

	if existingItem == nil {
		return ErrInventoryItemNotFound
	}

	if s.menuService != nil && s.menuService.IsIngredientUsed(id) {
		return errors.New("cannot delete ingredient used in menu items")
	}

	if err := s.inventoryRepo.Delete(id); err != nil {
		s.log.Error("failed to delete item", "error", err, "id", id)
		return fmt.Errorf("failed to delete item: %w", err)
	}
	return nil
}

func (s invService) CheckIngredients(ingredients []models.MenuItemIngredient, quantity int) (bool, error) {
	s.log.Info("checking ingredients availability", "ingredients_count", len(ingredients), "quantity", quantity)

	for _, ingredient := range ingredients {
		item, err := s.inventoryRepo.Get(ingredient.IngredientID)
		if err != nil {
			s.log.Error("failed to get item for availability check",
				"error", err, "ingredient_id", ingredient.IngredientID)
			return false, fmt.Errorf("failed to check ingredient %s: %w", ingredient.IngredientID, err)
		}

		if item == nil {
			s.log.Info("ingredient not found", "ingredient_id", ingredient.IngredientID)
			return false, nil
		}

		requiredQuantity := ingredient.Quantity * float64(quantity)
		if item.Quantity < requiredQuantity {
			s.log.Info("insufficient quantity",
				"ingredient_id", ingredient.IngredientID,
				"available", item.Quantity,
				"required", requiredQuantity)
			return false, nil
		}
	}

	return true, nil
}

func (s invService) DeductIngredients(ingredients []models.MenuItemIngredient, quantity int) error {
	s.log.Info("deducting ingredients", "ingredients_count", len(ingredients), "quantity", quantity)

	for _, ingredient := range ingredients {
		item, err := s.inventoryRepo.Get(ingredient.IngredientID)
		if err != nil {
			s.log.Error("failed to get item for deduction",
				"error", err,
				"ingredient_id", ingredient.IngredientID)
			return fmt.Errorf("failed to deduct ingredient %s: %w",
				ingredient.IngredientID, err)
		}

		if item == nil {
			s.log.Info("ingredient not found", "ingredient_id", ingredient.IngredientID)
			return fmt.Errorf("ingredient not found: %s", ingredient.IngredientID)
		}

		if item.Quantity < ingredient.Quantity {
			s.log.Error("failed to deduct",
				"error", err,
				"ingredient_id", ingredient.IngredientID)
			return fmt.Errorf("failed to deduct ingredient")
		}

		item.Quantity -= ingredient.Quantity * float64(quantity)
		if err := s.inventoryRepo.Update(item); err != nil {
			s.log.Error("failed to update item after deduction",
				"error", err,
				"ingredient_id", ingredient.IngredientID)
			return fmt.Errorf("failed to update ingredient %s: %w",
				ingredient.IngredientID, err)
		}
	}

	return nil
}

func (s invService) IsIngredientUsed(id string) bool {
	if s.menuService == nil {
		return false
	}
	return s.menuService.IsIngredientUsed(id)
}
