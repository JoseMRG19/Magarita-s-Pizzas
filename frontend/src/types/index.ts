export interface ProductSize {
  name: string;
  price: number;
}

export interface Product {
  id: string;
  cat: string;
  name: string;
  desc: string;
  emoji: string;
  tag: string;
  borde: number;
  active?: boolean;
  sizes: ProductSize[];
}

export interface OrderItem {
  id?: number;
  order_id?: number;
  product_id: string;
  name: string;
  size: string;
  borde: boolean;
  qty: number;
  total: number;
}

export interface Order {
  id: number;
  user_id: number;
  user_name?: string;
  user_role?: string;
  time: string;
  source: string;
  delivery: string;
  delivery_fee?: number;
  client: string;
  phone?: string;
  addr: string;
  pay: string;
  status: string;
  total: number;
  created_at?: string;
  items: OrderItem[];
}

export interface DailySummary {
  date?: string;
  total_orders: number;
  total_sales: number;
  total_delivery?: number;
  by_payment: Record<string, number>;
}

export interface User {
  id: number;
  username: string;
  role: string;
  token?: string;
}

export interface AuditLog {
  id: number;
  user_id: number;
  username: string;
  action: string;
  details: string;
  created_at: string;
}

export interface Category {
  id: number;
  name: string;
}

export interface BordePrices {
  P: number;
  S: number;
  M: number;
  L: number;
  XL: number;
}

export interface PrinterSettings {
  name: string;
  source: string;
  installed: string[];
}

export interface CartExtra {
  name: string;
  amount: number;
}

export interface CartItem {
  key: string;
  productId: string;
  name: string;
  size: string;
  borde: boolean;
  unit: number;
  baseUnit?: number;
  extras?: CartExtra[];
  qty: number;
}
