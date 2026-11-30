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

// NewSQLiteRepository inicializa la conexión y crea las tablas si no existen.
func NewSQLiteRepository(dbPath string) (*SQLiteRepository, error) {
	database, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	repo := &SQLiteRepository{db: database}
	if err := repo.initTables(); err != nil {
		return nil, err
	}

	// Verificar si es la primera ejecución para asignar role Admin automatico (solo si no hay usuarios)
	// Esto se hace en el registro, no aquí en el init para no bloquear si ya hay datos.
	_ = repo // placeholder para que no diga "variable unused" si solo hiciera esto, pero la lógica está en el repo.

	return repo, nil
}

// initTables crea todas las tablas necesarias para el POS.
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

	-- NUEVAS TABLAS PARA REPORTES DE VENTAS
	CREATE TABLE IF NOT EXISTS ventas (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER,
		total REAL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		methodo_pago TEXT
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
	_, err := r.db.Exec(query)
	return err
}

// --- Funciones para Usuarios ---

func (r *SQLiteRepository) RegisterUser(username, password string, role ...string) (domain.User, error) {
	hashedPW, err := HashPassword(password)
	if err != nil {
		return domain.User{}, err
	}

	// Lógica: Si no se especifica role y no hay usuarios, es Admin. Si hay usuarios, se usa el role pasado o "waiter".
	roleToUse := "waiter"
	if len(role) > 0 {
		roleToUse = role[0]
	} else {
		var count int
		r.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
		if count == 0 {
			roleToUse = "admin"
		}
	}

	res, err := r.db.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)", username, hashedPW, roleToUse)
	if err != nil {
		return domain.User{}, err
	}

	userID, _ := res.LastInsertId()
	return domain.User{ID: int(userID), Username: username, Role: roleToUse}, nil
}

func (r *SQLiteRepository) SeedUsers() error {
	return nil
}

func (r *SQLiteRepository) Authenticate(username, password string) (domain.User, error) {
	var u domain.User
	err := r.db.QueryRow("SELECT id, username, password, role FROM users WHERE username = ? AND status = 'active'", username).
		Scan(&u.ID, &u.Username, &u.Password, &u.Role)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, errors.New("credenciales inválidas")
		}
		return domain.User{}, err
	}
	if !VerifyPassword(u.Password, password) {
		return domain.User{}, errors.New("contraseña incorrecta")
	}
	return u, nil
}

// --- Funciones para Ventas ---

// RegistrarVenta guarda la venta en la cabecera 'ventas' y los items en 'ventas_detalles'.
// userID: ID del usuario que realizó la venta (mesero o admin).
// total: Total de la venta.
// items: Lista de OrderItem a vender.
func (r *SQLiteRepository) RegistrarVenta(userID int, total float64, items []domain.OrderItem) (int, error) {
	now := time.Now().Format("2006-01-02 15:04:05")

	// 1. Insertar en tabla 'ventas'
	res, err := r.db.Exec("INSERT INTO ventas (user_id, total, created_at, metodo_pago) VALUES (?, ?, ?, ?)",
		userID, total, now, "Efectivo") // En un futuro se podría pasar el método de pago desde el pedido
	if err != nil {
		return 0, err
	}
	ventaID, _ := res.LastInsertId()

	// 2. Insertar items en tabla 'ventas_detalles'
	for _, item := range items {
		subtotal := item.Total // Asumimos que item.Total ya es el subtotal total de ese item (qty * price)
		// Si item.Total es el total del item completo, podríamos necesitar calcularlo aquí si la estructura es diferente.
		// Para consistencia con la estructura anterior de pizza (unit * qty), asumimos que Total viene bien o lo calculamos:
		// Aquí un ejemplo simple: subtotal = unit_price * qty. Si OrderItem.Total ya lo trae bien, usamos ese.
		// Si OrderItem es la estructura antigua de la pizza con sizes, podríamos necesitar desglosarlo.
		// Usaremos la propiedad Total de OrderItem directamente para el subtotal por simplicidad en esta iteración.

		_, err := r.db.Exec("INSERT INTO ventas_detalles (venta_id, product_id, name, size, borde, qty, unit_price, subtotal) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			ventaID, item.ProductID, item.Name, item.Size, item.Borde, item.Qty, item.Unit, subtotal)
		if err != nil {
			// Si falla la inserción de items, es recomendable borrar la venta creada (rollback simple)
			// r.db.Exec("DELETE FROM ventas WHERE id = ?", ventaID)
			return 0, err
		}
	}

	return int(ventaID), nil
}

// ListarVentasConDevuelve un listado de todas las ventas con el nombre del vendedor y el desglose de items.
func (r *SQLiteRepository) ListarVentasConDetalle() ([]map[string]interface{}, error) {
	query := `
		SELECT v.id, v.created_at, u.username AS vendedor, v.total AS total_venta,
			   d.product_id, d.name, d.size, d.borde, d.qty, d.subtotal
		FROM ventas v
		LEFT JOIN users u ON v.user_id = u.id
		LEFT JOIN ventas_detalles d ON v.id = d.venta_id
		ORDER BY v.id DESC
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ventasMap := make(map[int]map[string]interface{})

	for rows.Next() {
		var id int
		var username, nombreProducto, size string
		var total_venta, total_venta_general, qty, subtotal float64
		var borde bool
		var creado string

		if err := rows.Scan(&id, &creado, &username, &total_venta_general, &nombreProducto, &size, &borde, &qty, &subtotal); err != nil {
			return nil, err
		}

		if _, existe := ventasMap[id]; !existe {
			ventasMap[id] = map[string]interface{}{
				"venta_id":       id,
				"fecha":          creado,
				"vendedor":       username,
				"total_venta":    total_venta_general,
				"items":          []interface{}{},
			}
		}

		item := map[string]interface{}{
			"producto_id": nombreProducto, // Usando nombre como ID temporal o ajustar campo
			"nombre":      nombreProducto,
			"talla":       size,
			"borde":       borde,
			"cantidad":    qty,
			"subtotal":    subtotal,
		}
		ventasMap[id]["items"] = append(ventasMap[id]["items"].([]interface{}), item)
	}

	var resultado []map[string]interface{}
	for _, v := range ventasMap {
		resultado = append(resultado, v)
	}
	return resultado, nil
}

// --- Funciones auxiliares ---

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func VerifyPassword(hashedPassword, plainPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	return err == nil
}