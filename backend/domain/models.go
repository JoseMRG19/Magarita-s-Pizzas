package domain

type ProductSize struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type Product struct {
	ID        string        `json:"id"`
	Cat       string        `json:"cat"`
	Name      string        `json:"name"`
	Desc      string        `json:"desc"`
	Emoji     string        `json:"emoji"`
	Tag       string        `json:"tag"`
	Borde     int           `json:"borde"`
	Active    bool          `json:"active"`
	Sizes     []ProductSize `json:"sizes"`
}

type OrderItem struct {
	ID        int     `json:"id,omitempty"`
	OrderID   int     `json:"order_id,omitempty"`
	ProductID string  `json:"product_id"`
	Name      string  `json:"name"`
	Size      string  `json:"size"`
	Borde     bool    `json:"borde"`
	Qty       int     `json:"qty"`
	Total     float64 `json:"total"`
}

type Order struct {
	ID        int         `json:"id"`
	UserID    int         `json:"user_id"`
	UserName  string      `json:"user_name,omitempty"`
	Time      string      `json:"time"`
	Source    string      `json:"source"`
	Delivery  string      `json:"delivery"`
	Client    string      `json:"client"`
	Addr      string      `json:"addr"`
	Pay       string      `json:"pay"`
	Status    string      `json:"status"`
	Total     float64     `json:"total"`
	CreatedAt string      `json:"created_at,omitempty"`
	Items     []OrderItem `json:"items"`
}

type DailySummary struct {
	TotalOrders    int                `json:"total_orders"`
	TotalSales     float64            `json:"total_sales"`
	ByPayment      map[string]float64 `json:"by_payment"`
}

type User struct {
	ID        int    `json:"id"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	Role      string `json:"role"`
}

type AuditLog struct {
	ID        int    `json:"id"`
	UserID    int    `json:"user_id"`
	Username  string `json:"username"`
	Action    string `json:"action"`
	Details   string `json:"details"`
	CreatedAt string `json:"created_at"`
}

type Repository interface {
	GetProducts() ([]Product, error)
	SeedProducts(products []Product) error
	GetOrders() ([]Order, error)
	CreateOrder(order Order) (Order, error)
	UpdateOrder(order Order) (Order, error)
	DeleteOrder(id int) error
	UpdateOrderStatus(id int, status string) error

	// NUEVOS MÉTODOS PARA PRODUCTOS
	CreateProduct(producto Product) error
	UpdateProductPrice(id string, nombre string, active bool) error
	DesactivarProducto(id string) error

	// --- MÉTODOS DE VENTAS Y USUARIOS ---
	RegistrarVenta(userID int, total float64, items []OrderItem) (int, error)
	ListarVentasConDetalle() ([]map[string]interface{}, error)
	Authenticate(username, password string) (User, error)
	SeedUsers() error
	HasUsers() (bool, error)
	CreateUser(username, password, role string) (User, error)
	LogAudit(userId int, action, details string) error
	GetAuditLogs() ([]AuditLog, error)
}