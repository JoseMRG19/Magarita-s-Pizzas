# Margarita's Pizzas POS

Sistema POS **local/offline** para **Margarita's Pizzas**. Backend en Go + SQLite y frontend en React + Vite. El frontend compilado se embebe dentro del ejecutable, por lo que el PC destino **no necesita Node ni Go**.

## Características

- **POS de escritorio:** menú, carrito, pedidos en vivo, edición/eliminación de pedidos, caja/balance, cierre y búsqueda.
- **Vista móvil (mesero):** interfaz móvil a pantalla completa, toma de pedidos y consulta. Detección automática por dispositivo/rol.
- **Autenticación con token:** login, creación del primer admin (`/api/auth/setup`) y usuarios creados por el admin. Sesiones de 24 h con `Authorization: Bearer <token>`.
- **Roles:**
  - `admin`: vista de escritorio, usuarios, productos, auditoría, caja/cierre, eliminación de pedidos e impresora.
  - `mesero`: vista móvil, creación/edición/consulta de pedidos y cambio de estado.
- **Pedidos:** estados `pending` (en cocina) → `ready` (listo) → `delivered` (entregado). El backend valida roles, recalcula totales y protege los endpoints.
- **Métodos de pago:** Efectivo, Transferencia y Tarjeta. El efectivo se cuenta en caja y Transferencia/Tarjeta en saldo online.
- **Domicilios:** la tarifa de domicilio se registra aparte y **no se suma a la ganancia** del día.
- **Caja / Balance diario (admin):**
  - apertura de base del día (efectivo y online), con opción de editarla durante el día
  - registro de movimientos: insumos, pagos a trabajadores y otros gastos
  - ingresos extra a base
  - resumen del día: ventas por método, lo que entró, gastos, saldo disponible y ganancia
  - el día operativo inicia a las **12:00 p. m.** (antes de esa hora se sigue contando como el día operativo anterior)
- **Cierre de caja:** resumen real del día y exportación a **Excel (.xlsx)** con formato (hojas Resumen/Pedidos/Gastos, totales, filtros y gráfico).
- **Productos:** edición real de nombre, estado activo y precios por tamaño desde la UI de admin.
- **Auditoría / Historial de cambios:** registra en español acciones como inicio de sesión, pedidos, productos, caja, impresora y exportaciones, con detalle de quién lo hizo y cuándo.
- **Base de datos local:** SQLite (`margaritas.db`) con WAL, índices, migraciones y seed de productos.
- **QR / red local:** endpoint `/api/network` para mostrar la URL de acceso desde celulares en la misma WiFi.
- **Ejecutable único:** el frontend va embebido con `//go:embed`; al iniciar abre Edge/Chrome en modo app (sin pestañas ni barra de direcciones).
- **Impresión térmica ESC/POS (80 mm):** el botón 🖨️ manda la tirilla directo a la impresora configurada en el PC, sin abrir el diálogo del navegador.

## Stack técnico

### Backend
- Go `1.26.0`
- `net/http` (rutas con patrones y métodos)
- SQLite con `modernc.org/sqlite` (driver puro Go, sin CGO)
- `golang.org/x/crypto/bcrypt` para contraseñas
- `github.com/xuri/excelize/v2` para exportar cierres en Excel
- Arquitectura por capas: `domain`, `usecase`, `adapter/http`, `adapter/db`
- Frontend embebido con `embed`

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
│   │   ├── db/              # Repositorio SQLite, esquema, migraciones y tests
│   │   ├── http/            # Servidor HTTP, sesiones, handlers API
│   │   └── printer/         # Tirilla ESC/POS y envío al spooler de Windows
│   ├── domain/              # Modelos e interfaces
│   └── usecase/             # Casos de uso
├── frontend/
│   ├── src/                 # App React, API client, tipos y estilos
│   ├── public/              # Íconos
│   ├── index.html
│   ├── package.json
│   └── vite.config.ts
├── main.go                  # Arranque, embed del frontend y seed
├── swagger.json             # Especificación OpenAPI
├── margaritas.db            # Base de datos local (ignorada por git)
└── README.md
```

## Requisitos de desarrollo

- **Go** 1.26+
- **Node.js** 20+ y **npm** 10+ (solo para desarrollo/compilación del frontend)
- Windows / Linux / macOS (probado en Windows)

## Ejecución en desarrollo

Terminal 1 — backend:

```powershell
cd "D:\Proyecto Margarita's pizza"
go run main.go
```

Terminal 2 — frontend con recarga en vivo:

```powershell
cd "D:\Proyecto Margarita's pizza\frontend"
npm install
npm run dev
```

- Frontend dev: `http://localhost:5173`
- API: `http://localhost:8080`
- Vite proxya `/api` hacia `http://localhost:8080`.
- El backend también sirve la versión compilada embebida en `http://localhost:8080`.

