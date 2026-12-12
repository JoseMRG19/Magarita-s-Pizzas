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

// --- CAJA / BALANCE ---

export type CashMovementKind = 'supplies' | 'worker' | 'other' | 'base_in';

export interface CashSession {
  id: number;
  operational_date: string;
  opening_cash: number;
  opening_online: number;
  note: string;
  opened_by: number;
  opened_by_name?: string;
  opened_at: string;
  updated_at: string;
}

export interface CashMovement {
  id: number;
  operational_date: string;
  kind: CashMovementKind;
  description: string;
  worker_name?: string;
  amount: number;
  method?: 'cash' | 'online' | '';
  created_by: number;
  created_by_name?: string;
  created_at: string;
}

export interface CashDay {
  date: string;
  session: CashSession | null;
  movements: CashMovement[];
  base_cash: number;
  base_online: number;
  extra_base_cash: number;
  extra_base_online: number;
  sales_cash: number;
  sales_online: number;
  sales_total: number;
  delivery_cash: number;
  delivery_online: number;
  delivery_total: number;
  supplies_total: number;
  workers_total: number;
  other_total: number;
  expenses_total: number;
  collected_cash: number;
  collected_online: number;
  balance_total: number;
  net_profit: number;
}
