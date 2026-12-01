package db

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
	_ "modernc.org/sqlite"
	"golang.org/x/crypto/bcrypt"
)

// SQLiteRepository es la estructura principal para la base de datos.
type SQLiteRepository struct {
	db *sql.DB
}

// NewSQLiteRepository inicializa la conexión y crea las tablas.
func NewSQLiteRepository(dbPath string) (*SQLiteRepository, error) {
	database, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	repo := &SQLiteRepository{db: database}
	if err := repo.initTables(); err != nil {
		return nil, err
	}
	return repo, nil
}

// initTables crea las tablas necesarias en español.
func (r *SQLiteRepository) initTables() error {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		role TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS products (
		id TEXT PRIMARY KEY,
		cat TEXT,
		name TEXT,
		desc TEXT,
		emoji TEXT,
		tag TEXT,
		borde INTEGER,
		active INTEGER DEFAULT 1,
		sizes TEXT
	);
	CREATE TABLE IF NOT EXISTS orders (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER DEFAULT 0,
		time TEXT,
		source TEXT,
		delivery TEXT,
		client TEXT,
		addr TEXT,
		pay TEXT,
		status TEXT,
		total REAL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS order_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		order_id INTEGER,
		product_id TEXT,
		name TEXT,
		size TEXT,
		borde BOOLEAN,
		qty INTEGER,
		total REAL,
		FOREIGN KEY(order_id) REFERENCES orders(id)
	);
	CREATE TABLE IF NOT EXISTS audit_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER,
		action TEXT,
		details TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS ventas (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER,
		total REAL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		metodo_pago TEXT
	);
	CREATE TABLE IF NOT EXISTS ventas_detalles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		venta_id INTEGER,
		product_id TEXT,
		name TEXT,
		size TEXT,
		borde BOOLEAN,
		qty INTEGER,
		unit_price REAL,
		subtotal REAL
	);
	`
	if _, err := r.db.Exec(query); err != nil {
		return err
	}
	migrations := []string{
		`INSERT OR IGNORE INTO users (id, username, password, role) SELECT id, username, password, role FROM usuarios`,
		`INSERT OR IGNORE INTO products (id, cat, name, desc, emoji, tag, borde, active, sizes) SELECT id, cat, name, desc, emoji, tag, borde, COALESCE(active,1), sizes FROM productos`,
		`INSERT OR IGNORE INTO orders (id, user_id, time, source, delivery, client, addr, pay, status, total, created_at) SELECT id, user_id, time, source, delivery, client, addr, pay, status, total, created_at FROM pedidos`,
		`INSERT OR IGNORE INTO order_items (id, order_id, product_id, name, size, borde, qty, total) SELECT id, pedido_id, product_id, name, size, borde, qty, total FROM detalle_pedidos`,
		`INSERT OR IGNORE INTO audit_logs (id, user_id, action, details, created_at) SELECT id, user_id, action, details, created_at FROM logs_auditoria`,
		`INSERT OR IGNORE INTO ventas_detalles (id, venta_id, product_id, name, size, borde, qty, unit_price, subtotal) SELECT id, venta_id, product_id, name, size, borde, qty, unit_price, subtotal FROM detalle_ventas`,
	}
	for _, m := range migrations {
		_, _ = r.db.Exec(m) // ignore if old table doesn't exist
	}
	return nil
}

// --- USUARIOS ---

func (r *SQLiteRepository) RegisterUser(username, password string, role ...string) (domain.User, error) {
	hashedPW, err := HashPassword(password)
	if err != nil {
		return domain.User{}, err
	}
	roleToUse := "mesero"
	if len(role) > 0 {
		roleToUse = role[0]
	} else {
		var count int
		r.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
		if count == 0 { roleToUse = "admin" }
	}
	res, err := r.db.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)", username, hashedPW, roleToUse)
	if err != nil { return domain.User{}, err }
	userID, _ := res.LastInsertId()
	return domain.User{ID: int(userID), Username: username, Role: roleToUse}, nil
}

func (r *SQLiteRepository) SeedUsers() error { return nil }

func (r *SQLiteRepository) HasUsers() (bool, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *SQLiteRepository) CreateUser(username, password, role string) (domain.User, error) {
	return r.RegisterUser(username, password, role)
}

func (r *SQLiteRepository) Authenticate(username, password string) (domain.User, error) {
	var u domain.User
	err := r.db.QueryRow("SELECT id, username, password, role FROM users WHERE username = ?", username).Scan(&u.ID, &u.Username, &u.Password, &u.Role)
	if err == sql.ErrNoRows {
		return domain.User{}, errors.New("usuario no encontrado")
	}
	if err != nil {
		return domain.User{}, err
	}
	if !VerifyPassword(u.Password, password) { return domain.User{}, errors.New("contraseña incorrecta") }
	return u, nil
}

// --- PRODUCTOS ---

func (r *SQLiteRepository) GetProducts() ([]domain.Product, error) {
	rows, err := r.db.Query("SELECT id, cat, name, desc, emoji, tag, Borde, active, sizes FROM products")
	if err != nil { return nil, err }
	defer rows.Close()
	var products []domain.Product
	var sizesJSON string
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(&p.ID, &p.Cat, &p.Name, &p.Desc, &p.Emoji, &p.Tag, &p.Borde, &p.Active, &sizesJSON); err != nil { return nil, err }
		if err := json.Unmarshal([]byte(sizesJSON), &p.Sizes); err != nil { return nil, err }
		products = append(products, p)
	}
	return products, nil
}

func (r *SQLiteRepository) SeedProducts(products []domain.Product) error {
	var count int; r.db.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)
	if count > 0 { return nil }
	for _, p := range products {
		sizesJSON, _ := json.Marshal(p.Sizes)
		_, err := r.db.Exec("INSERT INTO products (id, cat, name, desc, emoji, tag, Borde, Active, sizes) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)", p.ID, p.Cat, p.Name, p.Desc, p.Emoji, p.Tag, p.Borde, p.Active, string(sizesJSON))
		if err != nil { return err }
	}
	return nil
}

func (r *SQLiteRepository) CreateProduct(producto domain.Product) error {
	sizesJSON, _ := json.Marshal(producto.Sizes)
	_, err := r.db.Exec("INSERT INTO products (id, cat, name, desc, emoji, tag, Borde, active, sizes) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		producto.ID, producto.Cat, producto.Name, producto.Desc, producto.Emoji, producto.Tag, producto.Borde, producto.Active, string(sizesJSON))
	return err
}

func (r *SQLiteRepository) UpdateProductPrice(id string, nombre string, active bool) error {
	_, err := r.db.Exec("UPDATE products SET name = ?, active = ? WHERE id = ?", nombre, active, id)
	return err
}

func (r *SQLiteRepository) DesactivarProducto(id string) error {
	_, err := r.db.Exec("UPDATE products SET active = 0 WHERE id = ?", id)
	return err
}

// CreateOrder crea un nuevo pedido en la base de datos.
func (r *SQLiteRepository) CreateOrder(order domain.Order) (domain.Order, error) {
	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := r.db.Exec(`INSERT INTO orders (user_id, time, source, delivery, client, addr, pay, status, total, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		order.UserID, order.Time, order.Source, order.Delivery, order.Client, order.Addr, order.Pay, order.Status, order.Total, now)
	if err != nil {
		return domain.Order{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Order{}, err
	}
	order.ID = int(id)
	order.CreatedAt = now

	for i := range order.Items {
		item := order.Items[i]
		item.OrderID = order.ID
		res, err := r.db.Exec(`INSERT INTO order_items (order_id, product_id, name, size, borde, qty, total)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			item.OrderID, item.ProductID, item.Name, item.Size, item.Borde, item.Qty, item.Total)
		if err != nil {
			return domain.Order{}, err
		}
		itemID, err := res.LastInsertId()
		if err != nil {
			return domain.Order{}, err
		}
		item.ID = int(itemID)
		order.Items[i] = item
	}
	return order, nil
}

func (r *SQLiteRepository) UpdateOrder(order domain.Order) (domain.Order, error) {
	_, err := r.db.Exec(`UPDATE orders SET user_id=?, time=?, source=?, delivery=?, client=?, addr=?, pay=?, status=?, total=? WHERE id=?`,
		order.UserID, order.Time, order.Source, order.Delivery, order.Client, order.Addr, order.Pay, order.Status, order.Total, order.ID)
	if err != nil {
		return domain.Order{}, err
	}
	if _, err := r.db.Exec(`DELETE FROM order_items WHERE order_id = ?`, order.ID); err != nil {
		return domain.Order{}, err
	}
	for i := range order.Items {
		item := order.Items[i]
		item.OrderID = order.ID
		res, err := r.db.Exec(`INSERT INTO order_items (order_id, product_id, name, size, borde, qty, total)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			item.OrderID, item.ProductID, item.Name, item.Size, item.Borde, item.Qty, item.Total)
		if err != nil {
			return domain.Order{}, err
		}
		itemID, err := res.LastInsertId()
		if err != nil {
			return domain.Order{}, err
		}
		item.ID = int(itemID)
		order.Items[i] = item
	}
	return order, nil
}

