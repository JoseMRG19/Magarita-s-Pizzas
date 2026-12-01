# Margarita's Pizzas POS

Sistema POS local para **Margarita's Pizzas**. Incluye backend en Go (API + SQLite) y frontend en React + Vite para caja, meseros y administración.

## Características

- **POS de escritorio (admin):** menú, carrito, pedidos en vivo, edición/eliminación de pedidos, cierre de caja y búsqueda de pedidos.
- **Vista móvil (mesero/cajera):** detección automática de dispositivo con `react-device-detect`, interfaz móvil a pantalla completa, toma de pedidos y consulta de pedidos.
- **Autenticación:** login inicial, creación del primer administrador (`/api/auth/setup`) y creación de usuarios por parte del admin.
- **Roles:**
  - `admin`: acceso a vista escritorio, cierre de caja, ventas, creación de usuarios, eliminación de pedidos.
  - `mesero`: vista móvil, creación/edición/consulta de pedidos (sin eliminación ni cierre de caja).
- **Pedidos:** crear, editar, cambiar estado (cocina/listo), eliminar (solo admin), ticket/tirilla con impresión.
- **Base de datos local:** SQLite (`margaritas.db`) con migraciones automáticas y seed inicial de productos.
- **QR / red local:** endpoint `/api/network` para detectar IP local y mostrar QR de acceso desde otro dispositivo.

## Stack técnico

### Backend
- Go `1.26.0`
- `net/http`
- SQLite con `modernc.org/sqlite` (driver puro Go, sin CGO)
- Arquitectura por capas: `domain`, `usecase`, `adapter/http`, `adapter/db`

### Frontend
- React 19 + TypeScript
- Vite 7
- `qrcode.react`
- `react-device-detect`

## Estructura del proyecto

```text
.
├── backend/
│   ├── adapter/
│   │   ├── db/              # Repositorio SQLite, esquema y migraciones
│   │   └── http/            # Servidor HTTP y handlers API
│   ├── domain/              # Modelos e interfaces
│   └── usecase/             # Casos de uso / lógica de aplicación
├── frontend/
│   ├── src/                 # App React, API client, tipos y estilos
│   ├── index.html
│   ├── package.json
│   └── vite.config.ts
├── main.go                  # Punto de entrada del backend
├── swagger.json             # Especificación OpenAPI
├── postman/                 # Colecciones Postman (si aplica)
├── margaritas.db            # Base de datos local (ignorada por git)
└── README.md
```

## Requisitos

- **Go** 1.26+ (según `go.mod`)
- **Node.js** 20+ recomendado
- **npm** 10+ recomendado
- Windows / Linux / macOS (desarrollo probado en Windows)

## Instalación

### 1. Clonar repositorio

```bash
git clone https://github.com/JoseMRG19/Magarita-s-Pizzas.git
cd Magarita-s-Pizzas
```

### 2. Instalar dependencias del frontend

```bash
cd frontend
npm install
```

### 3. Dependencias del backend

Go descargará módulos automáticamente al ejecutar/build:

```bash
cd ..
go mod download
```

## Ejecución en desarrollo

### Opción A: Backend + Frontend (recomendado para desarrollo)

Terminal 1 - Backend:

```powershell
cd "D:\Proyecto Margarita's pizza"
go run main.go
```

Terminal 2 - Frontend:

```powershell
cd "D:\Proyecto Margarita's pizza\frontend"
npm run dev
```

- Frontend dev: `http://localhost:5173`
- Backend API: `http://localhost:8080`
- Vite proxya `/api` hacia `http://localhost:8080` (ver `frontend/vite.config.ts`).

### Opción B: Backend sirviendo frontend compilado

```powershell
cd "D:\Proyecto Margarita's pizza\frontend"
npm run build

cd "D:\Proyecto Margarita's pizza"
go run main.go
```

Abrir: `http://localhost:8080`

El backend sirve `frontend/dist` si existe.

## Build

### Frontend

```powershell
cd frontend
npm run build
```

Genera `frontend/dist`.

### Backend

```powershell
go build ./...
```

O compilar ejecutable:

```powershell
go build -o margaritas-pos.exe .
```

## Base de datos

- Archivo: `margaritas.db` (en la raíz del proyecto).
- Se crea automáticamente al iniciar el backend.
- `initTables()` crea tablas y ejecuta migraciones idempotentes desde esquemas antiguos.
- Al iniciar, el backend ejecuta seed **solo de productos** (`seedInitialProducts` en `main.go`).
- No se siembran usuarios por defecto.

