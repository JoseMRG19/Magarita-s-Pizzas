package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/adapter/db"
	httpadapter "github.com/JoseMRG19/Magarita-s-Pizzas/backend/adapter/http"
	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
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

	// Sembrar solo productos al iniciar
	seedInitialProducts(useCase)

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

	// Servir frontend compilado si existe
	distDir := "./frontend/dist"
	if _, err := os.Stat(distDir); err == nil {
		fs := http.FileServer(http.Dir(distDir))
		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if _, err := os.Stat(distDir + r.URL.Path); os.IsNotExist(err) {
				http.ServeFile(w, r, distDir+"/index.html")
				return
			}
			fs.ServeHTTP(w, r)
		})
	} else {
		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Backend Margarita's Pizzas activo. Compila el frontend para servir la UI."))
		})
	}

	// Iniciar el servidor HTTP
	http.ListenAndServe(":8080", nil)
}

func seedInitialProducts(uc *usecase.OrderUseCase) {
	initialProducts := []domain.Product{
		{ID: "t1", Cat: "Tradicionales", Name: "Jamón", Desc: "Pizza tradicional de jamón.", Emoji: "🍕", Tag: "", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 23000}, {Name: "S", Price: 27000}, {Name: "M", Price: 39000}, {Name: "L", Price: 46000}, {Name: "XL", Price: 60000}}},
		{ID: "t2", Cat: "Tradicionales", Name: "Salami", Desc: "Pizza tradicional de salami.", Emoji: "🍕", Tag: "", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 23000}, {Name: "S", Price: 27000}, {Name: "M", Price: 39000}, {Name: "L", Price: 46000}, {Name: "XL", Price: 65000}}},
		{ID: "t3", Cat: "Tradicionales", Name: "Pepperoni", Desc: "Pizza tradicional de pepperoni.", Emoji: "🍕", Tag: "", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 23000}, {Name: "S", Price: 27000}, {Name: "M", Price: 39000}, {Name: "L", Price: 46000}, {Name: "XL", Price: 65000}}},
		{ID: "t4", Cat: "Tradicionales", Name: "Pollo", Desc: "Pizza tradicional de pollo.", Emoji: "🍕", Tag: "", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 23000}, {Name: "S", Price: 27000}, {Name: "M", Price: 39000}, {Name: "L", Price: 46000}, {Name: "XL", Price: 65000}}},
		{ID: "t5", Cat: "Tradicionales", Name: "Pollo Maíz", Desc: "Pollo y maíz dulce.", Emoji: "🌽", Tag: "", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 23000}, {Name: "S", Price: 27000}, {Name: "M", Price: 39000}, {Name: "L", Price: 46000}, {Name: "XL", Price: 65000}}},
		{ID: "t6", Cat: "Tradicionales", Name: "Hawaiana", Desc: "La clásica con piña.", Emoji: "🍍", Tag: "", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 23000}, {Name: "S", Price: 27000}, {Name: "M", Price: 39000}, {Name: "L", Price: 46000}, {Name: "XL", Price: 65000}}},
		{ID: "t7", Cat: "Tradicionales", Name: "Hawaiana Pollo", Desc: "Hawaiana con pollo.", Emoji: "🍍", Tag: "", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 23000}, {Name: "S", Price: 27000}, {Name: "M", Price: 39000}, {Name: "L", Price: 46000}, {Name: "XL", Price: 65000}}},
		{ID: "t8", Cat: "Tradicionales", Name: "Pollo Champiñones", Desc: "Pollo con champiñones.", Emoji: "🍄", Tag: "", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 23000}, {Name: "S", Price: 27000}, {Name: "M", Price: 39000}, {Name: "L", Price: 46000}, {Name: "XL", Price: 65000}}},
		{ID: "t9", Cat: "Tradicionales", Name: "Pollo Jamón", Desc: "Pollo y jamón.", Emoji: "🍕", Tag: "", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 23000}, {Name: "S", Price: 27000}, {Name: "M", Price: 39000}, {Name: "L", Price: 46000}, {Name: "XL", Price: 65000}}},
		{ID: "t10", Cat: "Tradicionales", Name: "Queso", Desc: "Pizza de puro queso.", Emoji: "🧀", Tag: "", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 19000}, {Name: "S", Price: 21000}, {Name: "M", Price: 30000}, {Name: "L", Price: 40000}, {Name: "XL", Price: 55000}}},
		{ID: "e1", Cat: "Especiales", Name: "4 Carnes", Desc: "Pollo, salami, jamón y tocineta.", Emoji: "🥓", Tag: "", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 28000}, {Name: "S", Price: 36000}, {Name: "M", Price: 45000}, {Name: "L", Price: 60000}, {Name: "XL", Price: 70000}}},
		{ID: "e2", Cat: "Especiales", Name: "Margarita’s", Desc: "Pollo, jamón, salami, cebolla, pimentón y tocineta.", Emoji: "🍕", Tag: "La casa", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 28000}, {Name: "S", Price: 36000}, {Name: "M", Price: 45000}, {Name: "L", Price: 60000}, {Name: "XL", Price: 70000}}},
		{ID: "e3", Cat: "Especiales", Name: "Vegetariana", Desc: "Pimentón, tomate cherry, cebolla, maíz, champiñones y queso.", Emoji: "🫑", Tag: "", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 28000}, {Name: "S", Price: 36000}, {Name: "M", Price: 45000}, {Name: "L", Price: 60000}, {Name: "XL", Price: 70000}}},
		{ID: "e4", Cat: "Especiales", Name: "Napolitana", Desc: "Tomate y albahaca.", Emoji: "🍅", Tag: "", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 28000}, {Name: "S", Price: 36000}, {Name: "M", Price: 45000}, {Name: "L", Price: 60000}, {Name: "XL", Price: 70000}}},
		{ID: "e5", Cat: "Especiales", Name: "Pollo Especial", Desc: "Salami, tocineta, pollo y maíz.", Emoji: "🍗", Tag: "", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 28000}, {Name: "S", Price: 36000}, {Name: "M", Price: 45000}, {Name: "L", Price: 60000}, {Name: "XL", Price: 70000}}},
		{ID: "e6", Cat: "Especiales", Name: "Súper Hawaiana", Desc: "Jamón, piña, tocineta y pollo.", Emoji: "🍍", Tag: "", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 28000}, {Name: "S", Price: 36000}, {Name: "M", Price: 45000}, {Name: "L", Price: 60000}, {Name: "XL", Price: 70000}}},
		{ID: "s1", Cat: "Súper Especiales", Name: "Margarita’s Lovers", Desc: "Pollo, jamón, salami, cebolla caramelizada, pimentón, tocineta, champiñones y extra de queso.", Emoji: "🍕", Tag: "Con borde de queso", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 34000}, {Name: "S", Price: 44000}, {Name: "M", Price: 57000}, {Name: "L", Price: 70000}, {Name: "XL", Price: 85000}}},
		{ID: "s2", Cat: "Súper Especiales", Name: "Gran Salumi", Desc: "Jamón, salami, pepperoni, tocineta, butifarra y extra de queso.", Emoji: "🍕", Tag: "Con borde de queso", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 34000}, {Name: "S", Price: 44000}, {Name: "M", Price: 57000}, {Name: "L", Price: 70000}, {Name: "XL", Price: 85000}}},
		{ID: "s3", Cat: "Súper Especiales", Name: "Bella Dona", Desc: "Champiñones, tomate cherry, cebolla caramelizada, queso parmesano y extra de queso.", Emoji: "🍄", Tag: "Con borde de queso", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 34000}, {Name: "S", Price: 44000}, {Name: "M", Price: 57000}, {Name: "L", Price: 70000}, {Name: "XL", Price: 85000}}},
		{ID: "s4", Cat: "Súper Especiales", Name: "Costeña Imperial", Desc: "Carne molida, pollo grillé, chorizo, butifarra, maíz dulce, papita crocante, salsa de piña y extra de queso.", Emoji: "🍕", Tag: "Con borde de queso", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 34000}, {Name: "S", Price: 44000}, {Name: "M", Price: 57000}, {Name: "L", Price: 70000}, {Name: "XL", Price: 85000}}},
		{ID: "s5", Cat: "Súper Especiales", Name: "Criolla Gourmet", Desc: "Pollo, maíz, salsa de piña, papita crocante, butifarra, chorizo y extra de queso.", Emoji: "🍕", Tag: "Con borde de queso", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 34000}, {Name: "S", Price: 44000}, {Name: "M", Price: 57000}, {Name: "L", Price: 70000}, {Name: "XL", Price: 85000}}},
		{ID: "s6", Cat: "Súper Especiales", Name: "La Mexicana", Desc: "Salami, pimentón, cebolla roja, carne molida, nachos, aceitunas negras, peperoncino y extra de queso.", Emoji: "🌮", Tag: "Con borde de queso", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 34000}, {Name: "S", Price: 44000}, {Name: "M", Price: 57000}, {Name: "L", Price: 70000}, {Name: "XL", Price: 85000}}},
		{ID: "s7", Cat: "Súper Especiales", Name: "Hawaiana Royale", Desc: "Jamón, pollo, piña caramelizada, tocineta crocante y extra de queso.", Emoji: "🍍", Tag: "Con borde de queso", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 34000}, {Name: "S", Price: 44000}, {Name: "M", Price: 57000}, {Name: "L", Price: 70000}, {Name: "XL", Price: 85000}}},
		{ID: "l1", Cat: "Lasañas", Name: "Boloñesa Clásica", Desc: "Carne molida, queso parmesano y queso mozzarella, en salsa roja.", Emoji: "🍝", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Porción", Price: 22000}}},
		{ID: "l2", Cat: "Lasañas", Name: "Pollo al Forno", Desc: "Pollo, queso parmesano y queso mozzarella, en salsa roja o salsa blanca.", Emoji: "🍝", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Porción", Price: 22000}}},
		{ID: "l3", Cat: "Lasañas", Name: "Mixta", Desc: "Carne molida, pollo, queso mozzarella y queso parmesano, en salsa blanca.", Emoji: "🍝", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Porción", Price: 25000}}},
		{ID: "z1", Cat: "Calzones", Name: "Bianco Cremoso", Desc: "Pollo, tocineta, maíz, mozzarella y salsa blanca.", Emoji: "🥟", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Small", Price: 25000}}},
		{ID: "z2", Cat: "Calzones", Name: "Milano Gourmet", Desc: "Jamón, pepperoni, mozzarella y cebolla caramelizada.", Emoji: "🥟", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Small", Price: 25000}}},
		{ID: "z3", Cat: "Calzones", Name: "Rústico de Carne", Desc: "Carne, chorizo, tocineta, cebolla caramelizada y extra de queso.", Emoji: "🥟", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Small", Price: 25000}}},
		{ID: "z4", Cat: "Calzones", Name: "Hawaiano di Lusso", Desc: "Pollo, piña, tocineta y queso.", Emoji: "🥟", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Small", Price: 25000}}},
		{ID: "z5", Cat: "Calzones", Name: "4 Carnes", Desc: "Pollo, salami, tocineta, queso mozzarella y queso parmesano.", Emoji: "🥟", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Small", Price: 25000}}},
		{ID: "b1", Cat: "Bebidas", Name: "Soda Bretaña", Desc: "", Emoji: "🥤", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 4000}}},
		{ID: "b2", Cat: "Bebidas", Name: "Soda Hatsu", Desc: "", Emoji: "🥤", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 5000}}},
		{ID: "b3", Cat: "Bebidas", Name: "Agua", Desc: "", Emoji: "💧", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 2500}}},
		{ID: "b4", Cat: "Bebidas", Name: "Gaseosa", Desc: "", Emoji: "🥤", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "400 ml", Price: 5000}}},
		{ID: "b5", Cat: "Bebidas", Name: "Jugo Hit", Desc: "", Emoji: "🧃", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Litro", Price: 7000}}},
		{ID: "b6", Cat: "Bebidas", Name: "Gaseosa Postobón", Desc: "", Emoji: "🥤", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "400 ml", Price: 4000}, {Name: "Litro", Price: 6000}}},
		{ID: "b7", Cat: "Bebidas", Name: "Coca-Cola", Desc: "", Emoji: "🥤", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Litro", Price: 7000}}},
	}
	_ = uc.SeedInitialProducts(initialProducts)
}
