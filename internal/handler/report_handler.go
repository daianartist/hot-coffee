package handler

import (
	"log/slog"
	"net/http"

	"hot-coffee/internal/service"
)

// assumes writeJSON(w, status, v interface{}) already exists in this package

type ReportHandler struct {
	svc service.ReportService
}

func NewReportHandler(svc service.ReportService) *ReportHandler {
	return &ReportHandler{svc: svc}
}

func (h *ReportHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/reports/total-sales", h.handleTotalSales)
	mux.HandleFunc("/reports/popular-items", h.handlePopularItems)
}

func (h *ReportHandler) handleTotalSales(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	total, err := h.svc.TotalSales()
	if err != nil {
		slog.Error("failed to compute total sales", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]float64{
		"total_sales": total,
	})
}

func (h *ReportHandler) handlePopularItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	items, err := h.svc.PopularItems()
	if err != nil {
		slog.Error("failed to compute popular items", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, items)
}
