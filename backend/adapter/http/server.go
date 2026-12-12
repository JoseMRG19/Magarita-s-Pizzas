package httpadapter

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	printerpkg "github.com/JoseMRG19/Magarita-s-Pizzas/backend/adapter/printer"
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
	printer *printerpkg.Printer

	mu       sync.Mutex
	sessions map[string]sessionEntry
}

// NewServer crea una nueva instancia del servidor.
func NewServer(uc *usecase.OrderUseCase) *Server {
	return &Server{
		useCase:  uc,
		mux:      http.NewServeMux(),
		printer:  printerpkg.New(),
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

	// Categorías
	s.mux.HandleFunc("GET /api/categories", s.auth(s.handleCategories))
	s.mux.HandleFunc("POST /api/categories", s.admin(s.handleCreateCategory))
	s.mux.HandleFunc("DELETE /api/categories/{id}", s.admin(s.handleDeleteCategory))

	// Pedidos
	s.mux.HandleFunc("GET /api/orders", s.auth(s.handleListOrders))
	s.mux.HandleFunc("POST /api/orders", s.auth(s.handleCreateOrder))
	s.mux.HandleFunc("PUT /api/orders", s.auth(s.handleUpdateOrder))
	s.mux.HandleFunc("DELETE /api/orders", s.admin(s.handleDeleteOrder))
	s.mux.HandleFunc("POST /api/orders/status", s.auth(s.handleUpdateStatus))
	s.mux.HandleFunc("POST /api/orders/ready/{id}", s.auth(s.handleOrderReady))
	s.mux.HandleFunc("POST /api/orders/en_cocina/{id}", s.auth(s.handleOrderEnCocina))
	s.mux.HandleFunc("GET /api/orders/summary", s.auth(s.handleDailySummary))
	s.mux.HandleFunc("GET /api/orders/export", s.admin(s.handleExportExcel))
	s.mux.HandleFunc("GET /api/orders/print", s.auth(s.handlePrintTicket))
	s.mux.HandleFunc("POST /api/orders/print", s.auth(s.handlePrintOrder))

	// Auditoría y ventas (solo admin)
	s.mux.HandleFunc("GET /api/audit", s.admin(s.handleAuditLogs))
	s.mux.HandleFunc("GET /api/ventas", s.admin(s.handleListarVentas))
	s.mux.HandleFunc("GET /api/ventas/{id}", s.admin(s.handleVerVentaID))

	// Configuración
	s.mux.HandleFunc("GET /api/settings/bordes", s.auth(s.handleGetBordePrices))
	s.mux.HandleFunc("PUT /api/settings/bordes", s.admin(s.handleSetBordePrices))
	s.mux.HandleFunc("GET /api/settings/printer", s.admin(s.handleGetPrinterSettings))
	s.mux.HandleFunc("PUT /api/settings/printer", s.admin(s.handleSetPrinterSettings))
	s.mux.HandleFunc("POST /api/settings/printer/test", s.admin(s.handleTestPrinter))

	// Caja / balance del día (solo admin)
	s.mux.HandleFunc("GET /api/cash", s.admin(s.handleGetCashDay))
	s.mux.HandleFunc("POST /api/cash/open", s.admin(s.handleSaveCashSession))
	s.mux.HandleFunc("PUT /api/cash/open", s.admin(s.handleSaveCashSession))
	s.mux.HandleFunc("POST /api/cash/movements", s.admin(s.handleCreateCashMovement))
	s.mux.HandleFunc("DELETE /api/cash/movements/{id}", s.admin(s.handleDeleteCashMovement))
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
