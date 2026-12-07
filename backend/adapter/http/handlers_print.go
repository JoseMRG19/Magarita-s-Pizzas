package httpadapter

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
)

type printOrderRequest struct {
	ID int `json:"id"`
}

// handlePrintOrder manda el ticket directo a la impresora configurada en el PC.
// Funciona igual desde cualquier teléfono: solo llega la petición por HTTP.
func (s *Server) handlePrintOrder(w http.ResponseWriter, r *http.Request, user domain.User) {
	var body printOrderRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.ID <= 0 {
		http.Error(w, "id de pedido requerido", http.StatusBadRequest)
		return
	}

	order, err := s.useCase.GetOrderByID(body.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "pedido no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := s.printer.Print(order); err != nil {
		s.audit(user.ID, "order.print_error", fmt.Sprintf("Pedido #%d: %v", order.ID, err))
		writeJSON(w, http.StatusBadGateway, map[string]interface{}{
			"success": false,
			"printer": s.printer.Name,
			"error":   err.Error(),
		})
		return
	}

	s.audit(user.ID, "order.print", fmt.Sprintf("Pedido #%d impreso en %s", order.ID, s.printer.Name))
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"printer": s.printer.Name,
	})
}
