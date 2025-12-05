// internal/dal/menu_repository.go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type MenuRepository interface {
	Create(item *MenuItem) error
	GetAll() ([]*MenuItem, error)
	GetByID(id string) (*MenuItem, error)
	Update(item *MenuItem) error
	Delete(id string) error
}

type JSONMenuRepository struct {
	filePath string
	mu       sync.RWMutex
}

func NewJSONMenuRepository(dataDir string) *JSONMenuRepository {
	return &JSONMenuRepository{
		filePath: filepath.Join(dataDir, "menu_items.json"),
	}
}

func (r *JSONMenuRepository) load() ([]*MenuItem, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	data, err := os.ReadFile(r.filePath)
	if os.IsNotExist(err) {
		return []*MenuItem{}, nil
	}
	if err != nil {
		return nil, err
	}

	var items []*MenuItem
	if len(data) == 0 {
		return []*MenuItem{}, nil
	}
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *JSONMenuRepository) save(items []*MenuItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}

func (r *JSONMenuRepository) Create(item *MenuItem) error {
	items, err := r.load()
	if err != nil {
		return err
	}
	items = append(items, item)
	return r.save(items)
}

func (r *JSONMenuRepository) GetAll() ([]*MenuItem, error) {
	return r.load()
}

func (r *JSONMenuRepository) GetByID(id string) (*MenuItem, error) {
	items, err := r.load()
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.ID == id {
			return item, nil
		}
	}
	return nil, nil
}

func (r *JSONMenuRepository) Update(item *MenuItem) error {
	items, err := r.load()
	if err != nil {
		return err
	}
	for i, m := range items {
		if m.ID == item.ID {
			items[i] = item
			return r.save(items)
		}
	}
	return fmt.Errorf("menu item not found")
}

func (r *JSONMenuRepository) Delete(id string) error {
	items, err := r.load()
	if err != nil {
		return err
	}
	for i, item := range items {
		if item.ID == id {
			items = append(items[:i], items[i+1:]...)
			return r.save(items)
		}
	}
	return fmt.Errorf("menu item not found")
}
