package httpadapter

import (
	"database/sql"
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"

	printerpkg "github.com/JoseMRG19/Magarita-s-Pizzas/backend/adapter/printer"
	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
)

func (s *Server) handleDailySummary(w http.ResponseWriter, r *http.Request, _ domain.User) {
	date, err := parseDate(r.URL.Query().Get("date"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	summary, err := s.useCase.GetDailySummary(date)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (s *Server) handlePrintTicket(w http.ResponseWriter, r *http.Request, _ domain.User) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		http.Error(w, "id de pedido requerido", http.StatusBadRequest)
		return
	}
	order, err := s.useCase.GetOrderByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "pedido no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	text := printerpkg.TicketText(order)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"order_id":      order.ID,
		"text":          text,
		"escpos_base64": base64.StdEncoding.EncodeToString(printerpkg.TicketBytes(order)),
	})
}

func formatCOP(value float64) string {
	return "$" + strconv.FormatFloat(value, 'f', 0, 64)
}

// --- Auditoría y ventas ---
