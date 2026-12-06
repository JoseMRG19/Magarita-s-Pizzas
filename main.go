package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/adapter/db"
	httpadapter "github.com/JoseMRG19/Magarita-s-Pizzas/backend/adapter/http"
	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/usecase"
)

// El frontend compilado queda dentro del ejecutable: no se necesita Node en el PC destino.
//
//go:embed all:frontend/dist
var frontendFiles embed.FS

const defaultPort = "8080"

func main() {
	log.SetFlags(log.LstdFlags)
	log.SetPrefix("[Margarita's POS] ")

	dbPath := os.Getenv("MP_DB_PATH")
	if strings.TrimSpace(dbPath) == "" {
		dbPath = "margaritas.db"
	}

	repo, err := db.NewSQLiteRepository(dbPath)
	if err != nil {
		fatal("no se pudo abrir la base de datos %q: %v", dbPath, err)
	}
	defer repo.Close()

	useCase := usecase.NewOrderUseCase(repo)
	seedInitialCategories(useCase)
	seedInitialProducts(useCase)

	server := httpadapter.NewServer(useCase)
	server.RegisterRoutes()

	dist, err := fs.Sub(frontendFiles, "frontend/dist")
	if err != nil {
		fatal("no se pudo cargar el frontend embebido: %v", err)
	}

	root := http.NewServeMux()
	root.Handle("/api/", server.Handler())
	root.Handle("/", spaHandler(dist))

	addr := ":" + defaultPort
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		fatal("no se pudo escuchar en %s (¿ya hay otra instancia abierta?): %v", addr, err)
	}

	srv := &http.Server{
		Handler:           root,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	url := "http://localhost:" + defaultPort
	fmt.Println("=========================================")
	fmt.Println("  MARGARITA'S PIZZAS POS")
	fmt.Println("=========================================")
	fmt.Printf("  Base de datos: %s\n", absolutePath(dbPath))
	fmt.Printf("  Abre en tu navegador: %s\n", url)
	fmt.Println("  Cierra esta ventana para detener el sistema.")
	fmt.Println("=========================================")

	// Abre la ventana de la aplicación automáticamente (se puede desactivar con MP_NO_BROWSER=1).
	if os.Getenv("MP_NO_BROWSER") != "1" {
		go func() {
			time.Sleep(700 * time.Millisecond)
			openAppWindow(url)
		}()
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(listener)
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			fatal("el servidor se detuvo con error: %v", err)
		}
	case <-stop:
		log.Println("cerrando servidor...")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}
}

func fatal(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	log.Println(message)
	// Si se ejecuta con doble clic, la consola se cierra de inmediato:
	// esperamos unos segundos para que el usuario alcance a leer el error.
	if os.Getenv("MP_NO_BROWSER") != "1" && runtime.GOOS == "windows" {
		fmt.Println("\nPresiona Enter para cerrar...")
		_, _ = fmt.Scanln()
	}
	os.Exit(1)
}

func absolutePath(p string) string {
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}

// spaHandler sirve los archivos embebidos y devuelve index.html para rutas del frontend.
func spaHandler(fsys fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(fsys))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		requestPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if requestPath == "" || requestPath == "." {
			requestPath = "index.html"
		}
		if _, err := fs.Stat(fsys, requestPath); err != nil {
			clone := r.Clone(r.Context())
			clone.URL.Path = "/"
			fileServer.ServeHTTP(w, clone)
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}

// openAppWindow lanza Edge/Chrome en modo aplicación (sin pestañas ni barra de
// direcciones). Si no encuentra ninguno, abre el navegador por defecto.
func openAppWindow(url string) {
	args := []string{"--app=" + url, "--start-maximized", "--no-first-run"}

	if startBrowser(executableCandidates(), args) {
		return
	}
	openDefaultBrowser(url)
}

