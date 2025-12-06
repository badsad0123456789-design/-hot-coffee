package service

import (
	"hot-coffee/internal/repository"
	"hot-coffee/models"
)

type InventoryService interface {
	CreateInventoryItem(item *models.InventoryItem) error
	GetAllInventoryItems() ([]*models.InventoryItem, error)
	GetInventoryItemByID(id string) (*models.InventoryItem, error)
	UpdateInventoryItem(item *models.InventoryItem) error
	DeleteInventoryItem(id string) error
}

type InventoryServiceImpl struct {
	inventoryRepo repository.InventoryRepository
}

func NewInventoryService(inventoryRepo repository.InventoryRepository) *InventoryServiceImpl {
	return &InventoryServiceImpl{inventoryRepo: inventoryRepo}
}

func (s *InventoryServiceImpl) CreateInventoryItem(item *models.InventoryItem) error {
	return s.inventoryRepo.Create(item)
}

func (s *InventoryServiceImpl) GetAllInventoryItems() ([]*models.InventoryItem, error) {
	return s.inventoryRepo.GetAll()
}

func (s *InventoryServiceImpl) GetInventoryItemByID(id string) (*models.InventoryItem, error) {
	return s.inventoryRepo.GetByID(id)
}

func (s *InventoryServiceImpl) UpdateInventoryItem(item *models.InventoryItem) error {
	return s.inventoryRepo.Update(item)
}

func (s *InventoryServiceImpl) DeleteInventoryItem(id string) error {
	return s.inventoryRepo.Delete(id)
}
