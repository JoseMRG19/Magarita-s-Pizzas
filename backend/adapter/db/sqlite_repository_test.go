package db

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
)

func newTestRepo(t *testing.T) *SQLiteRepository {
	t.Helper()
	repo, err := NewSQLiteRepository(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("NewSQLiteRepository: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	return repo
}

func sampleProduct() domain.Product {
	return domain.Product{
		ID:     "t1",
		Cat:    "Tradicionales",
		Name:   "Jamón",
		Desc:   "Pizza de jamón",
		Emoji:  "🍕",
		Borde:  1,
		Active: true,
		Sizes: []domain.ProductSize{
			{Name: "P", Price: 23000},
			{Name: "M", Price: 39000},
		},
	}
}

func TestProductsSeedAndUpdate(t *testing.T) {
	repo := newTestRepo(t)

	if err := repo.SeedProducts([]domain.Product{sampleProduct()}); err != nil {
		t.Fatalf("SeedProducts: %v", err)
	}
	// Sembrar de nuevo no debe duplicar ni sobrescribir.
	if err := repo.SeedProducts([]domain.Product{sampleProduct()}); err != nil {
		t.Fatalf("SeedProducts (segunda vez): %v", err)
	}

	products, err := repo.GetProducts()
	if err != nil {
		t.Fatalf("GetProducts: %v", err)
	}
	if len(products) != 1 {
		t.Fatalf("productos = %d, esperaba 1", len(products))
	}

	updated := products[0]
	updated.Name = "Jamón Especial"
	updated.Active = false
	updated.Sizes = []domain.ProductSize{{Name: "P", Price: 25000}, {Name: "M", Price: 41000}}
	if err := repo.UpdateProduct(updated); err != nil {
		t.Fatalf("UpdateProduct: %v", err)
	}

	products, err = repo.GetProducts()
	if err != nil {
		t.Fatalf("GetProducts: %v", err)
	}
	if products[0].Name != "Jamón Especial" || products[0].Active {
		t.Fatalf("producto no actualizado: %+v", products[0])
	}
	if products[0].Sizes[1].Price != 41000 {
		t.Fatalf("precio no actualizado: %+v", products[0].Sizes)
	}

	if err := repo.DesactivarProducto("t1"); err != nil {
		t.Fatalf("DesactivarProducto: %v", err)
	}
	if err := repo.DesactivarProducto("no-existe"); err == nil {
		t.Fatal("esperaba error al desactivar producto inexistente")
	}
}

func TestOrderLifecycleAndSummary(t *testing.T) {
	repo := newTestRepo(t)

	order := domain.Order{
		UserID:   1,
		Time:     "12:30",
		Source:   "Caja",
		Delivery: "Domicilio",
		Client:   "Cliente Test",
		Addr:     "Calle 1",
		Pay:      "Efectivo",
		Status:   domain.StatusPending,
		Total:    51000,
		Items: []domain.OrderItem{
			{ProductID: "t1", Name: "Jamón", Size: "P", Qty: 2, Total: 46000},
			{ProductID: "b1", Name: "Soda", Size: "Unidad", Qty: 1, Total: 5000},
		},
	}
	created, err := repo.CreateOrder(order)
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if created.ID == 0 || created.CreatedAt == "" {
		t.Fatalf("pedido creado incompleto: %+v", created)
	}

	orders, err := repo.GetOrders()
	if err != nil {
		t.Fatalf("GetOrders: %v", err)
	}
	if len(orders) != 1 || len(orders[0].Items) != 2 {
		t.Fatalf("pedidos/items inesperados: %+v", orders)
	}
	if orders[0].Items[0].ID == 0 {
		t.Fatal("los items deben tener id")
	}

	byID, err := repo.GetOrderByID(created.ID)
	if err != nil {
		t.Fatalf("GetOrderByID: %v", err)
	}
	if byID.Client != "Cliente Test" || len(byID.Items) != 2 {
		t.Fatalf("GetOrderByID inesperado: %+v", byID)
	}

	now := time.Now()
	if now.Hour() < 12 {
		now = now.AddDate(0, 0, -1)
	}
	today := now.Format("2006-01-02")
	summary, err := repo.GetDailySummary(today)
	if err != nil {
		t.Fatalf("GetDailySummary: %v", err)
	}
	if summary.TotalOrders != 1 || summary.TotalSales != 51000 {
		t.Fatalf("resumen inesperado: %+v", summary)
	}
	if summary.ByPayment["Efectivo"] != 51000 {
		t.Fatalf("pago inesperado: %+v", summary.ByPayment)
	}

	if err := repo.UpdateOrderStatus(created.ID, domain.StatusReady); err != nil {
		t.Fatalf("UpdateOrderStatus: %v", err)
	}
	byID, err = repo.GetOrderByID(created.ID)
	if err != nil {
		t.Fatalf("GetOrderByID: %v", err)
	}
	if byID.Status != domain.StatusReady {
		t.Fatalf("estado = %q, esperaba %q", byID.Status, domain.StatusReady)
	}

	order.ID = created.ID
	order.Status = domain.StatusDelivered
	order.Items = []domain.OrderItem{{ProductID: "t1", Name: "Jamón", Size: "M", Qty: 1, Total: 41000}}
	order.Total = 41000
	updated, err := repo.UpdateOrder(order)
	if err != nil {
		t.Fatalf("UpdateOrder: %v", err)
	}
	if updated.Total != 41000 || len(updated.Items) != 1 {
		t.Fatalf("pedido no actualizado: %+v", updated)
	}

	if err := repo.DeleteOrder(created.ID); err != nil {
		t.Fatalf("DeleteOrder: %v", err)
	}
	if _, err := repo.GetOrderByID(created.ID); err == nil {
		t.Fatal("el pedido no debería existir tras eliminarlo")
	}
}

func TestVentasDerivedFromOrders(t *testing.T) {
	repo := newTestRepo(t)

	if _, err := repo.CreateOrder(domain.Order{
		Time:     "13:00",
		Source:   "Caja",
		Delivery: "Mesa",
		Client:   "Mesa 2",
		Pay:      "Tarjeta",
		Status:   domain.StatusPending,
		Total:    39000,
		Items: []domain.OrderItem{
			{ProductID: "t1", Name: "Jamón", Size: "M", Qty: 1, Total: 39000},
		},
	}); err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}

	ventas, err := repo.ListarVentasConDetalle(100, "")
	if err != nil {
		t.Fatalf("ListarVentasConDetalle: %v", err)
	}
	if len(ventas) != 1 {
		t.Fatalf("ventas = %d, esperaba 1", len(ventas))
	}
	items, ok := ventas[0]["items"].([]interface{})
	if !ok || len(items) != 1 {
		t.Fatalf("items inesperados: %+v", ventas[0]["items"])
	}
	item := items[0].(map[string]interface{})
	if item["nombre"] != "Jamón" || item["producto_id"] != "t1" {
		t.Fatalf("item inesperado: %+v", item)
	}
}

func TestUsers(t *testing.T) {
	repo := newTestRepo(t)

	has, err := repo.HasUsers()
	if err != nil {
		t.Fatalf("HasUsers: %v", err)
	}
	if has {
		t.Fatal("la base nueva no debería tener usuarios")
	}

	user, err := repo.CreateUser("admin", "clave123", "admin")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if user.ID == 0 || user.Role != "admin" {
		t.Fatalf("usuario inesperado: %+v", user)
	}

	authenticated, err := repo.Authenticate("admin", "clave123")
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if authenticated.Username != "admin" {
		t.Fatalf("usuario autenticado inesperado: %+v", authenticated)
	}

	if _, err := repo.Authenticate("admin", "incorrecta"); err == nil {
		t.Fatal("esperaba error con contraseña incorrecta")
	}
}
