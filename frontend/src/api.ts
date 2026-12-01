import type { DailySummary, Order, OrderItem, Product, User } from './types';

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    headers: { 'Content-Type': 'application/json', ...(init?.headers || {}) },
    ...init,
  });
  if (!res.ok) {
    const text = await res.text();
    throw new Error(text || `Error HTTP ${res.status}`);
  }
  return res.json() as Promise<T>;
}

export const api = {
  getProducts: () => request<Product[]>('/api/products'),
  getOrders: () => request<Order[]>('/api/orders'),
  createOrder: (order: Partial<Order> & { items: OrderItem[] }) =>
    request<Order>('/api/orders', { method: 'POST', body: JSON.stringify(order) }),
  updateOrder: (order: Partial<Order> & { id: number; items: OrderItem[] }) =>
    request<Order>('/api/orders', { method: 'PUT', body: JSON.stringify(order) }),
  deleteOrder: (id: number) =>
    request<{ success: boolean }>(`/api/orders?id=${id}`, { method: 'DELETE' }),
  updateOrderStatus: (id: number, status: string) =>
    request<{ success: boolean }>('/api/orders/status', {
      method: 'POST',
      body: JSON.stringify({ id, status }),
    }),
  getSummary: () => request<DailySummary>('/api/orders/summary'),
  login: (username: string, password: string) =>
    request<User>('/api/login', { method: 'POST', body: JSON.stringify({ username, password }) }),
  authStatus: () => request<{ has_users: boolean }>('/api/auth/status'),
  setupAdmin: (username: string, password: string) =>
    request<User>('/api/auth/setup', { method: 'POST', body: JSON.stringify({ username, password }) }),
  createUser: (payload: { admin_username: string; admin_password: string; username: string; password: string; role: string }) =>
    request<User>('/api/users', { method: 'POST', body: JSON.stringify(payload) }),
  getNetwork: () => request<{ ip: string; url: string }>('/api/network'),
};