## Compilar el ejecutable de distribución

```powershell
cd "D:\Proyecto Margarita's pizza"
powershell -ExecutionPolicy Bypass -File build.ps1
```

El script:

1. Genera `frontend/public/icon.png` y `assets/icon.ico` desde `assets/logo.png`.
2. Genera el recurso de ícono de Windows (`rsrc_windows_amd64.syso`).
3. Compila el frontend (`npm run build`).
4. Corre los tests de Go.
5. Crea `release\MargaritasPOS.exe` con el ícono incrustado.

Parámetros opcionales: `-SkipTests` y `-SkipFrontend` (este último solo si ya compilaste el frontend).

> Para cambiar el logo, reemplaza `assets/logo.png` por la versión en alta resolución (ideal 512×512 o más) y vuelve a ejecutar `build.ps1`.

Resultado: **`release\MargaritasPOS.exe`** (un solo archivo). En el PC destino:

1. Copiar el `.exe` a una carpeta escribible (por ejemplo `C:\MargaritasPOS`).
2. Doble clic. Se crea `margaritas.db` junto al ejecutable y se abre la app en Edge/Chrome en modo ventana.
3. La primera vez muestra la pantalla para crear el administrador.

No se requiere instalar Go, Node, ni dependencias. Solo Windows y un navegador basado en Chromium (Edge viene preinstalado en Windows 10/11). Si no encuentra Edge/Chrome, abre el navegador por defecto.

### Variables de entorno opcionales

| Variable | Efecto |
|---|---|
| `MP_DB_PATH` | Ruta alternativa de la base SQLite |
| `MP_NO_BROWSER=1` | No abre la ventana automáticamente (útil para servidores/pruebas) |
| `MP_PRINTER` | Nombre exacto de la impresora térmica en Windows (por defecto `POS-80`) |

## Impresión térmica (80 mm)

El botón **🖨️ Imprimir** del ticket envía la tirilla en **ESC/POS** directo al spooler de Windows, sin abrir el diálogo del navegador. Funciona desde el PC y desde cualquier teléfono (Android o iPhone): el celular solo manda la petición al servidor y el PC imprime.

El botón **Navegador** queda como respaldo para imprimir con el diálogo de Windows (PDF o impresora normal).

### Configurar la impresora (admin, vista escritorio)

1. Instala la impresora en Windows (USB o red) y confirma con la página de prueba.
2. Entra como **admin** en la vista de escritorio y abre **🖨️ Impresora** en la barra superior.
3. Elige la impresora de la lista (o escribe el nombre exacto) y pulsa **💾 Guardar**.
4. Pulsa **🧪 Probar impresión** para verificar que responde.

## Base de datos

- Archivo por defecto: `margaritas.db` junto al ejecutable.
- Se crea automáticamente al iniciar.
- `initTables()` crea tablas, índices y ejecuta migraciones idempotentes.
- Los estados antiguos (`done`, `listo`, `en_cocina`) se normalizan a `pending`/`ready`/`delivered`.
- El seed agrega productos faltantes sin sobrescribir precios ya editados.

Tablas principales:
- `users`: usuarios y roles.
- `categories` / `products` / `product_sizes`: catálogo y precios.
- `orders` / `order_items`: pedidos y detalle.
- `cash_sessions`: base de caja por día operativo.
- `cash_movements`: gastos/movimientos de caja.
- `audit_logs`: historial de cambios.

