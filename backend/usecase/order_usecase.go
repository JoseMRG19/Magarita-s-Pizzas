package usecase

import "github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"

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

func (uc *OrderUseCase) SeedUsers() error {
	return uc.repo.SeedUsers()
}

func (uc *OrderUseCase) Authenticate(username, password string) (domain.User, error) {
	return uc.repo.Authenticate(username, password)
}

func (uc *OrderUseCase) GetOrders() ([]domain.Order, error) {
	return uc.repo.GetOrders()
}

func (uc *OrderUseCase) CreateOrder(order domain.Order) (domain.Order, error) {
	return uc.repo.CreateOrder(order)
}

func (uc *OrderUseCase) UpdateStatus(id int, status string) error {
	return uc.repo.UpdateOrderStatus(id, status)
}

func (uc *OrderUseCase) GetAuditLogs() ([]domain.AuditLog, error) {
	return uc.repo.GetAuditLogs()
}

func (uc *OrderUseCase) GetDailySummary() (domain.DailySummary, error) {
	orders, err := uc.repo.GetOrders()
	if err != nil {
		return domain.DailySummary{}, err
	}

	summary := domain.DailySummary{
		ByPayment: map[string]float64{},
	}
	for _, o := range orders {
		summary.TotalOrders++
		summary.TotalSales += o.Total
		if o.Pay != "" {
			summary.ByPayment[o.Pay] += o.Total
		}
	}
	return summary, nil
}

func (uc *OrderUseCase) RegistrarVenta(userID int, total float64, items []domain.OrderItem) error {
	_, err := uc.repo.RegistrarVenta(userID, total, items)
	return err
}

func (uc *OrderUseCase) ListarVentasConDetalle() ([]map[string]interface{}, error) {
	return uc.repo.ListarVentasConDetalle()
}