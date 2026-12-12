package httpadapter

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
)

// --- CAJA / BALANCE DEL DÍA ---

func (s *Server) handleGetCashDay(w http.ResponseWriter, r *http.Request, _ domain.User) {
	date := operationalDay(time.Now())
	if raw := strings.TrimSpace(r.URL.Query().Get("date")); raw != "" {
		parsed, err := time.Parse("2006-01-02", raw)
		if err != nil {
			http.Error(w, "fecha inválida, usa formato YYYY-MM-DD", http.StatusBadRequest)
			return
		}
		date = parsed.Format("2006-01-02")
	}

	day, err := s.useCase.GetCashDay(date)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, day)
}

func (s *Server) handleSaveCashSession(w http.ResponseWriter, r *http.Request, admin domain.User) {
	var body struct {
		OpeningCash   float64 `json:"opening_cash"`
		OpeningOnline float64 `json:"opening_online"`
		Note          string  `json:"note"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.OpeningCash < 0 || body.OpeningOnline < 0 {
		http.Error(w, "la base no puede ser negativa", http.StatusBadRequest)
		return
	}

	date := operationalDay(time.Now())
	_, existingErr := s.useCase.GetCashSession(date)
	isUpdate := existingErr == nil

	session := domain.CashSession{
		OperationalDate: date,
		OpeningCash:     roundMoney(body.OpeningCash),
		OpeningOnline:   roundMoney(body.OpeningOnline),
		Note:            strings.TrimSpace(body.Note),
		OpenedBy:        admin.ID,
	}
	saved, err := s.useCase.SaveCashSession(session)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	action := "cash.open"
	detalle := fmt.Sprintf("Se guardó la base de caja del día %s: efectivo %s, online %s", date,
		formatCOP(saved.OpeningCash), formatCOP(saved.OpeningOnline))
	if isUpdate {
		action = "cash.open.update"
		detalle = fmt.Sprintf("Se actualizó la base de caja del día %s: efectivo %s, online %s", date,
			formatCOP(saved.OpeningCash), formatCOP(saved.OpeningOnline))
	}
	if strings.TrimSpace(saved.Note) != "" {
		detalle += ". Nota: " + strings.TrimSpace(saved.Note)
	}
	s.audit(admin.ID, action, detalle)
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleCreateCashMovement(w http.ResponseWriter, r *http.Request, admin domain.User) {
	var body struct {
		Kind        string  `json:"kind"`
		Description string  `json:"description"`
		WorkerName  string  `json:"worker_name"`
		Amount      float64 `json:"amount"`
		Method      string  `json:"method"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	kind := strings.ToLower(strings.TrimSpace(body.Kind))
	switch kind {
	case domain.CashKindSupplies, domain.CashKindWorker, domain.CashKindOther, domain.CashKindBaseIn:
	default:
		http.Error(w, "tipo de movimiento inválido", http.StatusBadRequest)
		return
	}
	amount := roundMoney(body.Amount)
	if amount <= 0 {
		http.Error(w, "el valor debe ser mayor a cero", http.StatusBadRequest)
		return
	}

	workerName := strings.TrimSpace(body.WorkerName)
	if kind == domain.CashKindWorker && workerName == "" {
		http.Error(w, "debes ingresar el nombre del trabajador", http.StatusBadRequest)
		return
	}

	method := ""
	if kind == domain.CashKindBaseIn {
		method = strings.ToLower(strings.TrimSpace(body.Method))
		if method != "cash" && method != "online" {
			http.Error(w, "debes indicar si el ingreso es a efectivo o a online", http.StatusBadRequest)
			return
		}
	}

	movement := domain.CashMovement{
		OperationalDate: operationalDay(time.Now()),
		Kind:            kind,
		Description:     strings.TrimSpace(body.Description),
		WorkerName:      workerName,
		Amount:          amount,
		Method:          method,
		CreatedBy:       admin.ID,
	}
	created, err := s.useCase.CreateCashMovement(movement)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	label := cashKindLabel(kind)
	detail := fmt.Sprintf("%s por %s", label, formatCOP(created.Amount))
	if created.WorkerName != "" {
		detail += ". Trabajador: " + created.WorkerName
	}
	if created.Description != "" {
		detail += ". Detalle: " + created.Description
	}
	if created.Method != "" {
		metodo := "efectivo"
		if created.Method == "online" {
			metodo = "online"
		}
		detail += ". Método: " + metodo
	}
	s.audit(admin.ID, "cash.movement.create", detail)
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleDeleteCashMovement(w http.ResponseWriter, r *http.Request, admin domain.User) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}
	if err := s.useCase.DeleteCashMovement(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "movimiento no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.audit(admin.ID, "cash.movement.delete", fmt.Sprintf("Se eliminó el movimiento de caja #%d", id))
	writeJSON(w, http.StatusOK, map[string]bool{"success": true})
}

func cashKindLabel(kind string) string {
	switch kind {
	case domain.CashKindSupplies:
		return "Insumos"
	case domain.CashKindWorker:
		return "Pago trabajador"
	case domain.CashKindOther:
		return "Otro gasto"
	case domain.CashKindBaseIn:
		return "Ingreso a base"
	default:
		return kind
	}
}

func roundMoney(value float64) float64 {
	return math.Round(value*100) / 100
}
