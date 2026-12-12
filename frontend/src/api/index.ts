import type { AuditLog, BordePrices, CashDay, CashMovement, CashSession, Category, DailySummary, Order, OrderItem, PrinterSettings, Product, User } from '../types';

const TOKEN_KEY = 'mp_token';

export function setAuthToken(token?: string) {
  if (token) localStorage.setItem(TOKEN_KEY, token);
  else localStorage.removeItem(TOKEN_KEY);
}

export function getAuthToken(): string {
  return localStorage.getItem(TOKEN_KEY) || '';
}

export function clearAuthToken() {
  localStorage.removeItem(TOKEN_KEY);
}

function authHeaders(): Record<string, string> {
  const token = getAuthToken();
  return token ? { Authorization: `Bearer ${token}` } : {};
}

async function request<T>(url: string, init?: RequestInit & { timeoutMs?: number }): Promise<T> {
  const timeoutMs = init?.timeoutMs ?? 15000;
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  const onAbort = () => controller.abort();
  if (init?.signal) {
    if (init.signal.aborted) controller.abort();
    else init.signal.addEventListener('abort', onAbort, { once: true });
  }
  let res: Response;
  try {
    res = await fetch(url, {
      ...init,
      signal: controller.signal,
      headers: {
        'Content-Type': 'application/json',
        ...authHeaders(),
        ...(init?.headers || {}),
      },
    });
  } catch (e) {
    if (e instanceof DOMException && e.name === 'AbortError') {
      throw new Error('La solicitud tardó demasiado. Verifica la conexión e intenta de nuevo.');
    }
    throw e;
  } finally {
    clearTimeout(timer);
    init?.signal?.removeEventListener('abort', onAbort);
  }

  if (!res.ok) {
    const text = await res.text();
    let message = text;
    try {
      const parsed = JSON.parse(text) as { error?: string };
      if (parsed && typeof parsed.error === 'string' && parsed.error) message = parsed.error;
    } catch {
      // La respuesta no era JSON: se usa el texto tal cual.
    }
    if (res.status === 401 && getAuthToken()) {
      clearAuthToken();
      localStorage.removeItem('mp_user');
      window.dispatchEvent(new Event('mp:unauthorized'));
    }
    throw new Error(message || 'Ocurrió un error. Intenta de nuevo.');
  }
  if (res.status === 204) return undefined as T;
  return res.json() as Promise<T>;
}

const todayKey = () => {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
};