### Reiniciar la DB desde cero (desarrollo)

1. Detener el backend.
2. Eliminar `margaritas.db` (y `margaritas.db-wal` / `margaritas.db-shm` si existen).
3. Iniciar de nuevo.

> Esto borra usuarios, pedidos, ventas, caja y auditoría.

## Autenticación y primer uso

1. Inicia el sistema.
2. Si no existen usuarios, muestra **Configuración inicial**.
3. Crea el primer administrador.
4. Inicia sesión como admin.
5. Desde admin crea usuarios meseros con **“➕ Usuario”**.

### Seguridad

- Las contraseñas se guardan con bcrypt y **nunca se devuelven al cliente**.
- El login/setup devuelve un token de sesión; el frontend lo envía en `Authorization: Bearer`.
- Las sesiones expiran a las 24 h y se invalidan al reiniciar el backend.
- Los endpoints de administración validan el rol en el backend, no solo en la UI.
- El servidor escucha en toda la red local (`:8080`) para permitir celulares; úsalo en una red WiFi confiable.

## API principal

Base: `http://localhost:8080`

Públicas:
- `GET /api/health`
- `GET /api/network`
- `GET /api/auth/status`
- `POST /api/auth/setup` (solo si no hay usuarios)
- `POST /api/login`
- `POST /api/logout`

Requieren token:
- `GET /api/products`, `GET /api/productos`
- `GET/POST/PUT /api/orders`
- `POST /api/orders/status`
- `POST /api/orders/ready/{id}`, `POST /api/orders/en_cocina/{id}`
- `GET /api/orders/summary?date=YYYY-MM-DD`
- `GET /api/orders/export?date=YYYY-MM-DD` (admin, Excel `.xlsx`)
- `GET /api/cash?date=YYYY-MM-DD` (admin)
- `PUT /api/cash/opening` (admin)
- `POST /api/cash/movements` (admin)
- `DELETE /api/cash/movements/{id}` (admin)
- `GET /api/settings/bordes` (precios de borde)
- `GET/PUT /api/settings/printer`, `POST /api/settings/printer/test` (admin)
- `GET /api/orders/print?id=<id>`
- `POST /api/orders/print` (imprime en la térmica del PC)
- `POST /api/users` (admin)
- `POST /api/products`, `PUT /api/productos/editar/{id}`, `POST /api/productos/desactivar/{id}` (admin)
- `DELETE /api/orders?id=<id>` (admin)
- `GET /api/audit` (admin)
- `GET /api/ventas`, `GET /api/ventas/{id}` (admin)

La especificación completa está en `swagger.json`.

## Cierre y respaldo recomendado

- El **día operativo** inicia a las 12:00 p. m.
- Al final del día, descarga el **Excel de cierre** y guárdalo en una carpeta de respaldos (el archivo sale con la fecha).
- El Excel es un respaldo útil, pero la información también queda guardada en la base de datos.

## Tests

```powershell
cd "D:\Proyecto Margarita's pizza"
go test ./...
```

## Acceso desde móvil (misma WiFi)

1. Inicia el sistema en el PC.
2. Verifica que PC y celular estén en la misma red.
3. En el POS usa **QR Móvil**.
4. Escanea el QR o entra a `http://<IP_LOCAL_PC>:8080`.

Si Windows Firewall bloquea la conexión, permite el puerto `8080`.

## Notas de desarrollo

- El frontend guarda la sesión en `localStorage` (`mp_user` + `mp_token`).
- Tras guardar un pedido se recargan los datos desde la API (sin recargar la página).
- Los totales se recalculan en el backend a partir de los ítems.
- `frontend/dist` se genera con `npm run build` y se embebe al compilar el `.exe`.

## Roadmap comercial (pendiente)

- Licenciamiento offline con archivo firmado y código de equipo.
- Instalador de Windows con acceso directo e ícono.
- Backup/restauración desde la app.
- Facturación electrónica DIAN (si el cliente la requiere).

## Licencia

Uso interno / definir licencia del repositorio según corresponda.