### Reiniciar DB desde cero (desarrollo)

1. Detener el backend.
2. Eliminar `margaritas.db`.
3. Iniciar backend nuevamente.

> Esto borra usuarios, pedidos, ventas y auditoría. Se volverán a crear tablas y productos seed.

## Autenticación y primer uso

1. Inicia backend y frontend.
2. Si no existen usuarios, la app muestra pantalla de **Configuración inicial**.
3. Crea el primer usuario administrador.
4. Inicia sesión como admin.
5. Desde admin, crea usuarios meseros con **“Crear usuario”**.

### Roles

- **admin:** puede crear usuarios, ver cierre de caja/ventas, eliminar pedidos, usar vista de escritorio.
- **mesero:** puede tomar pedidos, ver pedidos, editar pedidos, imprimir ticket; no ve cierre de caja ni elimina pedidos.

## API principal

Base URL local: `http://localhost:8080`

### Auth / usuarios
- `GET /api/auth/status` — indica si existen usuarios.
- `POST /api/auth/setup` — crea primer admin (solo si no hay usuarios).
- `POST /api/login` — login.
- `POST /api/users` — crear usuario (requiere credenciales de admin).

### Productos
- `GET /api/products` — listar productos.
- `GET /api/productos` — compat/listado según implementación actual.
- `PUT /api/productos/editar/:id` — editar producto.
- `POST /api/productos/desactivar/:id` — desactivar producto.

### Pedidos
- `GET /api/orders` — listar pedidos.
- `POST /api/orders` — crear pedido.
- `PUT /api/orders` — actualizar/editar pedido.
- `DELETE /api/orders?id=<id>` — eliminar pedido (usar desde UI admin).
- `POST /api/orders/status` — cambiar estado.
- `GET /api/orders/summary` — resumen diario.
- `GET /api/orders/print` — impresión/ticket (según implementación).

### Otros
- `GET /api/network` — IP local y URL para QR/acceso móvil.
- `GET /api/audit` — auditoría.
- `GET /api/ventas`, `GET /api/ventas/:id` — ventas.

> Revisa `main.go` (logs de arranque) y `swagger.json` para la lista/contrato actualizado.

## Acceso desde móvil (misma WiFi)

1. Inicia backend en el PC.
2. Asegura que PC y móvil estén en la misma red.
3. Abre el POS en el PC y usa el botón **QR Móvil**.
4. Escanea el QR o entra manualmente a `http://<IP_LOCAL_PC>:8080`.

Si Windows Firewall bloquea la conexión, permite el puerto `8080`.

## Postman / Swagger

- Especificación: `swagger.json`
- Colección Postman (si está en repo): `postman/collections/`

Puedes importar `swagger.json` en Postman para probar endpoints.

## Notas de desarrollo

- El frontend usa `localStorage` (`mp_user`) para sesión local.
- La vista se ajusta por dispositivo/rol: móvil para dispositivos móviles o meseros en escritorio; escritorio para admin en escritorio.
- Tras guardar/editar pedidos, la UI recarga para evitar estados inconsistentes.
- Si ves errores SQL de tabla/columna, normalmente es por una `margaritas.db` vieja; reinicia con DB limpia.

## Troubleshooting

### `ECONNREFUSED` en `/api/*` desde Vite
El backend no está corriendo o no está en `localhost:8080`. Inicia `go run main.go`.

### `404 page not found` en `http://localhost:8080/`
Asegúrate de tener `frontend/dist` compilado o usa `npm run dev` en `:5173`. Reinicia el backend después de compilar.

### Errores SQLite (`no such table`, `converting NULL to string`)
Detén procesos que usen la DB, elimina `margaritas.db` y reinicia el backend.

### Login no funciona
Verifica que estés usando el backend correcto (solo uno en puerto 8080). Revisa `GET /api/auth/status` y usuarios en DB.

### No carga desde celular
Verifica misma WiFi, IP correcta, backend activo y firewall permitiendo `8080`.

## Scripts útiles

### Frontend
```bash
npm run dev      # desarrollo
npm run build    # build producción
npm run preview  # preview del build
```

### Backend
```bash
go run main.go   # ejecutar en desarrollo
go build ./...   # compilar/verificar
```

## Licencia

Uso interno / definir licencia del repositorio según corresponda.
