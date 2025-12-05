// internal/handler/inventory_handler.go
package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type InventoryHandler struct {
	inventoryService InventoryService
}

func NewInventoryHandler(inventoryService InventoryService) *InventoryHandler {
	return &InventoryHandler{inventoryService: inventoryService}
}

func (h *InventoryHandler) CreateInventoryItem(w http.ResponseWriter, r *http.Request) {
	var item InventoryItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.inventoryService.CreateInventoryItem(&item); err != nil {
		slog.Error("Failed to create inventory item", "error", err)
		RespondError(w, http.StatusInternalServerError, "Failed to create inventory item")
		return
	}

	slog.Info("Inventory item created", "itemID", item.IngredientID)
	RespondJSON(w, http.StatusCreated, item)
}

func (h *InventoryHandler) GetInventoryItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.inventoryService.GetAllInventoryItems()
	if err != nil {
		slog.Error("Failed to get inventory items", "error", err)
		RespondError(w, http.StatusInternalServerError, "Failed to retrieve inventory items")
		return
	}
	RespondJSON(w, http.StatusOK, items)
}

func (h *InventoryHandler) GetInventoryItem(w http.ResponseWriter, r *http.Request) {
	id := ExtractID(r.URL.Path, "/inventory/")
	item, err := h.inventoryService.GetInventoryItemByID(id)
	if err != nil {
		slog.Error("Failed to get inventory item", "itemID", id, "error", err)
		RespondError(w, http.StatusInternalServerError, "Failed to retrieve inventory item")
		return
	}
	if item == nil {
		RespondError(w, http.StatusNotFound, "Inventory item not found")
		return
	}
	RespondJSON(w, http.StatusOK, item)
}

func (h *InventoryHandler) UpdateInventoryItem(w http.ResponseWriter, r *http.Request) {
	id := ExtractID(r.URL.Path, "/inventory/")
	var item InventoryItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	item.IngredientID = id

	if err := h.inventoryService.UpdateInventoryItem(&item); err != nil {
		slog.Error("Failed to update inventory item", "itemID", id, "error", err)
		RespondError(w, http.StatusInternalServerError, "Failed to update inventory item")
		return
	}

	slog.Info("Inventory item updated", "itemID", id)
	RespondJSON(w, http.StatusOK, item)
}

func (h *InventoryHandler) DeleteInventoryItem(w http.ResponseWriter, r *http.Request) {
	id := ExtractID(r.URL.Path, "/inventory/")
	if err := h.inventoryService.DeleteInventoryItem(id); err != nil {
		slog.Error("Failed to delete inventory item", "itemID", id, "error", err)
		RespondError(w, http.StatusInternalServerError, "Failed to delete inventory item")
		return
	}

	slog.Info("Inventory item deleted", "itemID", id)
	w.WriteHeader(http.StatusNoContent)
}
