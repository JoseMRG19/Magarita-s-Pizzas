package httpadapter

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/usecase"
	"github.com/gorilla/mux"
)

type Server struct {
	useCase *usecase.OrderUseCase
}

func NewServer(uc *usecase.OrderUseCase) *Server {
	return &Server{useCase: uc}
}

func (s *Server) RegisterRoutes() {
	// Rutas de Autenticación
	http.HandleFunc("/api/login", s.handleLogin)
	http.HandleFunc("/api/products", s.handleProducts)

	// --- Rutas de Ventas y Reportes (Nuevas) ---
	http.HandleFunc("/api/ventas", s.handleListarVentas)      // GET: Listar todas las ventas con detalle
	http.HandleFunc("/api/ventas/{id}", s.handleVerVentaID)  // GET: Ver detalle de una venta específica

	// Rutas de Pedidos
	http.HandleFunc("/api/orders", s.handleOrders)
	http.HandleFunc("/api/orders/status", s.handleUpdateStatus)
	// ...

	// Rutas de Usuarios (Password, etc.)
	http.HandleFunc("/api/change-password", s.handleChangePassword)
}

func (s *Server) handleListarVentas(w http.ResponseWriter, r *http.Request) {
	// Solo permitir GET
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ventas, err := s.useCase.ListarVentasConDetalle()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, ventas)
}

func (s *Server) handleVerVentaID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Obtener el ID de la URL usando gorilla/mux
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	// Lógica para ver solo el detalle (items) de esa venta en específico.
	// Podríamos mejorar el repositorio para que acepte un ID y traiga solo ese, 
	// pero para ya, usamos la lista general y filtramos aquí, o llamamos a un método nuevo si existe.
	// Por simplicidad, traemos la lista y filtramos en memoria o usamos el repositorio directamente si tuviéramos un método "GetVentaByID".
	// Para este ejemplo, devolvemos la lista completa y el frontend filtrará, o implementemos una búsqueda simple.

	// Vamos a intentar traer la lista y filtrar en Go:
	ventas, err := s.useCase.ListarVentasConDetalle()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Filtrar la venta con ese ID
	var ventaEncontrada map[string]interface{}
	for _, v := range ventas {
		// El campo "venta_id" debería estar en el mapa
		idFloat, _ := v["venta_id"].(float64)
		if int(idFloat) == id {
			ventaEncontrada = v
			break
		}
	}

	if ventaEncontrada == nil {
		http.Error(w, "venta no encontrada", http.StatusNotFound)
		return
	}

	writeJSON(w, ventaEncontrada)
}

// ... (Los demás handlers como handleLogin, handleProducts, etc. deberían estar aquí,
// pero los omitiré por brevedad, asumen que los tienes o los copiarás de la versión anterior) ...

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func enableCors(w *http.ResponseWriter) {
	(*w).Header().Set("Access-Control-Allow-Origin", "*")
	(*w).Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
	(*w).Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}