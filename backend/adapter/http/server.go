package httpadapter

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/usecase"
)

const sessionTTL = 24 * time.Hour

type sessionEntry struct {
	user    domain.User
	expires time.Time
}

// Server estructura el servidor HTTP.
type Server struct {
	useCase *usecase.OrderUseCase
	mux     *http.ServeMux

	mu       sync.Mutex
	sessions map[string]sessionEntry
}

// NewServer crea una nueva instancia del servidor.
func NewServer(uc *usecase.OrderUseCase) *Server {
	return &Server{
		useCase:  uc,
		mux:      http.NewServeMux(),
		sessions: make(map[string]sessionEntry),
	}
}

// RegisterRoutes registra todas las rutas HTTP.
func (s *Server) RegisterRoutes() {
	// Públicas
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/network", s.handleNetwork)
	s.mux.HandleFunc("GET /api/auth/status", s.handleAuthStatus)
	s.mux.HandleFunc("POST /api/auth/setup", s.handleAuthSetup)
	s.mux.HandleFunc("POST /api/login", s.handleLogin)
	s.mux.HandleFunc("POST /api/logout", s.handleLogout)

	// Usuarios (solo admin)
	s.mux.HandleFunc("POST /api/users", s.admin(s.handleUsers))

	// Productos
	s.mux.HandleFunc("GET /api/products", s.auth(s.handleProducts))
	s.mux.HandleFunc("POST /api/products", s.admin(s.handleCreateProduct))
	s.mux.HandleFunc("GET /api/productos", s.auth(s.handleProducts))
	s.mux.HandleFunc("PUT /api/productos/editar/{id}", s.admin(s.handleEditarProducto))
	s.mux.HandleFunc("POST /api/productos/desactivar/{id}", s.admin(s.handleDesactivarProducto))

	// Pedidos
	s.mux.HandleFunc("GET /api/orders", s.auth(s.handleListOrders))
	s.mux.HandleFunc("POST /api/orders", s.auth(s.handleCreateOrder))
	s.mux.HandleFunc("PUT /api/orders", s.auth(s.handleUpdateOrder))
	s.mux.HandleFunc("DELETE /api/orders", s.admin(s.handleDeleteOrder))
	s.mux.HandleFunc("POST /api/orders/status", s.auth(s.handleUpdateStatus))
	s.mux.HandleFunc("POST /api/orders/ready/{id}", s.auth(s.handleOrderReady))
	s.mux.HandleFunc("POST /api/orders/en_cocina/{id}", s.auth(s.handleOrderEnCocina))
	s.mux.HandleFunc("GET /api/orders/summary", s.auth(s.handleDailySummary))
	s.mux.HandleFunc("GET /api/orders/export", s.admin(s.handleExportCSV))
	s.mux.HandleFunc("GET /api/orders/print", s.auth(s.handlePrintTicket))

	// Auditoría y ventas (solo admin)
	s.mux.HandleFunc("GET /api/audit", s.admin(s.handleAuditLogs))
	s.mux.HandleFunc("GET /api/ventas", s.admin(s.handleListarVentas))
	s.mux.HandleFunc("GET /api/ventas/{id}", s.admin(s.handleVerVentaID))
}

// Handler devuelve el servidor HTTP con CORS, recuperación de pánicos y cabeceras seguras.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")

		if origin := r.Header.Get("Origin"); origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}

		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("pánico en %s %s: %v", r.Method, r.URL.Path, rec)
				http.Error(w, "error interno del servidor", http.StatusInternalServerError)
			}
		}()

		s.mux.ServeHTTP(w, r)
	})
}

// --- Helpers de autenticación ---

func (s *Server) createSession(user domain.User) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)

	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for t, entry := range s.sessions {
		if now.After(entry.expires) {
			delete(s.sessions, t)
		}
	}
	user.Password = ""
	s.sessions[token] = sessionEntry{user: user, expires: now.Add(sessionTTL)}
	return token, nil
}

