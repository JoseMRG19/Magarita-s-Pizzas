package httpadapter

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
)

func (s *Server) handleListOrders(w http.ResponseWriter, r *http.Request, user domain.User) {
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	all := r.URL.Query().Get("all") == "1" && user.Role == "admin"

	var (
		orders []domain.Order
		err    error
	)
	if all {
		orders, err = s.useCase.GetOrders()
	} else {
		if date == "" {
			date = operationalDay(time.Now())
		} else {
			parsed, parseErr := time.Parse("2006-01-02", date)
			if parseErr != nil {
				http.Error(w, "fecha inválida, usa formato YYYY-MM-DD", http.StatusBadRequest)
				return
			}
			date = parsed.Format("2006-01-02")
		}
		orders, err = s.useCase.GetOrdersByOperationalDay(date)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, orders)
}

func (s *Server) handleCreateOrder(w http.ResponseWriter, r *http.Request, user domain.User) {
	var order domain.Order
	if !decodeJSON(w, r, &order) {
		return
	}
	itemsTotal, err := normalizeItems(order.Items)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	order.Status = domain.StatusPending
	order.UserID = user.ID
	order.Time = time.Now().Format("15:04")
	order.Delivery = strings.TrimSpace(order.Delivery)
	order.Pay = strings.TrimSpace(order.Pay)
	order.Client = strings.TrimSpace(order.Client)
	order.Phone = strings.TrimSpace(order.Phone)
	order.Source = strings.TrimSpace(order.Source)
	order.Addr = strings.TrimSpace(order.Addr)
	if order.Delivery == "" {
		order.Delivery = "Domicilio"
	}
	if order.Pay == "" {
		order.Pay = "Efectivo"
	}
	if order.Client == "" {
		http.Error(w, "debes ingresar el nombre del cliente", http.StatusBadRequest)
		return
	}
	if order.Delivery == "Domicilio" && order.Addr == "" {
		http.Error(w, "debes ingresar la dirección del domicilio", http.StatusBadRequest)
		return
	}
	if order.Delivery == "Mesa" && order.Addr == "" {
		http.Error(w, "debes ingresar el número de mesa o una nota", http.StatusBadRequest)
		return
	}
	if order.Source == "" {
		order.Source = "Caja"
	}
	if order.DeliveryFee < 0 {
		http.Error(w, "el valor del domicilio no puede ser negativo", http.StatusBadRequest)
		return
	}
	order.DeliveryFee = math.Round(order.DeliveryFee*100) / 100
	if order.Delivery == "Domicilio" && order.DeliveryFee <= 0 {
		http.Error(w, "debes ingresar el valor del domicilio", http.StatusBadRequest)
		return
	}
	if order.Delivery != "Domicilio" {
		order.DeliveryFee = 0
	}
	order.Total = math.Round((itemsTotal+order.DeliveryFee)*100) / 100

	created, err := s.useCase.CreateOrder(order)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	created.UserName = user.Username
	created.UserRole = user.Role
	s.audit(user.ID, "order.create", fmt.Sprintf("Se creó el pedido #%04d para el cliente %s (%s, %s)", created.ID, created.Client, created.Delivery, created.Pay))
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleUpdateOrder(w http.ResponseWriter, r *http.Request, user domain.User) {
	var order domain.Order
	if !decodeJSON(w, r, &order) {
		return
	}
	if order.ID <= 0 {
		http.Error(w, "id requerido", http.StatusBadRequest)
		return
	}
	existing, err := s.useCase.GetOrderByID(order.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "pedido no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	itemsTotal, err := normalizeItems(order.Items)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	status := normalizeStatus(order.Status)
	if !validStatus(status) {
		status = existing.Status
	}
	order.Status = status
	order.UserID = existing.UserID
	if order.UserID == 0 {
		order.UserID = user.ID
	}
	if strings.TrimSpace(order.Time) == "" {
		order.Time = existing.Time
	}
	if strings.TrimSpace(order.Source) == "" {
		order.Source = existing.Source
	}
	order.Delivery = strings.TrimSpace(order.Delivery)
	if order.Delivery == "" {
		order.Delivery = existing.Delivery
	}
	order.Client = strings.TrimSpace(order.Client)
	if order.Client == "" {
		http.Error(w, "debes ingresar el nombre del cliente", http.StatusBadRequest)
		return
	}
	order.Phone = strings.TrimSpace(order.Phone)
	order.Pay = strings.TrimSpace(order.Pay)
	if order.Pay == "" {
		order.Pay = existing.Pay
	}
	order.Addr = strings.TrimSpace(order.Addr)
	if order.Delivery == "Domicilio" && order.Addr == "" {
		http.Error(w, "debes ingresar la dirección del domicilio", http.StatusBadRequest)
		return
	}
	if order.Delivery == "Mesa" && order.Addr == "" {
		http.Error(w, "debes ingresar el número de mesa o una nota", http.StatusBadRequest)
		return
	}
	if order.DeliveryFee < 0 {
		http.Error(w, "el valor del domicilio no puede ser negativo", http.StatusBadRequest)
		return
	}
	order.DeliveryFee = math.Round(order.DeliveryFee*100) / 100
	if order.Delivery == "Domicilio" && order.DeliveryFee <= 0 {
		http.Error(w, "debes ingresar el valor del domicilio", http.StatusBadRequest)
		return
	}
	if order.Delivery != "Domicilio" {
		order.DeliveryFee = 0
	}
	order.Total = math.Round((itemsTotal+order.DeliveryFee)*100) / 100
	order.CreatedAt = existing.CreatedAt

	updated, err := s.useCase.UpdateOrder(order)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "pedido no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	updated.UserName = existing.UserName
	updated.UserRole = existing.UserRole
	s.audit(user.ID, "order.update", fmt.Sprintf("Se actualizó el pedido #%04d (cliente: %s, total: %s)", updated.ID, updated.Client, formatCOP(updated.Total)))
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteOrder(w http.ResponseWriter, r *http.Request, admin domain.User) {
	id := 0
	if raw := r.URL.Query().Get("id"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			http.Error(w, "id inválido", http.StatusBadRequest)
			return
		}
		id = parsed
	} else {
		var body struct {
			ID int `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
			id = body.ID
		}
	}
	if id <= 0 {
		http.Error(w, "id requerido", http.StatusBadRequest)
		return
	}
	if err := s.useCase.DeleteOrder(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "pedido no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.audit(admin.ID, "order.delete", fmt.Sprintf("Se eliminó el pedido #%04d", id))
	writeJSON(w, http.StatusOK, map[string]bool{"success": true})
}

func (s *Server) handleUpdateStatus(w http.ResponseWriter, r *http.Request, user domain.User) {
	var body struct {
		ID     int    `json:"id"`
		Status string `json:"status"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	status := normalizeStatus(body.Status)
	if body.ID <= 0 || !validStatus(status) {
		http.Error(w, "id o estado inválido", http.StatusBadRequest)
		return
	}
	if err := s.useCase.UpdateStatus(body.ID, status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "pedido no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.audit(user.ID, "order.status", fmt.Sprintf("El pedido #%04d cambió de estado a: %s", body.ID, status))
	writeJSON(w, http.StatusOK, map[string]interface{}{"success": true, "status": status})
}

func (s *Server) setOrderStatus(w http.ResponseWriter, r *http.Request, user domain.User, status string) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}
	if err := s.useCase.UpdateStatus(id, status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "pedido no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.audit(user.ID, "order.status", fmt.Sprintf("El pedido #%04d cambió de estado a: %s", id, status))
	writeJSON(w, http.StatusOK, map[string]interface{}{"success": true, "status": status})
}

func (s *Server) handleOrderReady(w http.ResponseWriter, r *http.Request, user domain.User) {
	s.setOrderStatus(w, r, user, domain.StatusReady)
}

func (s *Server) handleOrderEnCocina(w http.ResponseWriter, r *http.Request, user domain.User) {
	s.setOrderStatus(w, r, user, domain.StatusPending)
}

func parseDate(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return operationalDay(time.Now()), nil
	}
	parsed, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return "", errors.New("fecha inválida, usa formato YYYY-MM-DD")
	}
	return parsed.Format("2006-01-02"), nil
}
