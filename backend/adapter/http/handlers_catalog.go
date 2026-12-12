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

func (s *Server) handleProducts(w http.ResponseWriter, r *http.Request, _ domain.User) {
	products, err := s.useCase.GetProducts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, products)
}

func isPizzaCategory(cat string) bool {
	switch strings.TrimSpace(cat) {
	case "Tradicionales", "Especiales", "Súper Especiales":
		return true
	default:
		return false
	}
}

func validateProduct(p domain.Product) error {
	if strings.TrimSpace(p.ID) == "" {
		return errors.New("id de producto requerido")
	}
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("nombre de producto requerido")
	}
	if strings.TrimSpace(p.Cat) == "" {
		return errors.New("categoría de producto requerida")
	}
	if p.Borde != 0 && !isPizzaCategory(p.Cat) {
		return errors.New("solo las pizzas pueden tener borde de queso")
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

func (s *Server) findProductByID(id string) (*domain.Product, error) {
	products, err := s.useCase.GetProducts()
	if err != nil {
		return nil, err
	}
	for i := range products {
		if products[i].ID == id {
			p := products[i]
			return &p, nil
		}
	}
	return nil, nil
}

func (s *Server) categoryExists(name string) (bool, error) {
	cats, err := s.useCase.GetCategories()
	if err != nil {
		return false, err
	}
	if len(cats) == 0 {
		return true, nil
	}
	for _, c := range cats {
		if strings.EqualFold(strings.TrimSpace(c.Name), strings.TrimSpace(name)) {
			return true, nil
		}
	}
	return false, nil
}

func (s *Server) handleCreateProduct(w http.ResponseWriter, r *http.Request, admin domain.User) {
	var product domain.Product
	if !decodeJSON(w, r, &product) {
		return
	}
	// Los productos nuevos se crean activos por defecto.
	product.Active = true
	product.ID = strings.TrimSpace(product.ID)
	product.Name = strings.TrimSpace(product.Name)
	product.Cat = strings.TrimSpace(product.Cat)
	product.Desc = strings.TrimSpace(product.Desc)
	product.Emoji = strings.TrimSpace(product.Emoji)
	product.Tag = strings.TrimSpace(product.Tag)
	if product.Borde != 0 {
		product.Borde = 1
	}
	if !isPizzaCategory(product.Cat) {
		product.Borde = 0
	}
	if err := validateProduct(product); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ok, err := s.categoryExists(product.Cat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !ok {
		http.Error(w, "la categoría no existe; créala primero desde Categorías", http.StatusBadRequest)
		return
	}
	if err := s.useCase.CrearProducto(product); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			http.Error(w, "ya existe un producto con ese id", http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.audit(admin.ID, "product.create", fmt.Sprintf("Se creó el producto %s (categoría: %s)", product.Name, product.Cat))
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
	product.Name = strings.TrimSpace(product.Name)
	product.Cat = strings.TrimSpace(product.Cat)
	product.Desc = strings.TrimSpace(product.Desc)
	product.Emoji = strings.TrimSpace(product.Emoji)
	product.Tag = strings.TrimSpace(product.Tag)

	// Conserva campos críticos no enviados para evitar borrados accidentales.
	existing, err := s.findProductByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if existing == nil {
		http.Error(w, "producto no encontrado", http.StatusNotFound)
		return
	}
	if product.Cat == "" {
		product.Cat = existing.Cat
	}
	// Si no se envían tamaños, conserva los existentes.
	if len(product.Sizes) == 0 {
		product.Sizes = existing.Sizes
	}
	if product.Emoji == "" {
		product.Emoji = existing.Emoji
	}
	// Normaliza borde: solo pizzas pueden tener borde de queso.
	if product.Borde != 0 {
		product.Borde = 1
	}
	if !isPizzaCategory(product.Cat) {
		product.Borde = 0
	}

	if err := validateProduct(product); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ok, err := s.categoryExists(product.Cat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !ok {
		http.Error(w, "la categoría no existe; créala primero desde Categorías", http.StatusBadRequest)
		return
	}
	if err := s.useCase.EditarProducto(product); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "producto no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.audit(admin.ID, "product.update", fmt.Sprintf("Se actualizó el producto %s (categoría: %s)", product.Name, product.Cat))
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
	s.audit(admin.ID, "product.deactivate", fmt.Sprintf("Se desactivó el producto con código %s", id))
	writeJSON(w, http.StatusOK, map[string]bool{"success": true})
}

// --- Categorías ---

func (s *Server) handleCategories(w http.ResponseWriter, r *http.Request, _ domain.User) {
	categories, err := s.useCase.GetCategories()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, categories)
}

func (s *Server) handleCreateCategory(w http.ResponseWriter, r *http.Request, admin domain.User) {
	var body struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		http.Error(w, "nombre de categoría requerido", http.StatusBadRequest)
		return
	}
	if len([]rune(name)) > 40 {
		http.Error(w, "el nombre de la categoría es demasiado largo", http.StatusBadRequest)
		return
	}
	category, err := s.useCase.CreateCategory(name)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			http.Error(w, "la categoría ya existe", http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.audit(admin.ID, "category.create", fmt.Sprintf("Se creó la categoría %s", category.Name))
	writeJSON(w, http.StatusCreated, category)
}

func (s *Server) handleDeleteCategory(w http.ResponseWriter, r *http.Request, admin domain.User) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}
	if err := s.useCase.DeleteCategory(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "categoría no encontrada", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.audit(admin.ID, "category.delete", fmt.Sprintf("Se eliminó la categoría #%d", id))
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
		items[i].ProductID = strings.TrimSpace(items[i].ProductID)
		items[i].Name = strings.TrimSpace(items[i].Name)
		items[i].Size = strings.TrimSpace(items[i].Size)
		if items[i].Name == "" {
			return 0, errors.New("cada producto del pedido debe tener nombre")
		}
		if items[i].Size == "" {
			return 0, errors.New("cada producto del pedido debe tener tamaño")
		}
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

func operationalDay(date time.Time) string {
	// Día operativo: inicia a las 12:00 pm.
	if date.Hour() < 12 {
		date = date.AddDate(0, 0, -1)
	}
	return date.Format("2006-01-02")
}

func operationalDayFromCreatedAt(createdAt string) string {
	t, err := time.Parse("2006-01-02 15:04:05", strings.TrimSpace(createdAt))
	if err != nil {
		if len(createdAt) >= 10 {
			return createdAt[:10]
		}
		return ""
	}
	return operationalDay(t)
}

func orderOperationalDayExpr() string {
	return `CASE WHEN substr(COALESCE(created_at,''),12,8) >= '12:00:00'
		THEN substr(COALESCE(created_at,''),1,10)
		ELSE date(substr(COALESCE(created_at,''),1,10), '-1 day') END`
}
