// internal/handler/menu_handler.go
package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type MenuHandler struct {
	menuService MenuService
}

func NewMenuHandler(menuService MenuService) *MenuHandler {
	return &MenuHandler{menuService: menuService}
}

func (h *MenuHandler) CreateMenuItem(w http.ResponseWriter, r *http.Request) {
	var item MenuItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.menuService.CreateMenuItem(&item); err != nil {
		slog.Error("Failed to create menu item", "error", err)
		RespondError(w, http.StatusInternalServerError, "Failed to create menu item")
		return
	}

	slog.Info("Menu item created", "itemID", item.ID)
	RespondJSON(w, http.StatusCreated, item)
}

func (h *MenuHandler) GetMenuItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.menuService.GetAllMenuItems()
	if err != nil {
		slog.Error("Failed to get menu items", "error", err)
		RespondError(w, http.StatusInternalServerError, "Failed to retrieve menu items")
		return
	}
	RespondJSON(w, http.StatusOK, items)
}

func (h *MenuHandler) GetMenuItem(w http.ResponseWriter, r *http.Request) {
	id := ExtractID(r.URL.Path, "/menu/")
	item, err := h.menuService.GetMenuItemByID(id)
	if err != nil {
		slog.Error("Failed to get menu item", "itemID", id, "error", err)
		RespondError(w, http.StatusInternalServerError, "Failed to retrieve menu item")
		return
	}
	if item == nil {
		RespondError(w, http.StatusNotFound, "Menu item not found")
		return
	}
	RespondJSON(w, http.StatusOK, item)
}

func (h *MenuHandler) UpdateMenuItem(w http.ResponseWriter, r *http.Request) {
	id := ExtractID(r.URL.Path, "/menu/")
	var item MenuItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	item.ID = id

	if err := h.menuService.UpdateMenuItem(&item); err != nil {
		slog.Error("Failed to update menu item", "itemID", id, "error", err)
		RespondError(w, http.StatusInternalServerError, "Failed to update menu item")
		return
	}

	slog.Info("Menu item updated", "itemID", id)
	RespondJSON(w, http.StatusOK, item)
}

func (h *MenuHandler) DeleteMenuItem(w http.ResponseWriter, r *http.Request) {
	id := ExtractID(r.URL.Path, "/menu/")
	if err := h.menuService.DeleteMenuItem(id); err != nil {
		slog.Error("Failed to delete menu item", "itemID", id, "error", err)
		RespondError(w, http.StatusInternalServerError, "Failed to delete menu item")
		return
	}

	slog.Info("Menu item deleted", "itemID", id)
	w.WriteHeader(http.StatusNoContent)
}
