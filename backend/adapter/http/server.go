package httpadapter

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/usecase"
)

// Server estructura el servidor HTTP.
type Server struct {
	useCase *usecase.OrderUseCase
}

// NewServer crea una nueva instancia del servidor.
func NewServer(uc *usecase.OrderUseCase) *Server {
	return &Server{useCase: uc}
}

// RegisterRoutes registra todas las rutas HTTP.
func (s *Server) RegisterRoutes() {
	http.HandleFunc("/api/login", s.handleLogin)
	http.HandleFunc("/api/products", s.handleProducts)
	http.HandleFunc("/api/orders", s.handleOrders)
	http.HandleFunc("/api/orders/status", s.handleUpdateStatus)
	http.HandleFunc("/api/orders/summary", s.handleDailySummary)
	http.HandleFunc("/api/orders/export", s.handleExportExcel)
	http.HandleFunc("/api/orders/print", s.handlePrintTicket)
	http.HandleFunc("/api/audit", s.handleAuditLogs)
	http.HandleFunc("/api/ventas", s.handleListarVentas)
	http.HandleFunc("/api/ventas/", s.handleVerVentaID)
}

// handleLogin gestiona el inicio de sesión.
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	user, err := s.useCase.Authenticate(body.Username, body.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// handleProducts lista los productos.
func (s *Server) handleProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	products, err := s.useCase.GetProducts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

// handleOrders gestiona la creación y lista de pedidos.
func (s *Server) handleOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		orders, err := s.useCase.GetOrders()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(orders)
	} else if r.Method == http.MethodPost {
		var order domain.Order
		if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		createdOrder, err := s.useCase.CreateOrder(order)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(createdOrder)
	}
}

// handleUpdateStatus cambia el estado de un pedido.
func (s *Server) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ID     int    `json:"id"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.useCase.UpdateStatus(body.ID, body.Status); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

// handleDailySummary devuelve el resumen de ventas.
func (s *Server) handleDailySummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	summary, err := s.useCase.GetDailySummary()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}

// handleExportExcel exporta el cierre de caja a Excel.
func (s *Server) handleExportExcel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, err := s.useCase.GetOrders(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// Lógica simplificada de exportación
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="reporte.xlsx"`)
}

// handlePrintTicket devuelve el ticket en base64 ESC/POS.
func (s *Server) handlePrintTicket(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Extraer ID de la URL: /api/orders/print/1
	path := r.URL.Path
	parts := strings.Split(path, "/")
	idStr := parts[len(parts)-1]
	_, _ = strconv.Atoi(idStr)
	// Lógica de impresión placeholder
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"escpos_base64": "placeholder_ticket"})
}

// handleAuditLogs devuelve los logs de actividad.
func (s *Server) handleAuditLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	logs, err := s.useCase.GetAuditLogs()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}

// NUEVOS HANDLERS PARA REPORTES

func (s *Server) handleListarVentas(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ventas, err := s.useCase.ListarVentasConDetalle()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ventas)
}

func (s *Server) handleVerVentaID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Extraer ID de la URL: /api/ventas/5
	path := r.URL.Path
	parts := strings.Split(path, "/")
	idStr := parts[len(parts)-1]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	ventas, err := s.useCase.ListarVentasConDetalle()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var ventaEncontrada map[string]interface{}
	for _, v := range ventas {
		if vi, ok := v["venta_id"].(float64); ok && int(vi) == id {
			ventaEncontrada = v
			break
		}
	}
	if ventaEncontrada == nil {
		http.Error(w, "venta no encontrada", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ventaEncontrada)
}