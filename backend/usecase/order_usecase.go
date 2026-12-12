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

// --- PRODUCTOS ---

func (uc *OrderUseCase) GetProducts() ([]domain.Product, error) {
	return uc.repo.GetProducts()
}

func (uc *OrderUseCase) SeedInitialProducts(products []domain.Product) error {
	return uc.repo.SeedProducts(products)
}

func (uc *OrderUseCase) CrearProducto(producto domain.Product) error {
	return uc.repo.CreateProduct(producto)
}

func (uc *OrderUseCase) EditarProducto(producto domain.Product) error {
	return uc.repo.UpdateProduct(producto)
}

func (uc *OrderUseCase) DesactivarProducto(id string) error {
	return uc.repo.DesactivarProducto(id)
}

// --- CATEGORÍAS ---

func (uc *OrderUseCase) GetCategories() ([]domain.Category, error) {
	return uc.repo.GetCategories()
}

func (uc *OrderUseCase) CreateCategory(name string) (domain.Category, error) {
	return uc.repo.CreateCategory(name)
}

func (uc *OrderUseCase) DeleteCategory(id int) error {
	return uc.repo.DeleteCategory(id)
}

func (uc *OrderUseCase) SeedCategories(names []string) error {
	return uc.repo.SeedCategories(names)
}

// --- PEDIDOS ---

func (uc *OrderUseCase) GetOrders() ([]domain.Order, error) {
	return uc.repo.GetOrders()
}

func (uc *OrderUseCase) GetOrdersByOperationalDay(date string) ([]domain.Order, error) {
	return uc.repo.GetOrdersByOperationalDay(date)
}

func (uc *OrderUseCase) GetOrderByID(id int) (domain.Order, error) {
	return uc.repo.GetOrderByID(id)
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

func (uc *OrderUseCase) GetDailySummary(date string) (domain.DailySummary, error) {
	return uc.repo.GetDailySummary(date)
}

// --- VENTAS ---

func (uc *OrderUseCase) ListarVentasConDetalle(limit int, date string) ([]map[string]interface{}, error) {
	return uc.repo.ListarVentasConDetalle(limit, date)
}

// --- USUARIOS ---

func (uc *OrderUseCase) Authenticate(username, password string) (domain.User, error) {
	return uc.repo.Authenticate(username, password)
}

func (uc *OrderUseCase) HasUsers() (bool, error) {
	return uc.repo.HasUsers()
}

func (uc *OrderUseCase) CreateUser(username, password, role string) (domain.User, error) {
	return uc.repo.CreateUser(username, password, role)
}

// --- AUDITORÍA ---

func (uc *OrderUseCase) LogAudit(userID int, action, details string) error {
	return uc.repo.LogAudit(userID, action, details)
}

func (uc *OrderUseCase) GetAuditLogs(limit int, date string) ([]domain.AuditLog, error) {
	return uc.repo.GetAuditLogs(limit, date)
}

// --- CAJA / BALANCE ---

func (uc *OrderUseCase) GetCashSession(date string) (domain.CashSession, error) {
	return uc.repo.GetCashSession(date)
}

func (uc *OrderUseCase) SaveCashSession(session domain.CashSession) (domain.CashSession, error) {
	return uc.repo.SaveCashSession(session)
}

func (uc *OrderUseCase) GetCashMovements(date string) ([]domain.CashMovement, error) {
	return uc.repo.GetCashMovements(date)
}

func (uc *OrderUseCase) CreateCashMovement(movement domain.CashMovement) (domain.CashMovement, error) {
	return uc.repo.CreateCashMovement(movement)
}

func (uc *OrderUseCase) DeleteCashMovement(id int) error {
	return uc.repo.DeleteCashMovement(id)
}

func (uc *OrderUseCase) GetCashDay(date string) (domain.CashDay, error) {
	return uc.repo.GetCashDay(date)
}

// --- CONFIGURACIÓN ---

func (uc *OrderUseCase) GetSetting(key string) (string, error) {
	return uc.repo.GetSetting(key)
}

func (uc *OrderUseCase) SetSetting(key, value string) error {
	return uc.repo.SetSetting(key, value)
}
