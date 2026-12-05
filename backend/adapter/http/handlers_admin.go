package httpadapter

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
)

func (s *Server) handleAuditLogs(w http.ResponseWriter, r *http.Request, _ domain.User) {
	limit := 200
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			limit = v
		}
	}
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	logs, err := s.useCase.GetAuditLogs(limit, date)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, logs)
}

func (s *Server) handleListarVentas(w http.ResponseWriter, r *http.Request, _ domain.User) {
	limit := 200
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			limit = v
		}
	}
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	ventas, err := s.useCase.ListarVentasConDetalle(limit, date)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, ventas)
}

func mapInt(value interface{}) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	default:
		return 0, false
	}
}

func (s *Server) handleVerVentaID(w http.ResponseWriter, r *http.Request, _ domain.User) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	ventas, err := s.useCase.ListarVentasConDetalle(1000, "")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	for _, venta := range ventas {
		if value, ok := mapInt(venta["venta_id"]); ok && value == id {
			writeJSON(w, http.StatusOK, venta)
			return
		}
	}
	http.Error(w, "venta no encontrada", http.StatusNotFound)
}
