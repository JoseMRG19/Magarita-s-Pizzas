package domain

// Estados canónicos de un pedido.
const (
	StatusPending   = "pending"   // recibido / en cocina
	StatusReady     = "ready"     // listo para entregar o retirar
	StatusDelivered = "delivered" // entregado / cerrado
)

type ProductSize struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type Product struct {
	ID     string        `json:"id"`
	Cat    string        `json:"cat"`
	Name   string        `json:"name"`
	Desc   string        `json:"desc"`
	Emoji  string        `json:"emoji"`
	Tag    string        `json:"tag"`
	Borde  int           `json:"borde"`
	Active bool          `json:"active"`
	Sizes  []ProductSize `json:"sizes"`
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
	ID          int         `json:"id"`
	UserID      int         `json:"user_id"`
	UserName    string      `json:"user_name,omitempty"`
	UserRole    string      `json:"user_role,omitempty"`
	Time        string      `json:"time"`
	Source      string      `json:"source"`
	Delivery    string      `json:"delivery"`
	DeliveryFee float64     `json:"delivery_fee"`
	Client      string      `json:"client"`
	Phone       string      `json:"phone"`
	Addr        string      `json:"addr"`
	Pay         string      `json:"pay"`
	Status      string      `json:"status"`
	Total       float64     `json:"total"`
	CreatedAt   string      `json:"created_at,omitempty"`
	Items       []OrderItem `json:"items"`
}

type DailySummary struct {
	Date          string             `json:"date"`
	TotalOrders   int                `json:"total_orders"`
	TotalSales    float64            `json:"total_sales"`    // ventas de productos (sin domicilio)
	TotalDelivery float64            `json:"total_delivery"` // total cobrado por domicilios (separado)
	ByPayment     map[string]float64 `json:"by_payment"`     // ventas de productos por método de pago
}

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	// Password nunca se serializa al cliente (contiene el hash bcrypt).
	Password string `json:"-"`
	Role     string `json:"role"`
	// Token solo se llena al iniciar sesión / crear el admin inicial.
	Token string `json:"token,omitempty"`
}

type AuditLog struct {
	ID        int    `json:"id"`
	UserID    int    `json:"user_id"`
	Username  string `json:"username"`
	Action    string `json:"action"`
	Details   string `json:"details"`
	CreatedAt string `json:"created_at"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// --- CAJA / BALANCE DEL DÍA ---

// Tipos de movimiento de caja.
const (
	CashKindSupplies = "supplies" // compra de insumos
	CashKindWorker   = "worker"   // pago de trabajador
	CashKindOther    = "other"    // otro gasto
	CashKindBaseIn   = "base_in"  // dinero agregado a la base durante el día
)

type CashSession struct {
	ID              int     `json:"id"`
	OperationalDate string  `json:"operational_date"`
	OpeningCash     float64 `json:"opening_cash"`
	OpeningOnline   float64 `json:"opening_online"`
	Note            string  `json:"note"`
	OpenedBy        int     `json:"opened_by"`
	OpenedByName    string  `json:"opened_by_name,omitempty"`
	OpenedAt        string  `json:"opened_at"`
	UpdatedAt       string  `json:"updated_at"`
}

type CashMovement struct {
	ID              int     `json:"id"`
	OperationalDate string  `json:"operational_date"`
	Kind            string  `json:"kind"`
	Description     string  `json:"description"`
	WorkerName      string  `json:"worker_name,omitempty"`
	Amount          float64 `json:"amount"`
	Method          string  `json:"method,omitempty"` // cash | online (solo para base_in)
	CreatedBy       int     `json:"created_by"`
	CreatedByName   string  `json:"created_by_name,omitempty"`
	CreatedAt       string  `json:"created_at"`
}

type CashDay struct {
	Date            string         `json:"date"`
	Session         *CashSession   `json:"session"`
	Movements       []CashMovement `json:"movements"`
	BaseCash        float64        `json:"base_cash"`
	BaseOnline      float64        `json:"base_online"`
	ExtraBaseCash   float64        `json:"extra_base_cash"`
	ExtraBaseOnline float64        `json:"extra_base_online"`
	SalesCash       float64        `json:"sales_cash"`
	SalesOnline     float64        `json:"sales_online"`
	SalesTotal      float64        `json:"sales_total"`
	DeliveryCash    float64        `json:"delivery_cash"`
	DeliveryOnline  float64        `json:"delivery_online"`
	DeliveryTotal   float64        `json:"delivery_total"`
	SuppliesTotal   float64        `json:"supplies_total"`
	WorkersTotal    float64        `json:"workers_total"`
	OtherTotal      float64        `json:"other_total"`
	ExpensesTotal   float64        `json:"expenses_total"`
	CollectedCash   float64        `json:"collected_cash"`
	CollectedOnline float64        `json:"collected_online"`
	BalanceTotal    float64        `json:"balance_total"`
	NetProfit       float64        `json:"net_profit"`
}

type Repository interface {
	// Productos
	GetProducts() ([]Product, error)
	SeedProducts(products []Product) error
	CreateProduct(product Product) error
	UpdateProduct(product Product) error
	DesactivarProducto(id string) error

	// Categorías
	GetCategories() ([]Category, error)
	CreateCategory(name string) (Category, error)
	DeleteCategory(id int) error
	SeedCategories(names []string) error

	// Pedidos
	GetOrders() ([]Order, error)
	GetOrdersByOperationalDay(date string) ([]Order, error)
	GetOrderByID(id int) (Order, error)
	CreateOrder(order Order) (Order, error)
	UpdateOrder(order Order) (Order, error)
	DeleteOrder(id int) error
	UpdateOrderStatus(id int, status string) error
	GetDailySummary(date string) (DailySummary, error)

	// Ventas (histórico derivado de pedidos)
	ListarVentasConDetalle(limit int, date string) ([]map[string]interface{}, error)

	// Usuarios y seguridad
	Authenticate(username, password string) (User, error)
	HasUsers() (bool, error)
	CreateUser(username, password, role string) (User, error)

	// Auditoría
	LogAudit(userID int, action, details string) error
	GetAuditLogs(limit int, date string) ([]AuditLog, error)

	// Caja / balance del día
	GetCashSession(date string) (CashSession, error)
	SaveCashSession(session CashSession) (CashSession, error)
	GetCashMovements(date string) ([]CashMovement, error)
	CreateCashMovement(movement CashMovement) (CashMovement, error)
	DeleteCashMovement(id int) error
	GetCashDay(date string) (CashDay, error)

	// Configuración
	GetSetting(key string) (string, error)
	SetSetting(key, value string) error
}
