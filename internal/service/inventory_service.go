// internal/service/inventory_service.go
package main

type InventoryService interface {
	CreateInventoryItem(item *InventoryItem) error
	GetAllInventoryItems() ([]*InventoryItem, error)
	GetInventoryItemByID(id string) (*InventoryItem, error)
	UpdateInventoryItem(item *InventoryItem) error
	DeleteInventoryItem(id string) error
}

type InventoryServiceImpl struct {
	inventoryRepo InventoryRepository
}

func NewInventoryService(inventoryRepo InventoryRepository) *InventoryServiceImpl {
	return &InventoryServiceImpl{inventoryRepo: inventoryRepo}
}

func (s *InventoryServiceImpl) CreateInventoryItem(item *InventoryItem) error {
	return s.inventoryRepo.Create(item)
}

func (s *InventoryServiceImpl) GetAllInventoryItems() ([]*InventoryItem, error) {
	return s.inventoryRepo.GetAll()
}

func (s *InventoryServiceImpl) GetInventoryItemByID(id string) (*InventoryItem, error) {
	return s.inventoryRepo.GetByID(id)
}

func (s *InventoryServiceImpl) UpdateInventoryItem(item *InventoryItem) error {
	return s.inventoryRepo.Update(item)
}

func (s *InventoryServiceImpl) DeleteInventoryItem(id string) error {
	return s.inventoryRepo.Delete(id)
}