func executableCandidates() []string {
	var candidates []string
	if runtime.GOOS == "windows" {
		localAppData := os.Getenv("LOCALAPPDATA")
		programFiles := os.Getenv("ProgramFiles")
		programFilesX86 := os.Getenv("ProgramFiles(x86)")
		candidates = []string{
			filepath.Join(programFilesX86, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(programFiles, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(localAppData, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(programFiles, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(programFilesX86, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(localAppData, "Google", "Chrome", "Application", "chrome.exe"),
		}
	}
	candidates = append(candidates, "msedge", "chrome", "chromium", "google-chrome")
	return candidates
}

func startBrowser(candidates []string, args []string) bool {
	for _, candidate := range candidates {
		path := candidate
		if !filepath.IsAbs(path) {
			if found, err := exec.LookPath(candidate); err == nil {
				path = found
			} else {
				continue
			}
		} else if _, err := os.Stat(path); err != nil {
			continue
		}
		cmd := exec.Command(path, args...)
		if err := cmd.Start(); err == nil {
			return true
		}
	}
	return false
}

func openDefaultBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

func seedInitialCategories(uc *usecase.OrderUseCase) {
	_ = uc.SeedCategories([]string{
		"Tradicionales",
		"Especiales",
		"Súper Especiales",
		"Lasañas",
		"Calzones",
		"Bebidas",
		"Asados",
		"Perros",
		"Hamburguesas",
		"Sodas",
	})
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
		{ID: "e2", Cat: "Especiales", Name: "Margarita’s", Desc: "Pollo, jamón, salami, cebolla, pimentón y tocineta.", Emoji: "🍕", Tag: "", Borde: 1, Active: true, Sizes: []domain.ProductSize{{Name: "P", Price: 28000}, {Name: "S", Price: 36000}, {Name: "M", Price: 45000}, {Name: "L", Price: 60000}, {Name: "XL", Price: 70000}}},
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
		{ID: "b1", Cat: "Bebidas", Name: "Soda Bretaña", Desc: "", Emoji: "🥤", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 5000}}},
		{ID: "b2", Cat: "Bebidas", Name: "Soda Hatsu", Desc: "", Emoji: "🥤", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 5000}}},
		{ID: "b3", Cat: "Bebidas", Name: "Agua", Desc: "", Emoji: "💧", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 2500}}},
		{ID: "b4", Cat: "Bebidas", Name: "Gaseosa", Desc: "", Emoji: "🥤", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "400 ml", Price: 5000}}},
		{ID: "b5", Cat: "Bebidas", Name: "Jugo Hit", Desc: "", Emoji: "🧃", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Litro", Price: 7000}}},
		{ID: "b6", Cat: "Bebidas", Name: "Gaseosa Postobón", Desc: "", Emoji: "🥤", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "400 ml", Price: 4000}, {Name: "Litro", Price: 6000}}},
		{ID: "b7", Cat: "Bebidas", Name: "Coca-Cola", Desc: "", Emoji: "🥤", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Litro", Price: 7000}}},
		{ID: "b8", Cat: "Bebidas", Name: "Coca-Cola 1.5 L", Desc: "", Emoji: "🥤", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Litro y medio", Price: 8000}}},
		{ID: "a1", Cat: "Asados", Name: "Carne Churrasco 300 gr", Desc: "Carne churrasco a la parrilla, 300 gr.", Emoji: "🥩", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Porción", Price: 35000}}},
		{ID: "a2", Cat: "Asados", Name: "Punta Gorda 300 gr", Desc: "Punta gorda a la parrilla, 300 gr.", Emoji: "🥩", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Porción", Price: 45000}}},
		{ID: "a3", Cat: "Asados", Name: "Pechuga 300 gr", Desc: "Pechuga de pollo a la parrilla, 300 gr.", Emoji: "🍗", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Porción", Price: 26000}}},
		{ID: "a4", Cat: "Asados", Name: "Mixto 300 gr", Desc: "Carne y pollo a la parrilla, 300 gr.", Emoji: "🍖", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Porción", Price: 40000}}},
		{ID: "pr1", Cat: "Perros", Name: "Perro Americano", Desc: "Salchicha americana, tocineta, papita chongo, salsa de la casa y queso mozzarella.", Emoji: "🌭", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 13000}}},
		{ID: "pr2", Cat: "Perros", Name: "Perro Suizo", Desc: "Salchicha suiza, queso mozzarella, papita chongo y salsa de la casa.", Emoji: "🌭", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 18000}}},
		{ID: "pr3", Cat: "Perros", Name: "Perro Pollo Especial", Desc: "Pollo, salchicha americana, maíz, queso mozzarella, queso costeño, salsa de la casa y papita chongo.", Emoji: "🌭", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 21000}}},
		{ID: "pr4", Cat: "Perros", Name: "Perro 4 Carnes", Desc: "Salchicha suiza, pollo, ranchera, jamón, queso mozzarella y salsa de la casa.", Emoji: "🌭", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 22000}}},
		{ID: "pr5", Cat: "Perros", Name: "Perro Súper Especial Margarita's", Desc: "Pollo, carne, butifarra, chorizo, tocineta y queso mozzarella.", Emoji: "🌭", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 25000}}},
		{ID: "h1", Cat: "Hamburguesas", Name: "Hamburguesa Clásica", Desc: "Carne, tocineta, tomate, papita chongo y salsas de la casa.", Emoji: "🍔", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 20000}}},
		{ID: "h2", Cat: "Hamburguesas", Name: "Hamburguesa de Pollo Especial", Desc: "Pechuga, chorizo, papita chongo, queso mozzarella y salsa de la casa.", Emoji: "🍔", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 22000}}},
		{ID: "h3", Cat: "Hamburguesas", Name: "Hamburguesa Margarita's", Desc: "Carne, mermelada de tocineta y cebolla caramelizada, queso mozzarella, salsa de la casa y pepinillos.", Emoji: "🍔", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 25000}}},
		{ID: "h4", Cat: "Hamburguesas", Name: "Hamburguesa Súper Especial", Desc: "Carne, pechuga, queso mozzarella, dip de queso crema con pimentón y tocineta.", Emoji: "🍔", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 27000}}},
		{ID: "sd1", Cat: "Sodas", Name: "Soda Frutos Rojos", Desc: "Soda artesanal de frutos rojos.", Emoji: "🍹", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 9000}}},
		{ID: "sd2", Cat: "Sodas", Name: "Soda Mango Biche", Desc: "Soda artesanal de mango biche.", Emoji: "🍹", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 9000}}},
		{ID: "sd3", Cat: "Sodas", Name: "Soda Maracuyá", Desc: "Soda artesanal de maracuyá.", Emoji: "🍹", Tag: "", Borde: 0, Active: true, Sizes: []domain.ProductSize{{Name: "Unidad", Price: 9000}}},
	}
	_ = uc.SeedInitialProducts(initialProducts)
}