func (s *Server) sessionUser(r *http.Request) (domain.User, bool) {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(strings.ToLower(header), "bearer ") {
		return domain.User{}, false
	}
	token := strings.TrimSpace(header[7:])
	if token == "" {
		return domain.User{}, false
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.sessions[token]
	if !ok {
		return domain.User{}, false
	}
	if time.Now().After(entry.expires) {
		delete(s.sessions, token)
		return domain.User{}, false
	}
	return entry.user, true
}

func (s *Server) destroySession(r *http.Request) {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(strings.ToLower(header), "bearer ") {
		return
	}
	token := strings.TrimSpace(header[7:])
	s.mu.Lock()
	delete(s.sessions, token)
	s.mu.Unlock()
}

type authedHandler func(http.ResponseWriter, *http.Request, domain.User)

func (s *Server) auth(next authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := s.sessionUser(r)
		if !ok {
			http.Error(w, "sesión inválida o expirada", http.StatusUnauthorized)
			return
		}
		next(w, r, user)
	}
}

func (s *Server) admin(next authedHandler) http.HandlerFunc {
	return s.auth(func(w http.ResponseWriter, r *http.Request, user domain.User) {
		if user.Role != "admin" {
			http.Error(w, "solo un administrador puede realizar esta acción", http.StatusForbidden)
			return
		}
		next(w, r, user)
	})
}

func (s *Server) audit(userID int, action, details string) {
	_ = s.useCase.LogAudit(userID, action, details)
}

// --- Helpers HTTP ---

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(dst); err != nil {
		http.Error(w, "JSON inválido: "+err.Error(), http.StatusBadRequest)
		return false
	}
	return true
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "time": time.Now().Format(time.RFC3339)})
}

// --- Autenticación ---

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	user, err := s.useCase.Authenticate(strings.TrimSpace(body.Username), body.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	token, err := s.createSession(user)
	if err != nil {
		http.Error(w, "no se pudo crear la sesión", http.StatusInternalServerError)
		return
	}
	user.Token = token
	s.audit(user.ID, "auth.login", "Inicio de sesión")
	writeJSON(w, http.StatusOK, user)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.destroySession(r)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	hasUsers, err := s.useCase.HasUsers()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"has_users": hasUsers})
}

func (s *Server) handleAuthSetup(w http.ResponseWriter, r *http.Request) {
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
	if !decodeJSON(w, r, &body) {
		return
	}
	username := strings.TrimSpace(body.Username)
	if username == "" || len(body.Password) < 4 {
		http.Error(w, "usuario requerido y contraseña de al menos 4 caracteres", http.StatusBadRequest)
		return
	}
	user, err := s.useCase.CreateUser(username, body.Password, "admin")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	token, err := s.createSession(user)
	if err != nil {
		http.Error(w, "no se pudo crear la sesión", http.StatusInternalServerError)
		return
	}
	user.Token = token
	s.audit(user.ID, "auth.setup", "Administrador inicial creado")
	writeJSON(w, http.StatusCreated, user)
}

