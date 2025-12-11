package cmd

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"hot-coffee/internal/core"
	"hot-coffee/internal/dal"
	"hot-coffee/internal/handler"
	"hot-coffee/internal/service"
)

// Launch инициализирует зависимости и запускает HTTP‑сервер.
func Launch() {
	err := core.ParseFlags()
	if err != nil {
		log.Fatal(err)
	}

	logger := core.SetupLogger()
	slog.SetDefault(logger)

	invShop, err := dal.NewOrderShop(filepath.Join(core.Dir, "inventory.json"))
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	menuShop, err := dal.NewOrderShop(filepath.Join(core.Dir, "menu_items.json"))
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	orderShop, err := dal.NewOrderShop(filepath.Join(core.Dir, "orders.json"))
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	invRepo := dal.NewInvRepo(invShop, logger)
	menuRepo := dal.NewMenuRepo(menuShop, logger)
	orderRepo := dal.NewOrderRepo(orderShop, logger)

	invSvc := service.NewInvService(invRepo, logger)
	menuSvc := service.NewMenuService(menuRepo, invSvc, logger)
	orderSvc := service.NewOrderService(orderRepo, menuSvc, invSvc, logger)

	// перекрестные зависимости
	invSvc.SetMenuService(menuSvc)
	menuSvc.SetOrderService(orderSvc)

	invHandler := handler.NewInvHandler(invSvc, logger)
	menuHandler := handler.NewMenuHandler(menuSvc, logger)
	orderHandler := handler.NewOrderHandler(orderSvc, menuSvc, invSvc, logger)

	mux := handler.Router(orderHandler, menuHandler, invHandler)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", core.Port),
		Handler: mux,
	}
	logger.Info(
		"starting http server",
		slog.Int("port", core.Port),
		slog.String("dir", core.Dir),
	)
	if err := server.ListenAndServe(); err != nil {
		logger.Error("http server stopped", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
