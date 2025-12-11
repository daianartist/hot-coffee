package dal

import (
	"fmt"
	"log/slog"

	"hot-coffee/models"
)

type InvRepo interface {
	Create(item *models.InventoryItem) error
	Get(id string) (*models.InventoryItem, error)
	GetAll() (*[]models.InventoryItem, error)
	Update(item *models.InventoryItem) error
	Delete(id string) error
}

type invRepo struct {
	storage *JSONStorage
	log     *slog.Logger
}

func NewInvRepo(storage *JSONStorage, log *slog.Logger) *invRepo {
	return &invRepo{
		storage: storage,
		log:     log,
	}
}

func (r *invRepo) loadItems() (*[]models.InventoryItem, error) {
	var items []models.InventoryItem
	if err := r.storage.Retrieve(&items); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrStorageOperation, err)
	}
	return &items, nil
}

func (r *invRepo) saveItems(items *[]models.InventoryItem) error {
	if err := r.storage.Save(items); err != nil {
		return fmt.Errorf("%w: %v", ErrStorageOperation, err)
	}
	return nil
}

func (r *invRepo) Create(item *models.InventoryItem) error {
	r.log.Info("creating inventory item", "id", item.IngredientID)

	items, err := r.loadItems()
	if err != nil {
		return err
	}

	*items = append(*items, *item)

	if err := r.saveItems(items); err != nil {
		r.log.Error("failed to save new inventory item", "error", err, "id", item.IngredientID)
		return err
	}

	return nil
}

func (r *invRepo) Get(id string) (*models.InventoryItem, error) {
	r.log.Info("retrieving inventory item", "id", id)

	items, err := r.loadItems()
	if err != nil {
		return nil, err
	}

	for _, item := range *items {
		if item.IngredientID == id {
			return &item, nil
		}
	}

	return nil, nil
}

func (r *invRepo) GetAll() (*[]models.InventoryItem, error) {
	r.log.Info("retrieving all inventory items")

	items, err := r.loadItems()
	if err != nil {
		r.log.Error("failed to load inventory items", "error", err)
		return nil, err
	}

	return items, nil
}

func (r *invRepo) Update(item *models.InventoryItem) error {
	r.log.Info("updating inventory item", "id", item.IngredientID)

	items, err := r.loadItems()
	if err != nil {
		return err
	}

	for i, existing := range *items {
		if existing.IngredientID == item.IngredientID {
			(*items)[i] = *item
			break
		}
	}

	if err := r.saveItems(items); err != nil {
		r.log.Error("failed to save updated inventory item", "error", err, "id", item.IngredientID)
		return err
	}

	return nil
}

func (r *invRepo) Delete(id string) error {
	r.log.Info("deleting inventory item", "id", id)

	items, err := r.loadItems()
	if err != nil {
		return err
	}

	for i, item := range *items {
		if item.IngredientID == id {
			(*items)[i], (*items)[len(*items)-1] = (*items)[len(*items)-1], (*items)[i]
			*items = (*items)[:len(*items)-1]

			if err := r.saveItems(items); err != nil {
				r.log.Error("failed to save updated inventory items", "error", err)
				return err
			}

			break
		}
	}

	return nil
}
