package main

import (
	"log"
	"net/http"
	"os"

	dbadapter "github.com/JoseMRG19/Magarita-s-Pizzas/backend/adapter/db"
	httpadapter "github.com/JoseMRG19/Magarita-s-Pizzas/backend/adapter/http"
	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/usecase"
)

func main() {
	// 1. Inicializar Repositorio SQLite
	dbRepo, err := dbadapter.NewSQLiteRepository("margaritas.db")
	if err != nil {
		log.Fatalf("Error al conectar con la base de datos: %v", err)
	}

	// 2. Inicializar Casos de Uso
	uc := usecase.NewOrderUseCase(dbRepo)

	// 3. Poblar datos iniciales
	if err := uc.SeedUsers(); err != nil {
		log.Printf("Advertencia al sembrar usuarios: %v", err)
	}
	seedInitialProducts(uc)

	// 4. Configurar Servidor HTTP (Adaptador HTTP)
	server := httpadapter.NewServer(uc)
	server.RegisterRoutes()

	// 5. Servir Frontend estático (si existe la carpeta dist/)
	distDir := "./frontend/dist"
	if _, err := os.Stat(distDir); err == nil {
		http.Handle("/", http.FileServer(http.Dir(distDir)))
	} else {
		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Backend Arquitectura Hexagonal Activo - Margarita's Pizzas POS Local"))
		})
	}

	port := ":8080"
	log.Printf("Servidor local corriendo en http://localhost%s (Hexagonal Architecture)", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}

func seedInitialProducts(uc *usecase.OrderUseCase) {
	initialProducts := []domain.Product{
		{ID: "t1", Cat: "Tradicionales", Name: "Jamón", Desc: "Pizza tradicional de jamón.", Emoji: "🍕", Tag: "", Borde: 1, Sizes: []domain.ProductSize{{"P", 23000}, {"S", 27000}, {"M", 39000}, {"L", 46000}, {"XL", 60000}}},
		{ID: "t3", Cat: "Tradicionales", Name: "Pepperoni", Desc: "Pizza tradicional de pepperoni.", Emoji: "🍕", Tag: "", Borde: 1, Sizes: []domain.ProductSize{{"P", 23000}, {"S", 27000}, {"M", 39000}, {"L", 46000}, {"XL", 65000}}},
		{ID: "t5", Cat: "Tradicionales", Name: "Pollo Maíz", Desc: "Pollo y maíz dulce.", Emoji: "🌽", Tag: "", Borde: 1, Sizes: []domain.ProductSize{{"P", 23000}, {"S", 27000}, {"M", 39000}, {"L", 46000}, {"XL", 65000}}},
		{ID: "t6", Cat: "Tradicionales", Name: "Hawaiana", Desc: "La clásica con piña.", Emoji: "🍍", Tag: "", Borde: 1, Sizes: []domain.ProductSize{{"P", 23000}, {"S", 27000}, {"M", 39000}, {"L", 46000}, {"XL", 65000}}},
		{ID: "e1", Cat: "Especiales", Name: "4 Carnes", Desc: "Pollo, salami, jamón y tocineta.", Emoji: "🥓", Tag: "", Borde: 1, Sizes: []domain.ProductSize{{"P", 28000}, {"S", 36000}, {"M", 45000}, {"L", 60000}, {"XL", 70000}}},
		{ID: "e2", Cat: "Especiales", Name: "Margarita’s", Desc: "Pollo, jamón, salami, cebolla, pimentón y tocineta.", Emoji: "⭐", Tag: "La casa", Borde: 1, Sizes: []domain.ProductSize{{"P", 28000}, {"S", 36000}, {"M", 45000}, {"L", 60000}, {"XL", 70000}}},
		{ID: "s1", Cat: "Súper Especiales", Name: "Margarita’s Lovers", Desc: "Extra de queso y borde incluido.", Emoji: "🔥", Tag: "Borde incluido", Borde: 0, Sizes: []domain.ProductSize{{"P", 34000}, {"S", 44000}, {"M", 57000}, {"L", 70000}, {"XL", 85000}}},
		{ID: "s4", Cat: "Súper Especiales", Name: "Costeña Imperial", Desc: "Carne, pollo, chorizo, butifarra, maíz, papita.", Emoji: "🔥", Tag: "Borde incluido", Borde: 0, Sizes: []domain.ProductSize{{"P", 34000}, {"S", 44000}, {"M", 57000}, {"L", 70000}, {"XL", 85000}}},
		{ID: "l1", Cat: "Lasañas", Name: "Boloñesa Clásica", Desc: "Carne molida, parmesano y mozzarella.", Emoji: "🍝", Tag: "", Borde: 0, Sizes: []domain.ProductSize{{"Porción", 22000}}},
		{ID: "l3", Cat: "Lasañas", Name: "Lasaña Mixta", Desc: "Carne molida, pollo, salsa blanca.", Emoji: "🍝", Tag: "", Borde: 0, Sizes: []domain.ProductSize{{"Porción", 25000}}},
		{ID: "z1", Cat: "Calzones", Name: "Bianco Cremoso", Desc: "Pollo, tocineta, maíz, salsa blanca.", Emoji: "🥟", Tag: "", Borde: 0, Sizes: []domain.ProductSize{{"Small", 25000}}},
		{ID: "b6", Cat: "Bebidas", Name: "Gaseosa Postobón", Desc: "", Emoji: "🥤", Tag: "", Borde: 0, Sizes: []domain.ProductSize{{"400 ml", 4000}, {"Litro", 6000}}},
    {ID: "b7", Cat: "Bebidas", Name: "Coca-Cola", Desc: "", Emoji: "🥤", Tag: "", Borde: 0, Sizes: []domain.ProductSize{{"Litro", 7000}}},
	}
	uc.SeedInitialProducts(initialProducts)
}
