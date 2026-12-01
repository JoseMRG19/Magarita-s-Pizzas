package usecase

import (
	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
)

type OrderUseCase struct {
	repo domain.Repository
}

func NewOrderUseCase(r domain.Repository) *OrderUseCase {
	return &OrderUseCase{repo: r}
}

func (uc *OrderUseCase) GetProducts() ([]domain.Product, error) {
	return uc.repo.GetProducts()
}

func (uc *OrderUseCase) SeedInitialProducts(products []domain.Product) error {
	return uc.repo.SeedProducts(products)
}

func (uc *OrderUseCase) GetOrders() ([]domain.Order, error) {
	return uc.repo.GetOrders()
}

func (uc *OrderUseCase) CreateOrder(order domain.Order) (domain.Order, error) {
	return uc.repo.CreateOrder(order)
}

func (uc *OrderUseCase) UpdateOrder(order domain.Order) (domain.Order, error) {
	return uc.repo.UpdateOrder(order)
}

func (uc *OrderUseCase) DeleteOrder(id int) error {
	return uc.repo.DeleteOrder(id)
}

func (uc *OrderUseCase) UpdateStatus(id int, status string) error {
	return uc.repo.UpdateOrderStatus(id, status)
}

// --- MÉTODOS DE PRODUCTOS ---

func (uc *OrderUseCase) CrearProducto(producto domain.Product) error {
	return uc.repo.CreateProduct(producto)
}

func (uc *OrderUseCase) EditarProducto(id string, nombre string, active bool) error {
	return uc.repo.UpdateProductPrice(id, nombre, active)
}

func (uc *OrderUseCase) DesactivarProducto(id string) error {
	return uc.repo.DesactivarProducto(id)
}

// --- MÉTODOS DE VENTAS Y USUARIOS ---

func (uc *OrderUseCase) RegistrarVenta(userID int, total float64, items []domain.OrderItem) (int, error) {
	return uc.repo.RegistrarVenta(userID, total, items)
}

func (uc *OrderUseCase) ListarVentasConDetalle() ([]map[string]interface{}, error) {
	return uc.repo.ListarVentasConDetalle()
}

func (uc *OrderUseCase) Authenticate(username, password string) (domain.User, error) {
	return uc.repo.Authenticate(username, password)
}

func (uc *OrderUseCase) SeedUsers() error {
	return uc.repo.SeedUsers()
}

func (uc *OrderUseCase) HasUsers() (bool, error) {
	return uc.repo.HasUsers()
}

func (uc *OrderUseCase) CreateUser(username, password, role string) (domain.User, error) {
	return uc.repo.CreateUser(username, password, role)
}

// --- MÉTODOS DE AUDITORÍA ---

func (uc *OrderUseCase) LogAudit(userId int, action, details string) error {
	return uc.repo.LogAudit(userId, action, details)
}

func (uc *OrderUseCase) GetAuditLogs() ([]domain.AuditLog, error) {
	return uc.repo.GetAuditLogs()
}