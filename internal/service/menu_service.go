package service

import (
	"errors"
	"log/slog"

	"hot-coffee/internal/dal"
	"hot-coffee/models"
)

type MenuService interface {
	CreateMenuItems(items *[]models.MenuItem) (*models.MenuItem, error)
	CreateMenuItem(item *models.MenuItem) error
	GetMenuItem(id string) (*models.MenuItem, error)
	GetAllMenuItems() (*[]models.MenuItem, error)
	GetAvailableMenuItems() (*[]models.MenuItem, error)
	UpdateMenuItem(id string, item *models.MenuItem) error
	DeleteMenuItem(id string) error
	IsMenuAvailable(id string, quantity int) (bool, error)
	PrepareMenu(id string, quantity int) error
	GetPriceByID(id string) (float64, error)
	IsIngredientUsed(id string) bool
	IsMenuItemUsed(id string) bool
	SetOrderService(orderService OrderService)
}

var (
	ErrMenuItemAlreadyExists = errors.New("menu item already exists")
	ErrMenuItemNotFound      = errors.New("menu item not found")
	ErrIngredientNotFound    = errors.New("one or more ingredients not found")
)

type menuService struct {
	menuRepo     dal.MenuRepo
	invService   InvService
	orderService OrderService
	log          *slog.Logger
}

func NewMenuService(menuRepo dal.MenuRepo, invService InvService, log *slog.Logger) *menuService {
	return &menuService{
		menuRepo:   menuRepo,
		invService: invService,
		log:        log,
	}
}

func (s *menuService) SetOrderService(orderService OrderService) {
	s.orderService = orderService
}

// ...existing code...

func (s menuService) CreateMenuItems(items *[]models.MenuItem) (*models.MenuItem, error) {
	s.log.Info("CreateMenuItems called")

	for _, item := range *items {
		if err := s.CreateMenuItem(&item); err != nil {
			return &item, err
		}
	}
	return nil, nil
}

func (s menuService) CreateMenuItem(item *models.MenuItem) error {
	s.log.Info("CreateMenuItem called", "id", item.ID)

	// Проверяем есть ли уже элемент меню
	existingItem, err := s.menuRepo.Get(item.ID)
	if err != nil {
		s.log.Error("failed to check existing menu item", "error", err)
		return err
	}
	if existingItem != nil {
		s.log.Error("menu item already exists", "id", item.ID)
		return ErrMenuItemAlreadyExists
	}

	// Проверяем существование ингредиентов через инвентарный сервис (если он подключён)
	if s.invService != nil {
		ok, err := s.invService.CheckIngredients(item.Ingredients, 0)
		if err != nil {
			s.log.Error("failed to validate ingredients existence", "error", err)
			return err
		}
		if !ok {
			s.log.Error("one or more ingredients not found for menu item", "id", item.ID)
			return ErrIngredientNotFound
		}
	}

	// Создаём элемент меню в репозитории
	if err := s.menuRepo.Create(item); err != nil {
		s.log.Error("failed to create menu item", "error", err)
		return err
	}

	return nil
}

func (s menuService) GetMenuItem(id string) (*models.MenuItem, error) {
	s.log.Info("GetMenuItem called", "id", id)

	item, err := s.menuRepo.Get(id)
	if err != nil {
		s.log.Error("failed to get menu item", "error", err)
		return nil, err
	}

	return item, nil
}

func (s menuService) GetAllMenuItems() (*[]models.MenuItem, error) {
	s.log.Info("GetAllMenuItems called")

	items, err := s.menuRepo.GetAll()
	if err != nil {
		s.log.Error("failed to get all menu items", "error", err)
		return nil, err
	}

	return items, nil
}

func (s menuService) GetAvailableMenuItems() (*[]models.MenuItem, error) {
	s.log.Info("GetAvailableMenuItems called")

	items, err := s.menuRepo.GetAll()
	if err != nil {
		s.log.Error("failed to load menu items", "error", err)
		return nil, err
	}

	// Если инв-сервис не настроен — считаем все элементы доступными
	if s.invService == nil {
		return items, nil
	}

	available := make([]models.MenuItem, 0)
	for _, it := range *items {
		ok, err := s.invService.CheckIngredients(it.Ingredients, 1)
		if err != nil {
			// логируем и пропускаем элемент при ошибке проверки ингредиентов
			s.log.Error("failed to check ingredients for menu item", "id", it.ID, "error", err)
			continue
		}
		if ok {
			available = append(available, it)
		}
	}

	return &available, nil
}

