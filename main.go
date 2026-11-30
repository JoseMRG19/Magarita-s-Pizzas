package main

import (
	"fmt"
	"net/http"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/adapter/db"
	httpadapter "github.com/JoseMRG19/Magarita-s-Pizzas/backend/adapter/http"
	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/usecase"
)

func main() {
	// Inicializar la base de datos SQLite (driver moderno, sin CGO)
	dbPath := "margaritas.db"
	repo, err := db.NewSQLiteRepository(dbPath)
	if err != nil {
		fmt.Println("Error al conectar con la base de datos:", err)
		return
	}

	// Inicializar el caso de uso con el repositorio
	useCase := usecase.NewOrderUseCase(repo)

	// Crear el servidor y registrar rutas
	server := httpadapter.NewServer(useCase)
	server.RegisterRoutes()

	// --- IMPRESIÓN DE ENDPOINTS EN LOGS ---
	fmt.Println("=========================================")
	fmt.Println("--- Endpoints del API disponibles ---")
	fmt.Println("=========================================")
	fmt.Println("POST   /api/login")
	fmt.Println("GET    /api/products")
	fmt.Println("GET/POST /api/orders")
	fmt.Println("POST   /api/orders/status")
	fmt.Println("GET    /api/orders/summary")
	fmt.Println("GET    /api/orders/export")
	fmt.Println("GET    /api/orders/print")
	fmt.Println("GET/POST /api/orders/ready")
	fmt.Println("GET/POST /api/orders/en_cocina")
	fmt.Println("GET    /api/productos")
	fmt.Println("PUT    /api/productos/editar/:id")
	fmt.Println("POST   /api/productos/desactivar/:id")
	fmt.Println("GET    /api/ventas")
	fmt.Println("GET    /api/ventas/:id")
	fmt.Println("GET    /api/audit")
	fmt.Println("=========================================")
	fmt.Println("Servidor local corriendo en http://localhost:8080 (Hexagonal Architecture)")
	fmt.Println("=========================================")

	// Iniciar el servidor HTTP
	http.ListenAndServe(":8080", nil)
}