export const api = {
  getProducts: () => request<Product[]>('/api/products'),
  getCategories: () => request<Category[]>('/api/categories'),
  createCategory: (name: string) => request<Category>('/api/categories', { method: 'POST', body: JSON.stringify({ name }) }),
  deleteCategory: (id: number) => request<{ success: boolean }>(`/api/categories/${id}`, { method: 'DELETE' }),
  getBordePrices: () => request<BordePrices>('/api/settings/bordes'),
  setBordePrices: (prices: BordePrices) => request<BordePrices>('/api/settings/bordes', { method: 'PUT', body: JSON.stringify(prices) }),
  getPrinterSettings: () => request<PrinterSettings>('/api/settings/printer'),
  setPrinterSettings: (name: string) =>
    request<PrinterSettings>('/api/settings/printer', { method: 'PUT', body: JSON.stringify({ name }) }),
  testPrinter: (name: string) =>
    request<{ success: boolean; printer: string }>('/api/settings/printer/test', {
      method: 'POST',
      body: JSON.stringify({ name }),
    }),
  getOrders: (date?: string) => request<Order[]>(`/api/orders${date ? `?date=${encodeURIComponent(date)}` : ''}`),
  createOrder: (order: Partial<Order> & { items: OrderItem[] }) =>
    request<Order>('/api/orders', { method: 'POST', body: JSON.stringify(order) }),
  updateOrder: (order: Partial<Order> & { id: number; items: OrderItem[] }) =>
    request<Order>('/api/orders', { method: 'PUT', body: JSON.stringify(order) }),
  deleteOrder: (id: number) =>
    request<{ success: boolean }>(`/api/orders?id=${id}`, { method: 'DELETE' }),
  updateOrderStatus: (id: number, status: string) =>
    request<{ success: boolean; status: string }>('/api/orders/status', {
      method: 'POST',
      body: JSON.stringify({ id, status }),
    }),
  printOrder: (id: number) =>
    request<{ success: boolean; printer: string }>('/api/orders/print', {
      method: 'POST',
      body: JSON.stringify({ id }),
    }),
  getSummary: (date?: string) =>
    request<DailySummary>(`/api/orders/summary${date ? `?date=${encodeURIComponent(date)}` : ''}`),
  login: (username: string, password: string) =>
    request<User>('/api/login', { method: 'POST', body: JSON.stringify({ username, password }) }),
  logout: () => request<void>('/api/logout', { method: 'POST' }),
  authStatus: () => request<{ has_users: boolean }>('/api/auth/status'),
  setupAdmin: (username: string, password: string) =>
    request<User>('/api/auth/setup', { method: 'POST', body: JSON.stringify({ username, password }) }),
  createUser: (payload: {
    admin_username: string;
    admin_password: string;
    username: string;
    password: string;
    role: string;
  }) => request<User>('/api/users', { method: 'POST', body: JSON.stringify(payload) }),
  getNetwork: () => request<{ ip: string; url: string }>('/api/network'),
  getAudit: () => request<AuditLog[]>('/api/audit'),
  getCashDay: (date?: string) =>
    request<CashDay>(`/api/cash${date ? `?date=${encodeURIComponent(date)}` : ''}`),
  saveCashOpening: (
    payload: { opening_cash: number; opening_online: number; note?: string },
    update = false,
  ) =>
    request<CashSession>('/api/cash/open', {
      method: update ? 'PUT' : 'POST',
      body: JSON.stringify(payload),
    }),
  createCashMovement: (payload: {
    kind: string;
    description?: string;
    worker_name?: string;
    amount: number;
    method?: 'cash' | 'online';
  }) =>
    request<CashMovement>('/api/cash/movements', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  deleteCashMovement: (id: number) =>
    request<{ success: boolean }>(`/api/cash/movements/${id}`, { method: 'DELETE' }),
  createProduct: (product: Product) =>
    request<Product>('/api/products', {
      method: 'POST',
      body: JSON.stringify(product),
    }),
  updateProduct: (product: Product) =>
    request<Product>(`/api/productos/editar/${encodeURIComponent(product.id)}`, {
      method: 'PUT',
      body: JSON.stringify(product),
    }),
  deactivateProduct: (id: string) =>
    request<{ success: boolean }>(`/api/productos/desactivar/${encodeURIComponent(id)}`, {
      method: 'POST',
    }),
  exportCierre: async (date?: string) => {
    const day = date || todayKey();
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), 30000);
    let res: Response;
    try {
      res = await fetch(`/api/orders/export?date=${encodeURIComponent(day)}`, {
        headers: authHeaders(),
        signal: controller.signal,
      });
    } catch (e) {
      if (e instanceof DOMException && e.name === 'AbortError') {
        throw new Error('La exportación tardó demasiado. Intenta de nuevo.');
      }
      throw e;
    } finally {
      clearTimeout(timer);
    }

    if (!res.ok) {
      const text = await res.text();
      let message = text;
      try {
        const parsed = JSON.parse(text) as { error?: string };
        if (parsed && typeof parsed.error === 'string' && parsed.error) message = parsed.error;
      } catch {
        // respuesta no JSON
      }
      if (res.status === 401 && getAuthToken()) {
        clearAuthToken();
        localStorage.removeItem('mp_user');
        window.dispatchEvent(new Event('mp:unauthorized'));
      }
      throw new Error(message || 'Ocurrió un error. Intenta de nuevo.');
    }

    const blob = await res.blob();
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `cierre_${day}.xlsx`;
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
  },
};