func (s menuService) UpdateMenuItem(id string, item *models.MenuItem) error {
	s.log.Info("UpdateMenuItem called", "id", id)

	existingItem, err := s.menuRepo.Get(id)
	if err != nil {
		s.log.Error("failed to check existing menu item", "error", err)
		return err
	}
	if existingItem == nil {
		s.log.Error("menu item not found", "id", id)
		return ErrMenuItemNotFound
	}

	// Проверяем существование ингредиентов перед обновлением
	if s.invService != nil {
		ok, err := s.invService.CheckIngredients(item.Ingredients, 0)
		if err != nil {
			s.log.Error("failed to validate ingredients existence during update", "error", err)
			return err
		}
		if !ok {
			s.log.Error("one or more ingredients not found for menu item update", "id", id)
			return ErrIngredientNotFound
		}
	}

	if err := s.menuRepo.Update(item); err != nil {
		s.log.Error("failed to update menu item", "error", err)
		return err
	}

	return nil
}

func (s menuService) DeleteMenuItem(id string) error {
	s.log.Info("DeleteMenuItem called", "id", id)

	existingItem, err := s.menuRepo.Get(id)
	if err != nil {
		s.log.Error("failed to check existing menu item", "error", err)
		return err
	}
	if existingItem == nil {
		s.log.Error("menu item not found", "id", id)
		return ErrMenuItemNotFound
	}

	// запрет удаления, если блюдо используется в заказах
	if s.orderService != nil && s.orderService.IsMenuItemUsed(id) {
		s.log.Error("cannot delete menu item used in orders", "id", id)
		return errors.New("cannot delete menu item used in orders")
	}

	if err := s.menuRepo.Delete(id); err != nil {
		s.log.Error("failed to delete menu item", "error", err)
		return err
	}

	return nil
}

func (s menuService) IsMenuAvailable(id string, quantity int) (bool, error) {
	s.log.Info("IsMenuAvailable called", "id", id, "quantity", quantity)

	item, err := s.menuRepo.Get(id)
	if err != nil {
		s.log.Error("failed to get menu item", "error", err)
		return false, err
	}
	if item == nil {
		return false, ErrMenuItemNotFound
	}

	if s.invService == nil {
		// если инв-сервис отсутствует — считаем доступным
		return true, nil
	}

	ok, err := s.invService.CheckIngredients(item.Ingredients, quantity)
	if err != nil {
		s.log.Error("failed to check ingredients availability", "error", err)
		return false, err
	}

	return ok, nil
}

func (s menuService) PrepareMenu(id string, quantity int) error {
	s.log.Info("PrepareMenu called", "id", id, "quantity", quantity)

	item, err := s.menuRepo.Get(id)
	if err != nil {
		s.log.Error("failed to get menu item", "error", err)
		return err
	}
	if item == nil {
		return ErrMenuItemNotFound
	}

	if s.invService == nil {
		return errors.New("inventory service not configured")
	}

	if err := s.invService.DeductIngredients(item.Ingredients, quantity); err != nil {
		s.log.Error("failed to deduct ingredients", "error", err)
		return err
	}

	return nil
}

func (s menuService) GetPriceByID(id string) (float64, error) {
	s.log.Info("GetPriceByID called", "id", id)

	menuItem, err := s.menuRepo.Get(id)
	if err != nil {
		s.log.Error("failed to get menu item price", "error", err)
		return 0, err
	}
	if menuItem == nil {
		return 0, ErrMenuItemNotFound
	}
	return menuItem.Price, nil
}

func (s menuService) IsIngredientUsed(id string) bool {
	items, err := s.menuRepo.GetAll()
	if err != nil {
		s.log.Error("failed to get all menu items when checking ingredient usage", "error", err)
		return false
	}

	for _, item := range *items {
		for _, ing := range item.Ingredients {
			if ing.IngredientID == id {
				return true
			}
		}
	}
	return false
}

func (s menuService) IsMenuItemUsed(id string) bool {
	if s.orderService == nil {
		return false
	}
	return s.orderService.IsMenuItemUsed(id)
}
