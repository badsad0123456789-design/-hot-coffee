package main

import (
	"flag"
	"fmt"
	"hot-coffee/internal/handler"
	"hot-coffee/internal/repository"
	"hot-coffee/internal/service"
	"log/slog"
	"net/http"
	"os"
	"strings"
)

func printUsage() {
	fmt.Println(`Coffee Shop Management System

Usage:
  hot-coffee [--port <N>] [--dir <S>] 
  hot-coffee --help

Options:
  --help       Show this screen.
  --port N     Port number.
  --dir S      Path to the data directory.`)
}

func main() {
	help := flag.Bool("help", false, "Show help")
	port := flag.Int("port", 8080, "Port number")
	dataDir := flag.String("dir", "data", "Path to the data directory")

	flag.Parse()

	if *help {
		printUsage()
		os.Exit(0)
	}

	if err := os.MkdirAll(*dataDir, 0755); err != nil {
		slog.Error("Failed to create data directory", "error", err)
		os.Exit(1)
	}

	// Initialize repositories
	orderRepo := repository.NewJSONOrderRepository(*dataDir)
	menuRepo := repository.NewJSONMenuRepository(*dataDir)
	inventoryRepo := repository.NewJSONInventoryRepository(*dataDir)

	// Initialize services
	orderService := service.NewOrderService(orderRepo, menuRepo, inventoryRepo)
	menuService := service.NewMenuService(menuRepo)
	inventoryService := service.NewInventoryService(inventoryRepo)
	reportService := service.NewReportService(orderRepo, menuRepo)

	// Initialize handlers
	orderHandler := handler.NewOrderHandler(orderService)
	menuHandler := handler.NewMenuHandler(menuService)
	inventoryHandler := handler.NewInventoryHandler(inventoryService)
	reportHandler := handler.NewReportHandler(reportService)

	// Setup routes
	mux := http.NewServeMux()

	// Order routes
	mux.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			orderHandler.CreateOrder(w, r)
		case http.MethodGet:
			orderHandler.GetOrders(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/close") && r.Method == http.MethodPost {
			orderHandler.CloseOrder(w, r)
			return
		}

		switch r.Method {
		case http.MethodGet:
			orderHandler.GetOrder(w, r)
		case http.MethodPut:
			orderHandler.UpdateOrder(w, r)
		case http.MethodDelete:
			orderHandler.DeleteOrder(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Menu routes
	mux.HandleFunc("/menu", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			menuHandler.CreateMenuItem(w, r)
		case http.MethodGet:
			menuHandler.GetMenuItems(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/menu/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			menuHandler.GetMenuItem(w, r)
		case http.MethodPut:
			menuHandler.UpdateMenuItem(w, r)
		case http.MethodDelete:
			menuHandler.DeleteMenuItem(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Inventory routes
	mux.HandleFunc("/inventory", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			inventoryHandler.CreateInventoryItem(w, r)
		case http.MethodGet:
			inventoryHandler.GetInventoryItems(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/inventory/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			inventoryHandler.GetInventoryItem(w, r)
		case http.MethodPut:
			inventoryHandler.UpdateInventoryItem(w, r)
		case http.MethodDelete:
			inventoryHandler.DeleteInventoryItem(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Report routes
	mux.HandleFunc("/reports/total-sales", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			reportHandler.GetTotalSales(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/reports/popular-items", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			reportHandler.GetPopularItems(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Start server
	addr := fmt.Sprintf(":%d", *port)
	slog.Info("Starting server", "port", *port, "dataDir", *dataDir)

	if err := http.ListenAndServe(addr, mux); err != nil {
		slog.Error("Server failed to start", "error", err)
		os.Exit(1)
	}
}
