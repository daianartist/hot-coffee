package dal

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"hot-coffee/models"
)

var ErrStorageOperation = errors.New("storage operation failed")

type JSONStorage struct {
	filePath string
	mu       sync.RWMutex
	schema   interface{}
}

// NewOrderShop создает JSON хранилище и валидирует файл.
func NewOrderShop(filePath string) (*JSONStorage, error) {
	storage := &JSONStorage{
		filePath: filePath,
		schema:   determineSchema(filepath.Base(filePath)),
	}

	if storage.schema == nil {
		return nil, fmt.Errorf("unsupported file type: %s", filePath)
	}

	if err := storage.init(); err != nil {
		return nil, fmt.Errorf("storage initialization failed: %w", err)
	}

	return storage, nil
}

func (s *JSONStorage) init() error {
	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("directory creation failed: %w", err)
	}

	return s.initFile()
}

func (s *JSONStorage) initFile() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if exists, err := s.fileExists(); err != nil {
		return fmt.Errorf("file check failed: %w", err)
	} else if !exists {
		return s.writeEmptyJSONArray()
	}

	if err := s.validateContent(); err != nil {
		return fmt.Errorf("content validation failed: %w", err)
	}

	return nil
}

func (s *JSONStorage) validateContent() error {
	content, err := os.ReadFile(s.filePath)
	if err != nil {
		return fmt.Errorf("file read failed: %w", err)
	}

	if len(content) == 0 {
		return s.writeEmptyJSONArray()
	}

	validation := determineSchema(filepath.Base(s.filePath))
	if err := json.Unmarshal(content, validation); err != nil {
		return fmt.Errorf("invalid JSON content: %w", err)
	}

	return nil
}

func determineSchema(filename string) interface{} {
	switch filename {
	case "menu_items.json":
		return &[]models.MenuItem{}
	case "inventory.json":
		return &[]models.InventoryItem{}
	case "orders.json":
		return &[]models.Order{}
	default:
		return nil
	}
}

func (s *JSONStorage) Retrieve(v interface{}) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	content, err := os.ReadFile(s.filePath)
	if err != nil {
		return fmt.Errorf("file read failed: %w", err)
	}

	if err := json.Unmarshal(content, v); err != nil {
		return fmt.Errorf("JSON unmarshal failed: %w", err)
	}

	return nil
}

func (s *JSONStorage) Save(v interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.atomicWrite(v)
}

func (s *JSONStorage) atomicWrite(v interface{}) error {
	tempFile := s.filePath + ".tmp"

	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("JSON marshal failed: %w", err)
	}

	if err := os.WriteFile(tempFile, data, 0o644); err != nil {
		os.Remove(tempFile)
		return fmt.Errorf("temporary file write failed: %w", err)
	}

	if err := os.Rename(tempFile, s.filePath); err != nil {
		os.Remove(tempFile)
		return fmt.Errorf("atomic rename failed: %w", err)
	}

	return nil
}

func (s *JSONStorage) fileExists() (bool, error) {
	_, err := os.Stat(s.filePath)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func (s *JSONStorage) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if exists, _ := s.fileExists(); exists {
		return os.Remove(s.filePath)
	}
	return nil
}

func (s *JSONStorage) writeEmptyJSONArray() error {
	return os.WriteFile(s.filePath, []byte("[]"), 0o644)
}
