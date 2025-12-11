package service

import (
	"errors"
	"hot-coffee/internal/dal"
	util "hot-coffee/internal/util"
	"hot-coffee/models"
)

// business logic for inventory.
type InventoryService interface {
	GetAll() ([]models.InventoryItem, error)
	GetByID(id string) (*models.InventoryItem, error)
	Create(item models.InventoryItem) error
	Update(item models.InventoryItem) error
	Delete(id string) error
}

type inventoryService struct {
	repo dal.InventoryRepository
}

func NewInventoryService(repo dal.InventoryRepository) InventoryService {
	return &inventoryService{repo: repo}
}

func (s *inventoryService) GetAll() ([]models.InventoryItem, error) {
	return s.repo.GetAll()
}

func (s *inventoryService) GetByID(id string) (*models.InventoryItem, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}
	return s.repo.GetByID(id)
}

func (s *inventoryService) Create(item models.InventoryItem) error {
	if err := validateInventoryItem(item); err != nil {
		return err
	}

	existing, err := s.repo.GetByID(item.IngredientID)
	if err != nil && err != util.ErrNotFound {
		return err
	}
	if err == nil && existing != nil {
		return errors.New("inventory with this ingredient_id already exists")
	}

	return s.repo.Save(item)
}

func (s *inventoryService) Update(item models.InventoryItem) error {
	if err := validateInventoryItem(item); err != nil {
		return err
	}
	return s.repo.Update(item)
}

func (s *inventoryService) Delete(id string) error {
	if id == "" {
		return errors.New("id is required")
	}
	return s.repo.Delete(id)
}

func validateInventoryItem(item models.InventoryItem) error {
	if item.IngredientID == "" {
		return errors.New("ingredient_id is required")
	}
	if item.Name == "" {
		return errors.New("name is required")
	}
	if item.Quantity < 0 {
		return errors.New("quantity cannot be negative")
	}
	if item.Unit == "" {
		return errors.New("unit is required")
	}
	return nil
}
