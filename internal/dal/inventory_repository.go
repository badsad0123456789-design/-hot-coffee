// internal/dal/inventory_repository.go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type InventoryRepository interface {
	Create(item *InventoryItem) error
	GetAll() ([]*InventoryItem, error)
	GetByID(id string) (*InventoryItem, error)
	Update(item *InventoryItem) error
	Delete(id string) error
	DeductIngredients(ingredients map[string]float64) error
}

type JSONInventoryRepository struct {
	filePath string
	mu       sync.RWMutex
}

func NewJSONInventoryRepository(dataDir string) *JSONInventoryRepository {
	return &JSONInventoryRepository{
		filePath: filepath.Join(dataDir, "inventory.json"),
	}
}

func (r *JSONInventoryRepository) load() ([]*InventoryItem, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	data, err := os.ReadFile(r.filePath)
	if os.IsNotExist(err) {
		return []*InventoryItem{}, nil
	}
	if err != nil {
		return nil, err
	}

	var items []*InventoryItem
	if len(data) == 0 {
		return []*InventoryItem{}, nil
	}
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *JSONInventoryRepository) save(items []*InventoryItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}

func (r *JSONInventoryRepository) Create(item *InventoryItem) error {
	items, err := r.load()
	if err != nil {
		return err
	}
	items = append(items, item)
	return r.save(items)
}

func (r *JSONInventoryRepository) GetAll() ([]*InventoryItem, error) {
	return r.load()
}

func (r *JSONInventoryRepository) GetByID(id string) (*InventoryItem, error) {
	items, err := r.load()
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.IngredientID == id {
			return item, nil
		}
	}
	return nil, nil
}

func (r *JSONInventoryRepository) Update(item *InventoryItem) error {
	items, err := r.load()
	if err != nil {
		return err
	}
	for i, inv := range items {
		if inv.IngredientID == item.IngredientID {
			items[i] = item
			return r.save(items)
		}
	}
	return fmt.Errorf("inventory item not found")
}

func (r *JSONInventoryRepository) Delete(id string) error {
	items, err := r.load()
	if err != nil {
		return err
	}
	for i, item := range items {
		if item.IngredientID == id {
			items = append(items[:i], items[i+1:]...)
			return r.save(items)
		}
	}
	return fmt.Errorf("inventory item not found")
}

func (r *JSONInventoryRepository) DeductIngredients(ingredients map[string]float64) error {
	items, err := r.load()
	if err != nil {
		return err
	}

	for _, item := range items {
		if qty, ok := ingredients[item.IngredientID]; ok {
			item.Quantity -= qty
		}
	}

	return r.save(items)
}
