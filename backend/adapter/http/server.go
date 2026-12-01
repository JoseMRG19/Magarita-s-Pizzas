package httpadapter

import (
	"encoding/json"
	"net"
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
	http.HandleFunc("/api/auth/status", s.handleAuthStatus)
	http.HandleFunc("/api/auth/setup", s.handleAuthSetup)
	http.HandleFunc("/api/users", s.handleUsers)
	http.HandleFunc("/api/network", s.handleNetwork)
	http.HandleFunc("/api/products", s.handleProducts)
	http.HandleFunc("/api/orders", s.handleOrders)
	http.HandleFunc("/api/orders/status", s.handleUpdateStatus)
	http.HandleFunc("/api/orders/summary", s.handleDailySummary)
	http.HandleFunc("/api/orders/export", s.handleExportExcel)
	http.HandleFunc("/api/orders/print", s.handlePrintTicket)
	http.HandleFunc("/api/orders/ready/", s.handleOrderReady)
	http.HandleFunc("/api/orders/en_cocina/", s.handleOrderEnCocina)
	http.HandleFunc("/api/audit", s.handleAuditLogs)
	http.HandleFunc("/api/productos", s.handleProductos)
	http.HandleFunc("/api/productos/editar/", s.handleEditarProducto)
	http.HandleFunc("/api/productos/desactivar/", s.handleDesactivarProducto)
	http.HandleFunc("/api/ventas", s.handleListarVentas)
	http.HandleFunc("/api/ventas/", s.handleVerVentaID)
}

// allowOptions maneja la petición OPTIONS para CORS.
func allowOptions(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(200)
		return
	}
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
	} else if r.Method == http.MethodPut {
		var order domain.Order
		if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if order.ID == 0 {
			http.Error(w, "id requerido", http.StatusBadRequest)
			return
		}
		updated, err := s.useCase.UpdateOrder(order)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(updated)
	} else if r.Method == http.MethodDelete {
		idStr := r.URL.Query().Get("id")
		var body struct{ ID int `json:"id"` }
		if idStr == "" {
			_ = json.NewDecoder(r.Body).Decode(&body)
		} else {
			id, _ := strconv.Atoi(idStr)
			body.ID = id
		}
		if body.ID == 0 {
			http.Error(w, "id requerido", http.StatusBadRequest)
			return
		}
		if err := s.useCase.DeleteOrder(body.ID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"success": true})
	}
}

// handleUpdateStatus cambia el estado de un pedido (usado para "en_cocina" y "listo").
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
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]float64{"total": 0})
}

// handleExportExcel exporta el cierre de caja a Excel.
func (s *Server) handleExportExcel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="reporte.xlsx"`)
}

// handlePrintTicket devuelve el ticket en base64 ESC/POS.
func (s *Server) handlePrintTicket(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	path := r.URL.Path
	parts := strings.Split(path, "/")
	_ = parts[len(parts)-1]
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"escpos_base64": "placeholder_ticket"})
}

// NUEVO: handleOrderReady marca la orden como "listo" (listo para retirar/entregar).
func (s *Server) handleOrderReady(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Extraer ID de la URL: /api/orders/ready/5
	path := r.URL.Path
	parts := strings.Split(path, "/")
	idStr := parts[len(parts)-1]
	id, _ := strconv.Atoi(idStr)
	// Llamamos al caso de uso para cambiar el estado a "listo"
	err := s.useCase.UpdateStatus(id, "listo")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"listo": true})
}

// NUEVO: handleOrderEnCocina marca la orden como "en_cocina" (está siendo preparada).
func (s *Server) handleOrderEnCocina(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Extraer ID de la URL: /api/orders/en_cocina/5
	path := r.URL.Path
	parts := strings.Split(path, "/")
	// El ID es el último segmento después de "en_cocina/"
	idStr := parts[len(parts)-1]
	id, _ := strconv.Atoi(idStr)
	// Llamamos al caso de uso para cambiar el estado a "en_cocina"
	err := s.useCase.UpdateStatus(id, "en_cocina")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"en_cocina": true})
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

// NUEVOS HANDLERS PARA PRODUCTOS

func (s *Server) handleProductos(w http.ResponseWriter, r *http.Request) {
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

func (s *Server) handleEditarProducto(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	path := r.URL.Path
	parts := strings.Split(path, "/")
	id := parts[len(parts)-1]
	var input struct {
		Nombre string `json:"nombre"`
		Active bool   `json:"active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err := s.useCase.EditarProducto(id, input.Nombre, input.Active)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"editado": true})
}

func (s *Server) handleDesactivarProducto(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	path := r.URL.Path
	parts := strings.Split(path, "/")
	id := parts[len(parts)-1]
	err := s.useCase.DesactivarProducto(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"desactivado": true})
}

// NUEVOS HANDLERS PARA VENTAS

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
func (s *Server) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	hasUsers, err := s.useCase.HasUsers()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"has_users": hasUsers})
}

func (s *Server) handleAuthSetup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	hasUsers, err := s.useCase.HasUsers()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if hasUsers {
		http.Error(w, "ya existe un usuario administrador", http.StatusConflict)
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
	if strings.TrimSpace(body.Username) == "" || strings.TrimSpace(body.Password) == "" {
		http.Error(w, "usuario y contraseña son requeridos", http.StatusBadRequest)
		return
	}
	user, err := s.useCase.CreateUser(strings.TrimSpace(body.Username), body.Password, "admin")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		AdminUsername string `json:"admin_username"`
		AdminPassword string `json:"admin_password"`
		Username      string `json:"username"`
		Password      string `json:"password"`
		Role          string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	admin, err := s.useCase.Authenticate(body.AdminUsername, body.AdminPassword)
	if err != nil {
		http.Error(w, "contraseña de administrador incorrecta", http.StatusForbidden)
		return
	}
	if admin.Role != "admin" {
		http.Error(w, "solo un administrador puede crear usuarios", http.StatusForbidden)
		return
	}
	role := strings.TrimSpace(body.Role)
	if role == "" || role == "waiter" {
		role = "mesero"
	}
	if role != "mesero" && role != "admin" {
		http.Error(w, "rol inválido", http.StatusBadRequest)
		return
	}
	user, err := s.useCase.CreateUser(strings.TrimSpace(body.Username), body.Password, role)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (s *Server) handleNetwork(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ip := localIP()
	port := "8080"
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"ip":  ip,
		"url": "http://" + ip + ":" + port,
	})
}

func localIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "localhost"
	}

	var fallback string
	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok || ipNet.IP.IsLoopback() {
			continue
		}
		ip4 := ipNet.IP.To4()
		if ip4 == nil {
			continue
		}
		ip := ip4.String()
		if strings.HasPrefix(ip, "169.254.") {
			if fallback == "" {
				fallback = ip
			}
			continue
		}
		if strings.HasPrefix(ip, "192.168.") || strings.HasPrefix(ip, "10.") || strings.HasPrefix(ip, "172.") {
			return ip
		}
		if fallback == "" {
			fallback = ip
		}
	}
	if fallback != "" {
		return fallback
	}
	return "localhost"
}
