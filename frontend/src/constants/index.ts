import type { BordePrices } from '../types';

export const DEFAULT_BORDE: BordePrices = { P: 8000, S: 12000, M: 15000, L: 17000, XL: 20000 };
export const DEFAULT_CATS = ['Tradicionales', 'Especiales', 'Súper Especiales', 'Lasañas', 'Calzones', 'Bebidas'];

export const STATUS_LABELS: Record<string, string> = {
  pending: '🍳 En cocina',
  ready: '✅ Listo',
  delivered: '📦 Entregado',
};

export const STATUS_NEXT: Record<string, string> = {
  pending: 'ready',
  ready: 'delivered',
  delivered: 'pending',
};

export const STATUS_ACTION: Record<string, string> = {
  pending: '✅ Listo',
  ready: '📦 Entregado',
  delivered: '↩️ Reabrir',
};

export const PIZZA_CATS = ['Tradicionales', 'Especiales', 'Súper Especiales'] as const;
export const isPizzaCat = (cat: string) => (PIZZA_CATS as readonly string[]).includes(cat);
export const SUPER_SPECIAL_CAT = 'Súper Especiales';
export const isSuperSpecialCat = (cat: string) => cat.trim() === SUPER_SPECIAL_CAT;
