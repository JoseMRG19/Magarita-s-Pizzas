package db

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

// SQLiteRepository es la estructura principal para la base de datos.
type SQLiteRepository struct {
	db *sql.DB
}

// NewSQLiteRepository inicializa la conexión y crea las tablas.
func NewSQLiteRepository(dbPath string) (*SQLiteRepository, error) {
	dsn := dbPath
	if !strings.Contains(dsn, "?") {
		dsn += "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	}
	database, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	database.SetMaxOpenConns(4)
	database.SetMaxIdleConns(4)

	repo := &SQLiteRepository{db: database}
	if err := repo.initTables(); err != nil {
		_ = database.Close()
		return nil, err
	}
	return repo, nil
}

// Close cierra la conexión a la base de datos.
func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}

// initTables crea las tablas necesarias, índices y normaliza estados antiguos.
func (r *SQLiteRepository) initTables() error {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		role TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE NOT NULL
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
		delivery_fee REAL DEFAULT 0,
		client TEXT,
		phone TEXT,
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
	CREATE TABLE IF NOT EXISTS settings (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL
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
	CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at);
	CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
	CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);
	`
	if _, err := r.db.Exec(query); err != nil {
		return err
	}

	// Migraciones idempotentes desde esquemas anteriores (en español).
	migrations := []string{
		`INSERT OR IGNORE INTO users (id, username, password, role) SELECT id, username, password, role FROM usuarios`,
		`INSERT OR IGNORE INTO products (id, cat, name, desc, emoji, tag, borde, active, sizes) SELECT id, cat, name, desc, emoji, tag, borde, COALESCE(active,1), sizes FROM productos`,
		`INSERT OR IGNORE INTO orders (id, user_id, time, source, delivery, client, addr, pay, status, total, created_at) SELECT id, user_id, time, source, delivery, client, addr, pay, status, total, created_at FROM pedidos`,
		`INSERT OR IGNORE INTO order_items (id, order_id, product_id, name, size, borde, qty, total) SELECT id, pedido_id, product_id, name, size, borde, qty, total FROM detalle_pedidos`,
		`INSERT OR IGNORE INTO audit_logs (id, user_id, action, details, created_at) SELECT id, user_id, action, details, created_at FROM logs_auditoria`,
		`INSERT OR IGNORE INTO ventas_detalles (id, venta_id, product_id, name, size, borde, qty, unit_price, subtotal) SELECT id, venta_id, product_id, name, size, borde, qty, unit_price, subtotal FROM detalle_ventas`,
	}
	for _, m := range migrations {
		_, _ = r.db.Exec(m) // ignora tablas antiguas que no existan
	}

	// Migración de columnas para BD existentes.
	_, _ = r.db.Exec(`ALTER TABLE orders ADD COLUMN delivery_fee REAL DEFAULT 0`)
	_, _ = r.db.Exec(`ALTER TABLE orders ADD COLUMN phone TEXT DEFAULT ''`)

	// Normaliza estados heredados (done/listo/en_cocina) a los estados canónicos.
	normalizations := []string{
		`UPDATE orders SET status = 'pending' WHERE status IS NULL OR status IN ('', 'en_cocina', 'en cocina', 'en-cocina')`,
		`UPDATE orders SET status = 'ready' WHERE status IN ('listo', 'lista')`,
		`UPDATE orders SET status = 'delivered' WHERE status IN ('done', 'entregado', 'completado')`,
	}
	for _, n := range normalizations {
		if _, err := r.db.Exec(n); err != nil {
			return err
		}
	}

	// Migra categorías existentes desde productos (idempotente).
	_, _ = r.db.Exec(`INSERT OR IGNORE INTO categories (name)
		SELECT DISTINCT TRIM(cat) FROM products WHERE TRIM(COALESCE(cat,'')) <> ''`)
	return nil
}

// --- USUARIOS ---

func (r *SQLiteRepository) HasUsers() (bool, error) {
	var count int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *SQLiteRepository) CreateUser(username, password, role string) (domain.User, error) {
	hashedPW, err := HashPassword(password)
	if err != nil {
		return domain.User{}, err
	}
	res, err := r.db.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)", username, hashedPW, role)
	if err != nil {
		return domain.User{}, err
	}
	userID, err := res.LastInsertId()
	if err != nil {
		return domain.User{}, err
	}
	return domain.User{ID: int(userID), Username: username, Role: role}, nil
}

func (r *SQLiteRepository) Authenticate(username, password string) (domain.User, error) {
	var u domain.User
	err := r.db.QueryRow("SELECT id, username, password, role FROM users WHERE username = ?", username).
		Scan(&u.ID, &u.Username, &u.Password, &u.Role)
	if err == sql.ErrNoRows {
		return domain.User{}, errors.New("usuario no encontrado")
	}
	if err != nil {
		return domain.User{}, err
	}
	if !VerifyPassword(u.Password, password) {
		return domain.User{}, errors.New("contraseña incorrecta")
	}
	return u, nil
}

// --- PRODUCTOS ---

func (r *SQLiteRepository) GetProducts() ([]domain.Product, error) {
	rows, err := r.db.Query(`
		SELECT id, COALESCE(cat,''), COALESCE(name,''), COALESCE(desc,''), COALESCE(emoji,''),
		       COALESCE(tag,''), COALESCE(borde,0), COALESCE(active,1), COALESCE(sizes,'[]')
		FROM products ORDER BY cat, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []domain.Product{}
	var sizesJSON string
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(&p.ID, &p.Cat, &p.Name, &p.Desc, &p.Emoji, &p.Tag, &p.Borde, &p.Active, &sizesJSON); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(sizesJSON), &p.Sizes); err != nil {
			p.Sizes = []domain.ProductSize{}
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

// SeedProducts agrega los productos que falten sin sobrescribir los existentes.
func (r *SQLiteRepository) SeedProducts(products []domain.Product) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, p := range products {
		sizesJSON, err := json.Marshal(p.Sizes)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`
			INSERT OR IGNORE INTO products (id, cat, name, desc, emoji, tag, borde, active, sizes)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.ID, p.Cat, p.Name, p.Desc, p.Emoji, p.Tag, p.Borde, p.Active, string(sizesJSON)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *SQLiteRepository) CreateProduct(product domain.Product) error {
	sizesJSON, err := json.Marshal(product.Sizes)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(`
		INSERT INTO products (id, cat, name, desc, emoji, tag, borde, active, sizes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		product.ID, product.Cat, product.Name, product.Desc, product.Emoji, product.Tag, product.Borde, product.Active, string(sizesJSON))
	return err
}

func (r *SQLiteRepository) UpdateProduct(product domain.Product) error {
	sizesJSON, err := json.Marshal(product.Sizes)
	if err != nil {
		return err
	}
	res, err := r.db.Exec(`
		UPDATE products
		SET cat = ?, name = ?, desc = ?, emoji = ?, tag = ?, borde = ?, active = ?, sizes = ?
		WHERE id = ?`,
		product.Cat, product.Name, product.Desc, product.Emoji, product.Tag, product.Borde, product.Active, string(sizesJSON), product.ID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *SQLiteRepository) DesactivarProducto(id string) error {
	res, err := r.db.Exec("UPDATE products SET active = 0 WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// --- CATEGORÍAS ---

func (r *SQLiteRepository) GetCategories() ([]domain.Category, error) {
	rows, err := r.db.Query(`SELECT id, name FROM categories ORDER BY name COLLATE NOCASE ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []domain.Category{}
	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func (r *SQLiteRepository) CreateCategory(name string) (domain.Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Category{}, errors.New("nombre de categoría requerido")
	}
	res, err := r.db.Exec(`INSERT INTO categories (name) VALUES (?)`, name)
	if err != nil {
		return domain.Category{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Category{}, err
	}
	return domain.Category{ID: int(id), Name: name}, nil
}

func (r *SQLiteRepository) DeleteCategory(id int) error {
	var name string
	err := r.db.QueryRow(`SELECT name FROM categories WHERE id = ?`, id).Scan(&name)
	if err != nil {
		return err
	}
	var count int
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM products WHERE TRIM(cat) = TRIM(?)`, name).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return errors.New("no se puede eliminar: hay productos usando esta categoría")
	}
	res, err := r.db.Exec(`DELETE FROM categories WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *SQLiteRepository) SeedCategories(names []string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if _, err := tx.Exec(`INSERT OR IGNORE INTO categories (name) VALUES (?)`, name); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// --- PEDIDOS ---

func scanOrder(scanner interface {
	Scan(dest ...interface{}) error
}) (domain.Order, error) {
	var o domain.Order
	err := scanner.Scan(
		&o.ID, &o.UserID, &o.UserName, &o.UserRole, &o.Time, &o.Source, &o.Delivery, &o.DeliveryFee,
		&o.Client, &o.Phone, &o.Addr, &o.Pay, &o.Status, &o.Total, &o.CreatedAt,
	)
	return o, err
}

func (r *SQLiteRepository) GetOrders() ([]domain.Order, error) {
	rows, err := r.db.Query(`
		SELECT o.id, COALESCE(o.user_id,0), COALESCE(u.username,''), COALESCE(u.role,''), COALESCE(o.time,''),
		       COALESCE(o.source,''), COALESCE(o.delivery,''), COALESCE(o.delivery_fee,0),
		       COALESCE(o.client,''), COALESCE(o.phone,''), COALESCE(o.addr,''), COALESCE(o.pay,''),
		       COALESCE(o.status,'pending'), COALESCE(o.total,0), COALESCE(o.created_at,'')
		FROM orders o
		LEFT JOIN users u ON o.user_id = u.id
		ORDER BY o.id DESC`)
	if err != nil {
		return nil, err
	}

	orders := []domain.Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	itemsByOrder, err := r.getAllItems()
	if err != nil {
		return nil, err
	}
	for i := range orders {
		if items, ok := itemsByOrder[orders[i].ID]; ok {
			orders[i].Items = items
		} else {
			orders[i].Items = []domain.OrderItem{}
		}
	}
	return orders, nil
}

func (r *SQLiteRepository) GetOrdersByOperationalDay(date string) ([]domain.Order, error) {
	rows, err := r.db.Query(`
		SELECT o.id, COALESCE(o.user_id,0), COALESCE(u.username,''), COALESCE(u.role,''), COALESCE(o.time,''),
		       COALESCE(o.source,''), COALESCE(o.delivery,''), COALESCE(o.delivery_fee,0),
		       COALESCE(o.client,''), COALESCE(o.phone,''), COALESCE(o.addr,''), COALESCE(o.pay,''),
		       COALESCE(o.status,'pending'), COALESCE(o.total,0), COALESCE(o.created_at,'')
		FROM orders o
		LEFT JOIN users u ON o.user_id = u.id
		WHERE CASE WHEN substr(COALESCE(o.created_at,''),12,8) >= '12:00:00'
			THEN substr(COALESCE(o.created_at,''),1,10)
			ELSE date(substr(COALESCE(o.created_at,''),1,10), '-1 day') END = ?
		ORDER BY o.id DESC`, date)
	if err != nil {
		return nil, err
	}

	orders := []domain.Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	itemsByOrder, err := r.getAllItems()
	if err != nil {
		return nil, err
	}
	for i := range orders {
		if items, ok := itemsByOrder[orders[i].ID]; ok {
			orders[i].Items = items
		} else {
			orders[i].Items = []domain.OrderItem{}
		}
	}
	return orders, nil
}

func (r *SQLiteRepository) getAllItems() (map[int][]domain.OrderItem, error) {
	rows, err := r.db.Query(`
		SELECT id, order_id, COALESCE(product_id,''), COALESCE(name,''), COALESCE(size,''),
		       COALESCE(borde,0), COALESCE(qty,0), COALESCE(total,0)
		FROM order_items ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[int][]domain.OrderItem)
	for rows.Next() {
		var it domain.OrderItem
		if err := rows.Scan(&it.ID, &it.OrderID, &it.ProductID, &it.Name, &it.Size, &it.Borde, &it.Qty, &it.Total); err != nil {
			return nil, err
		}
		result[it.OrderID] = append(result[it.OrderID], it)
	}
	return result, rows.Err()
}

func (r *SQLiteRepository) GetOrderByID(id int) (domain.Order, error) {
	row := r.db.QueryRow(`
		SELECT o.id, COALESCE(o.user_id,0), COALESCE(u.username,''), COALESCE(u.role,''), COALESCE(o.time,''),
		       COALESCE(o.source,''), COALESCE(o.delivery,''), COALESCE(o.delivery_fee,0),
		       COALESCE(o.client,''), COALESCE(o.phone,''), COALESCE(o.addr,''), COALESCE(o.pay,''),
		       COALESCE(o.status,'pending'), COALESCE(o.total,0), COALESCE(o.created_at,'')
		FROM orders o
		LEFT JOIN users u ON o.user_id = u.id
		WHERE o.id = ?`, id)

	order, err := scanOrder(row)
	if err != nil {
		return domain.Order{}, err
	}

	rows, err := r.db.Query(`
		SELECT id, order_id, COALESCE(product_id,''), COALESCE(name,''), COALESCE(size,''),
		       COALESCE(borde,0), COALESCE(qty,0), COALESCE(total,0)
		FROM order_items WHERE order_id = ? ORDER BY id ASC`, id)
	if err != nil {
		return domain.Order{}, err
	}
	defer rows.Close()

	order.Items = []domain.OrderItem{}
	for rows.Next() {
		var it domain.OrderItem
		if err := rows.Scan(&it.ID, &it.OrderID, &it.ProductID, &it.Name, &it.Size, &it.Borde, &it.Qty, &it.Total); err != nil {
			return domain.Order{}, err
		}
		order.Items = append(order.Items, it)
	}
	return order, rows.Err()
}

func (r *SQLiteRepository) CreateOrder(order domain.Order) (domain.Order, error) {
	now := time.Now()
	if order.CreatedAt == "" {
		order.CreatedAt = now.Format("2006-01-02 15:04:05")
	}
	if order.Time == "" {
		order.Time = now.Format("15:04")
	}

	tx, err := r.db.Begin()
	if err != nil {
		return domain.Order{}, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`
		INSERT INTO orders (user_id, time, source, delivery, delivery_fee, client, phone, addr, pay, status, total, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		order.UserID, order.Time, order.Source, order.Delivery, order.DeliveryFee, order.Client, order.Phone, order.Addr,
		order.Pay, order.Status, order.Total, order.CreatedAt)
	if err != nil {
		return domain.Order{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Order{}, err
	}
	order.ID = int(id)

	for i := range order.Items {
		item := &order.Items[i]
		item.OrderID = order.ID
		res, err := tx.Exec(`
			INSERT INTO order_items (order_id, product_id, name, size, borde, qty, total)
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
	}

	if err := tx.Commit(); err != nil {
		return domain.Order{}, err
	}
	return order, nil
}

func (r *SQLiteRepository) UpdateOrder(order domain.Order) (domain.Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return domain.Order{}, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`
		UPDATE orders
		SET user_id = ?, time = ?, source = ?, delivery = ?, delivery_fee = ?, client = ?, phone = ?, addr = ?, pay = ?, status = ?, total = ?
		WHERE id = ?`,
		order.UserID, order.Time, order.Source, order.Delivery, order.DeliveryFee, order.Client, order.Phone,
		order.Addr, order.Pay, order.Status, order.Total, order.ID)
	if err != nil {
		return domain.Order{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return domain.Order{}, err
	}
	if affected == 0 {
		return domain.Order{}, sql.ErrNoRows
	}

	if _, err := tx.Exec(`DELETE FROM order_items WHERE order_id = ?`, order.ID); err != nil {
		return domain.Order{}, err
	}
	for i := range order.Items {
		item := &order.Items[i]
		item.OrderID = order.ID
		res, err := tx.Exec(`
			INSERT INTO order_items (order_id, product_id, name, size, borde, qty, total)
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
	}

	if err := tx.Commit(); err != nil {
		return domain.Order{}, err
	}
	return order, nil
}

func (r *SQLiteRepository) DeleteOrder(id int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM order_items WHERE order_id = ?`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM orders WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return tx.Commit()
}

func (r *SQLiteRepository) UpdateOrderStatus(id int, status string) error {
	res, err := r.db.Exec(`UPDATE orders SET status = ? WHERE id = ?`, status, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *SQLiteRepository) GetDailySummary(date string) (domain.DailySummary, error) {
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	summary := domain.DailySummary{Date: date, ByPayment: map[string]float64{}}

	rows, err := r.db.Query(`
		SELECT
			COALESCE(pay,''),
			COALESCE(SUM(total - COALESCE(delivery_fee,0)),0),
			COALESCE(SUM(COALESCE(delivery_fee,0)),0),
			COUNT(*)
		FROM orders
		WHERE CASE WHEN substr(COALESCE(created_at,''),12,8) >= '12:00:00'
			THEN substr(COALESCE(created_at,''),1,10)
			ELSE date(substr(COALESCE(created_at,''),1,10), '-1 day') END = ?
		GROUP BY COALESCE(pay,'')`, date)
	if err != nil {
		return summary, err
	}
	defer rows.Close()

	for rows.Next() {
		var method string
		var productsTotal float64
		var deliveryTotal float64
		var count int
		if err := rows.Scan(&method, &productsTotal, &deliveryTotal, &count); err != nil {
			return summary, err
		}
		summary.ByPayment[method] += productsTotal
		summary.TotalSales += productsTotal
		summary.TotalDelivery += deliveryTotal
		summary.TotalOrders += count
	}
	return summary, rows.Err()
}

// --- VENTAS (histórico derivado de los pedidos) ---

func (r *SQLiteRepository) ListarVentasConDetalle(limit int, date string) ([]map[string]interface{}, error) {
	if limit <= 0 {
		limit = 200
	}
	if limit > 1000 {
		limit = 1000
	}

	args := []interface{}{}
	whereIDs := ""
	if strings.TrimSpace(date) != "" {
		whereIDs = "WHERE substr(COALESCE(created_at,''),1,10) = ?"
		args = append(args, strings.TrimSpace(date))
	}
	args = append(args, limit)

	query := `
		SELECT o.id, COALESCE(o.created_at,''), COALESCE(u.username,''), COALESCE(o.total,0), COALESCE(o.pay,''),
		       COALESCE(i.product_id,''), COALESCE(i.name,''), COALESCE(i.size,''),
		       COALESCE(i.borde,0), COALESCE(i.qty,0), COALESCE(i.total,0)
		FROM orders o
		LEFT JOIN users u ON o.user_id = u.id
		LEFT JOIN order_items i ON o.id = i.order_id
		WHERE o.id IN (SELECT id FROM orders ` + whereIDs + ` ORDER BY id DESC LIMIT ?)
		ORDER BY o.id DESC, i.id ASC`

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultado := []map[string]interface{}{}
	index := map[int]int{}
	for rows.Next() {
		var (
			ventaID    int
			fecha      string
			vendedor   string
			totalVenta float64
			metodoPago string
			productoID string
			producto   string
			talla      string
			borde      bool
			cantidad   int
			subtotal   float64
		)
		if err := rows.Scan(&ventaID, &fecha, &vendedor, &totalVenta, &metodoPago,
			&productoID, &producto, &talla, &borde, &cantidad, &subtotal); err != nil {
			return nil, err
		}

		pos, exists := index[ventaID]
		if !exists {
			pos = len(resultado)
			index[ventaID] = pos
			resultado = append(resultado, map[string]interface{}{
				"venta_id":    ventaID,
				"fecha":       fecha,
				"vendedor":    vendedor,
				"total_venta": totalVenta,
				"metodo_pago": metodoPago,
				"items":       []interface{}{},
			})
		}
		if cantidad == 0 && producto == "" {
			continue
		}
		resultado[pos]["items"] = append(resultado[pos]["items"].([]interface{}), map[string]interface{}{
			"producto_id": productoID,
			"nombre":      producto,
			"talla":       talla,
			"borde":       borde,
			"cantidad":    cantidad,
			"subtotal":    subtotal,
		})
	}
	return resultado, rows.Err()
}

// --- AUDITORÍA ---

func (r *SQLiteRepository) GetAuditLogs(limit int, date string) ([]domain.AuditLog, error) {
	if limit <= 0 {
		limit = 200
	}
	if limit > 1000 {
		limit = 1000
	}
	query := `
		SELECT a.id, COALESCE(a.user_id,0), COALESCE(u.username,''), COALESCE(a.action,''),
		       COALESCE(a.details,''), COALESCE(a.created_at,'')
		FROM audit_logs a
		LEFT JOIN users u ON a.user_id = u.id`
	args := []interface{}{}
	if strings.TrimSpace(date) != "" {
		query += ` WHERE substr(COALESCE(a.created_at,''),1,10) = ?`
		args = append(args, strings.TrimSpace(date))
	}
	query += ` ORDER BY a.id DESC LIMIT ?`
	args = append(args, limit)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := []domain.AuditLog{}
	for rows.Next() {
		var l domain.AuditLog
		if err := rows.Scan(&l.ID, &l.UserID, &l.Username, &l.Action, &l.Details, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, rows.Err()
}

func (r *SQLiteRepository) LogAudit(userID int, action, details string) error {
	_, err := r.db.Exec(
		`INSERT INTO audit_logs (user_id, action, details, created_at) VALUES (?, ?, ?, ?)`,
		userID, action, details, time.Now().Format("2006-01-02 15:04:05"))
	return err
}

// --- CONFIGURACIÓN ---

func (r *SQLiteRepository) GetSetting(key string) (string, error) {
	var value string
	err := r.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if err != nil {
		return "", err
	}
	return value, nil
}

func (r *SQLiteRepository) SetSetting(key, value string) error {
	_, err := r.db.Exec(`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

// --- FUNCIONES AUXILIARES ---

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func VerifyPassword(hashedPassword, plainPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	return err == nil
}
