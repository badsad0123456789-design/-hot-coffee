// internal/dal/order_repository.go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type OrderRepository interface {
	Create(order *Order) error
	GetAll() ([]*Order, error)
	GetByID(id string) (*Order, error)
	Update(order *Order) error
	Delete(id string) error
}

type JSONOrderRepository struct {
	filePath string
	mu       sync.RWMutex
}

func NewJSONOrderRepository(dataDir string) *JSONOrderRepository {
	return &JSONOrderRepository{
		filePath: filepath.Join(dataDir, "orders.json"),
	}
}

func (r *JSONOrderRepository) load() ([]*Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	data, err := os.ReadFile(r.filePath)
	if os.IsNotExist(err) {
		return []*Order{}, nil
	}
	if err != nil {
		return nil, err
	}

	var orders []*Order
	if len(data) == 0 {
		return []*Order{}, nil
	}
	if err := json.Unmarshal(data, &orders); err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *JSONOrderRepository) save(orders []*Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	data, err := json.MarshalIndent(orders, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}

func (r *JSONOrderRepository) Create(order *Order) error {
	orders, err := r.load()
	if err != nil {
		return err
	}
	orders = append(orders, order)
	return r.save(orders)
}

func (r *JSONOrderRepository) GetAll() ([]*Order, error) {
	return r.load()
}

func (r *JSONOrderRepository) GetByID(id string) (*Order, error) {
	orders, err := r.load()
	if err != nil {
		return nil, err
	}
	for _, o := range orders {
		if o.ID == id {
			return o, nil
		}
	}
	return nil, nil
}

func (r *JSONOrderRepository) Update(order *Order) error {
	orders, err := r.load()
	if err != nil {
		return err
	}
	for i, o := range orders {
		if o.ID == order.ID {
			orders[i] = order
			return r.save(orders)
		}
	}
	return fmt.Errorf("order not found")
}

func (r *JSONOrderRepository) Delete(id string) error {
	orders, err := r.load()
	if err != nil {
		return err
	}
	for i, o := range orders {
		if o.ID == id {
			orders = append(orders[:i], orders[i+1:]...)
			return r.save(orders)
		}
	}
	return fmt.Errorf("order not found")
}
