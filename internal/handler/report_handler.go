package handler

import (
	"hot-coffee/internal/service"
	util "hot-coffee/internal/util"
	"log/slog"
	"net/http"
)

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

// ----------------------------
// GET /reports/total-sales
// ----------------------------
func (h *ReportHandler) handleTotalSales(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		util.SendError(w, util.StatusBadRequest, "method not allowed for this endpoint")
		return
	}

	total, err := h.svc.TotalSales()
	if err != nil {
		slog.Error("failed to compute total sales", "err", err)
		util.SendError(w, util.StatusInternalServerError, "failed to compute total sales")
		return
	}

	writeJSONResponse(w, http.StatusOK, map[string]float64{
		"total_sales": total,
	})
}

// ----------------------------
// GET /reports/popular-items
// ----------------------------
func (h *ReportHandler) handlePopularItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		util.SendError(w, util.StatusBadRequest, "method not allowed for this endpoint")
		return
	}

	items, err := h.svc.PopularItems()
	if err != nil {
		slog.Error("failed to compute popular items", "err", err)
		util.SendError(w, util.StatusInternalServerError, "failed to compute popular items")
		return
	}

	writeJSONResponse(w, http.StatusOK, items)
}
