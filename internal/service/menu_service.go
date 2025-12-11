package service

import (
	"errors"
	util "hot-coffee/internal/util"
	"hot-coffee/internal/dal"
	"hot-coffee/models"
)

type MenuService interface {
	GetAll() ([]models.MenuItem, error)
	GetByID(id string) (*models.MenuItem, error)
	Create(item models.MenuItem) error
	Update(item models.MenuItem) error
	Delete(id string) error
}

type menuService struct {
	repo dal.MenuRepository
}

func NewMenuService(repo dal.MenuRepository) MenuService {
	return &menuService{repo: repo}
}

func (s *menuService) GetAll() ([]models.MenuItem, error) {
	return s.repo.GetAll()
}

func (s *menuService) GetByID(id string) (*models.MenuItem, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}
	return s.repo.GetByID(id)
}

func (s *menuService) Create(item models.MenuItem) error {
	if err := validateMenuItem(item); err != nil {
		return err
	}

	// optional: prevent duplicate IDs
	if item.ID != "" {
		if _, err := s.repo.GetByID(item.ID); err == nil {
			return errors.New("menu item with this id already exists")
		} else if err != util.ErrNotFound {
			return err
		}
	}

	return s.repo.Save(item)
}

func (s *menuService) Update(item models.MenuItem) error {
	if item.ID == "" {
		return errors.New("id is required")
	}
	if err := validateMenuItem(item); err != nil {
		return err
	}
	return s.repo.Update(item)
}

func (s *menuService) Delete(id string) error {
	if id == "" {
		return errors.New("id is required")
	}
	return s.repo.Delete(id)
}

func validateMenuItem(item models.MenuItem) error {
	if item.Name == "" {
		return errors.New("name is required")
	}
	if item.Price < 0 {
		return errors.New("price cannot be negative")
	}
	for _, ing := range item.Ingredients {
		if ing.IngredientID == "" {
			return errors.New("ingredient_id is required for all ingredients")
		}
		if ing.Quantity <= 0 {
			return errors.New("ingredient quantity must be positive")
		}
	}
	return nil
}