func (r *SQLiteRepository) getOrderItems(orderID int) ([]domain.OrderItem, error) {
	rows, err := r.db.Query(`SELECT id, order_id, product_id, name, size, borde, qty, total FROM order_items WHERE order_id = ?`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.OrderItem
	for rows.Next() {
		var it domain.OrderItem
		if err := rows.Scan(&it.ID, &it.OrderID, &it.ProductID, &it.Name, &it.Size, &it.Borde, &it.Qty, &it.Total); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// GetOrders retorna todos los orders.
func (r *SQLiteRepository) GetOrders() ([]domain.Order, error) {
	rows, err := r.db.Query(`SELECT o.id, o.user_id, COALESCE(u.username, ''), o.time, o.source, o.delivery, o.client, o.addr, o.pay, o.status, o.total, COALESCE(o.created_at, '')
		FROM orders o LEFT JOIN users u ON o.user_id = u.id ORDER BY o.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []domain.Order
	for rows.Next() {
		var o domain.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.UserName, &o.Time, &o.Source, &o.Delivery, &o.Client, &o.Addr, &o.Pay, &o.Status, &o.Total, &o.CreatedAt); err != nil {
			return nil, err
		}
		items, err := r.getOrderItems(o.ID)
		if err != nil {
			return nil, err
		}
		o.Items = items
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

// SeedProducts siembra los products iniciales.
func (r *SQLiteRepository) SeedProductsIfNecessary(products []domain.Product) error {
	var count int; r.db.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)
	if count > 0 { return nil }
	for _, p := range products {
		sizesJSON, _ := json.Marshal(p.Sizes)
		_, err := r.db.Exec("INSERT INTO products (id, cat, name, desc, emoji, tag, Borde, active, sizes) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)", p.ID, p.Cat, p.Name, p.Desc, p.Emoji, p.Tag, p.Borde, p.Active, string(sizesJSON))
		if err != nil { return err }
	}
	return nil
}

// --- VENTAS ---

func (r *SQLiteRepository) RegistrarVenta(userID int, total float64, items []domain.OrderItem) (int, error) {
	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := r.db.Exec("INSERT INTO ventas (user_id, total, created_at, metodo_pago) VALUES (?, ?, ?, ?)", userID, total, now, "Efectivo")
	if err != nil { return 0, err }
	ventaID, _ := res.LastInsertId()

	for _, item := range items {
		var unitPrice float64
		var subtotal float64
		if item.Qty > 0 {
			unitPrice = item.Total / float64(item.Qty)
			subtotal = item.Total
		} else {
			unitPrice, subtotal = 0, 0
		}
		_, err := r.db.Exec("INSERT INTO ventas_detalles (venta_id, product_id, name, size, borde, qty, unit_price, subtotal) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			ventaID, item.ProductID, item.Name, item.Size, item.Borde, item.Qty, unitPrice, subtotal)
		if err != nil { return 0, err }
	}
	return int(ventaID), nil
}

func (r *SQLiteRepository) ListarVentasConDetalle() ([]map[string]interface{}, error) {
	query := `SELECT v.id, v.created_at, u.username AS vendedor, v.total AS total_venta, d.product_id, d.name, d.size, d.borde, d.qty, d.subtotal FROM ventas v LEFT JOIN users u ON v.user_id = u.id LEFT JOIN ventas_detalles d ON v.id = d.venta_id ORDER BY v.id DESC`
	rows, err := r.db.Query(query)
	if err != nil { return nil, err }
	defer rows.Close()
	ventasMap := make(map[int]map[string]interface{})
	for rows.Next() {
		var id int; var username, nombreProducto, size string; var total_venta_general, qty, subtotal float64; var borde bool; var creado string
		if err := rows.Scan(&id, &creado, &username, &total_venta_general, &nombreProducto, &size, &borde, &qty, &subtotal); err != nil { return nil, err }
		if _, existe := ventasMap[id]; !existe {
			ventasMap[id] = map[string]interface{}{"venta_id": id, "fecha": creado, "vendedor": username, "total_venta": total_venta_general, "items": []interface{}{}}
		}
		item := map[string]interface{}{"producto_id": nombreProducto, "nombre": nombreProducto, "talla": size, "borde": borde, "cantidad": qty, "subtotal": subtotal}
		ventasMap[id]["items"] = append(ventasMap[id]["items"].([]interface{}), item)
	}
	var resultado []map[string]interface{}
	for _, v := range ventasMap { resultado = append(resultado, v) }
	return resultado, nil
}

// --- FUNCIONES DE AUDITORÍA ---

func (r *SQLiteRepository) GetAuditLogs() ([]domain.AuditLog, error) {
	query := `SELECT a.id, a.user_id, COALESCE(u.username, ''), a.action, a.details, COALESCE(a.created_at, '')
		FROM audit_logs a
		LEFT JOIN users u ON a.user_id = u.id
		ORDER BY a.id DESC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var logs []domain.AuditLog
	for rows.Next() {
		var l domain.AuditLog
		if err := rows.Scan(&l.ID, &l.UserID, &l.Username, &l.Action, &l.Details, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, rows.Err()
}

// UpdateOrderStatus actualiza el estado de un pedido.
func (r *SQLiteRepository) DeleteOrder(id int) error {
	if _, err := r.db.Exec(`DELETE FROM order_items WHERE order_id = ?`, id); err != nil {
		return err
	}
	_, err := r.db.Exec(`DELETE FROM orders WHERE id = ?`, id)
	return err
}

func (r *SQLiteRepository) UpdateOrderStatus(id int, status string) error {
	_, err := r.db.Exec(`UPDATE orders SET status = ? WHERE id = ?`, status, id)
	return err
}

func (r *SQLiteRepository) LogAudit(userId int, action, details string) error {
	_, err := r.db.Exec(`INSERT INTO audit_logs (user_id, action, details, created_at) VALUES (?, ?, ?, ?)`,
		userId, action, details, time.Now().Format("2006-01-02 15:04:05"))
	return err
}

// --- FUNCIONES AUXILIARES ---

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil { return "", err }
	return string(bytes), nil
}

func VerifyPassword(hashedPassword, plainPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	return err == nil
}