func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request, admin domain.User) {
	var body struct {
		AdminPassword string `json:"admin_password"`
		Username      string `json:"username"`
		Password      string `json:"password"`
		Role          string `json:"role"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	// Defensa adicional: si envían la contraseña del admin, debe ser correcta.
	if strings.TrimSpace(body.AdminPassword) != "" {
		if _, err := s.useCase.Authenticate(admin.Username, body.AdminPassword); err != nil {
			http.Error(w, "contraseña de administrador incorrecta", http.StatusForbidden)
			return
		}
	}
	role := strings.TrimSpace(body.Role)
	if role == "" || role == "waiter" {
		role = "mesero"
	}
	if role != "mesero" && role != "admin" {
		http.Error(w, "rol inválido", http.StatusBadRequest)
		return
	}
	username := strings.TrimSpace(body.Username)
	if username == "" || len(body.Password) < 4 {
		http.Error(w, "usuario requerido y contraseña de al menos 4 caracteres", http.StatusBadRequest)
		return
	}
	user, err := s.useCase.CreateUser(username, body.Password, role)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			http.Error(w, "el usuario ya existe", http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.audit(admin.ID, "user.create", fmt.Sprintf("Usuario %s (%s) creado", user.Username, user.Role))
	writeJSON(w, http.StatusCreated, user)
}

// --- Productos ---

func (s *Server) handleProducts(w http.ResponseWriter, r *http.Request, _ domain.User) {
	products, err := s.useCase.GetProducts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, products)
}

func validateProduct(p domain.Product) error {
	if strings.TrimSpace(p.ID) == "" {
		return errors.New("id de producto requerido")
	}
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("nombre de producto requerido")
	}
	if len(p.Sizes) == 0 {
		return errors.New("el producto debe tener al menos un tamaño/precio")
	}
	for _, size := range p.Sizes {
		if strings.TrimSpace(size.Name) == "" {
			return errors.New("cada tamaño debe tener nombre")
		}
		if size.Price < 0 {
			return errors.New("el precio no puede ser negativo")
		}
	}
	return nil
}

func (s *Server) handleCreateProduct(w http.ResponseWriter, r *http.Request, admin domain.User) {
	var product domain.Product
	if !decodeJSON(w, r, &product) {
		return
	}
	if err := validateProduct(product); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if product.Borde != 0 {
		product.Borde = 1
	}
	if err := s.useCase.CrearProducto(product); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			http.Error(w, "ya existe un producto con ese id", http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.audit(admin.ID, "product.create", fmt.Sprintf("Producto %s (%s) creado", product.Name, product.ID))
	writeJSON(w, http.StatusCreated, product)
}

func (s *Server) handleEditarProducto(w http.ResponseWriter, r *http.Request, admin domain.User) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		http.Error(w, "id requerido", http.StatusBadRequest)
		return
	}
	var product domain.Product
	if !decodeJSON(w, r, &product) {
		return
	}
	product.ID = id
	if err := validateProduct(product); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if product.Borde != 0 {
		product.Borde = 1
	}
	if err := s.useCase.EditarProducto(product); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "producto no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.audit(admin.ID, "product.update", fmt.Sprintf("Producto %s (%s) actualizado", product.Name, product.ID))
	writeJSON(w, http.StatusOK, product)
}

func (s *Server) handleDesactivarProducto(w http.ResponseWriter, r *http.Request, admin domain.User) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		http.Error(w, "id requerido", http.StatusBadRequest)
		return
	}
	if err := s.useCase.DesactivarProducto(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "producto no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.audit(admin.ID, "product.deactivate", fmt.Sprintf("Producto %s desactivado", id))
	writeJSON(w, http.StatusOK, map[string]bool{"success": true})
}

// --- Pedidos ---

func validStatus(status string) bool {
	switch status {
	case domain.StatusPending, domain.StatusReady, domain.StatusDelivered:
		return true
	default:
		return false
	}
}

func normalizeStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case domain.StatusPending, "en_cocina", "en cocina", "en-cocina":
		return domain.StatusPending
	case domain.StatusReady, "listo", "lista":
		return domain.StatusReady
	case domain.StatusDelivered, "done", "entregado", "completado":
		return domain.StatusDelivered
	default:
		return ""
	}
}

func normalizeItems(items []domain.OrderItem) (float64, error) {
	if len(items) == 0 {
		return 0, errors.New("el pedido debe tener al menos un producto")
	}
	total := 0.0
	for i := range items {
		if items[i].Qty <= 0 {
			return 0, errors.New("la cantidad de cada producto debe ser mayor a cero")
		}
		if items[i].Total < 0 {
			return 0, errors.New("el total de un producto no puede ser negativo")
		}
		items[i].Total = math.Round(items[i].Total*100) / 100
		total += items[i].Total
	}
	return math.Round(total*100) / 100, nil
}

func (s *Server) handleListOrders(w http.ResponseWriter, r *http.Request, _ domain.User) {
	orders, err := s.useCase.GetOrders()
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
	total, err := normalizeItems(order.Items)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	order.Total = total
	order.Status = domain.StatusPending
	order.UserID = user.ID
	order.Time = time.Now().Format("15:04")
	if strings.TrimSpace(order.Delivery) == "" {
		order.Delivery = "Domicilio"
	}
	if strings.TrimSpace(order.Pay) == "" {
		order.Pay = "Efectivo"
	}
	if strings.TrimSpace(order.Client) == "" {
		order.Client = "Cliente Mostrador"
	}
	if strings.TrimSpace(order.Source) == "" {
		order.Source = "Caja"
	}

	created, err := s.useCase.CreateOrder(order)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.audit(user.ID, "order.create", fmt.Sprintf("Pedido #%d creado por %s", created.ID, created.Client))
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
	total, err := normalizeItems(order.Items)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	order.Total = total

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
	if strings.TrimSpace(order.Delivery) == "" {
		order.Delivery = existing.Delivery
	}
	if strings.TrimSpace(order.Client) == "" {
		order.Client = existing.Client
	}
	if strings.TrimSpace(order.Pay) == "" {
		order.Pay = existing.Pay
	}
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
	s.audit(user.ID, "order.update", fmt.Sprintf("Pedido #%d actualizado", updated.ID))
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
	s.audit(admin.ID, "order.delete", fmt.Sprintf("Pedido #%d eliminado", id))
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
	s.audit(user.ID, "order.status", fmt.Sprintf("Pedido #%d -> %s", body.ID, status))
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
	s.audit(user.ID, "order.status", fmt.Sprintf("Pedido #%d -> %s", id, status))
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
		return time.Now().Format("2006-01-02"), nil
	}
	parsed, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return "", errors.New("fecha inválida, usa formato YYYY-MM-DD")
	}
	return parsed.Format("2006-01-02"), nil
}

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

func (s *Server) handleExportCSV(w http.ResponseWriter, r *http.Request, admin domain.User) {
	date, err := parseDate(r.URL.Query().Get("date"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	orders, err := s.useCase.GetOrders()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="cierre_%s.csv"`, date))
	_, _ = w.Write([]byte("\ufeff"))

	writer := csv.NewWriter(w)
	_ = writer.Write([]string{"Fecha", "Hora", "Pedido", "Cliente", "Entrega", "Dirección/Nota", "Pago", "Estado", "Mesero", "Total"})
	total := 0.0
	count := 0
	for _, order := range orders {
		if !strings.HasPrefix(order.CreatedAt, date) {
			continue
		}
		total += order.Total
		count++
		_ = writer.Write([]string{
			date,
			order.Time,
			fmt.Sprintf("#%04d", order.ID),
			order.Client,
			order.Delivery,
			order.Addr,
			order.Pay,
			order.Status,
			order.UserName,
			strconv.FormatFloat(order.Total, 'f', 0, 64),
		})
	}
	_ = writer.Write([]string{"", "", "", "", "", "", "", fmt.Sprintf("TOTAL (%d pedidos)", count), "", strconv.FormatFloat(total, 'f', 0, 64)})
	writer.Flush()
	s.audit(admin.ID, "report.export", fmt.Sprintf("Cierre de caja %s exportado (%d pedidos)", date, count))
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

	var b strings.Builder
	fmt.Fprintf(&b, "MARGARITA'S PIZZAS\n")
	fmt.Fprintf(&b, "Sabanagrande, Atlantico\n")
	fmt.Fprintf(&b, "PEDIDO #%04d  %s\n", order.ID, order.Time)
	b.WriteString("--------------------------------\n")
	fmt.Fprintf(&b, "Entrega: %s\n", order.Delivery)
	fmt.Fprintf(&b, "Cliente: %s\n", order.Client)
	if order.Addr != "" {
		fmt.Fprintf(&b, "Dir/Nota: %s\n", order.Addr)
	}
	fmt.Fprintf(&b, "Pago: %s\n", order.Pay)
	b.WriteString("--------------------------------\n")
	for _, item := range order.Items {
		fmt.Fprintf(&b, "%dx %s (%s)\n", item.Qty, item.Name, item.Size)
		if item.Borde {
			b.WriteString("   + Borde de queso\n")
		}
		fmt.Fprintf(&b, "   %s\n", formatCOP(item.Total))
	}
	b.WriteString("--------------------------------\n")
	fmt.Fprintf(&b, "TOTAL: %s\n", formatCOP(order.Total))
	b.WriteString("--------------------------------\n")
	b.WriteString("Gracias por su compra!\n")

	text := b.String()
	escpos := "\x1b@" + text + "\n\n\n\x1dV\x00"
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"order_id":      order.ID,
		"text":          text,
		"escpos_base64": base64.StdEncoding.EncodeToString([]byte(escpos)),
	})
}

func formatCOP(value float64) string {
	return "$" + strconv.FormatFloat(value, 'f', 0, 64)
}

// --- Auditoría y ventas ---

func (s *Server) handleAuditLogs(w http.ResponseWriter, r *http.Request, _ domain.User) {
	logs, err := s.useCase.GetAuditLogs()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, logs)
}

func (s *Server) handleListarVentas(w http.ResponseWriter, r *http.Request, _ domain.User) {
	ventas, err := s.useCase.ListarVentasConDetalle()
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
	ventas, err := s.useCase.ListarVentasConDetalle()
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

// --- Red ---

func (s *Server) handleNetwork(w http.ResponseWriter, r *http.Request) {
	ip := localIP()
	writeJSON(w, http.StatusOK, map[string]string{
		"ip":  ip,
		"url": "http://" + ip + ":8080",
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
