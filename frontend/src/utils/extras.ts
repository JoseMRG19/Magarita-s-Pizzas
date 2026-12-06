import type { CartExtra } from '../types';
import { cop } from './format';

const MARK = ' · Extras: ';

const clean = (s: string) => s.replace(/[;=]/g, ' ').trim();

/** Guarda los adicionales dentro del texto del tamaño para no cambiar la base de datos. */
export function encodeItemSize(base: string, extras: CartExtra[]): string {
  if (!extras.length) return base;
  const raw = extras.map((e) => `${clean(e.name)}=${Math.round(e.amount)}`).join('; ');
  return `${base}${MARK}${raw}`;
}

export function decodeItemSize(size: string): { base: string; extras: CartExtra[] } {
  const idx = size.indexOf(MARK);
  if (idx < 0) return { base: size, extras: [] };
  const base = size.slice(0, idx);
  const extras: CartExtra[] = [];
  for (const part of size.slice(idx + MARK.length).split('; ')) {
    const eq = part.lastIndexOf('=');
    if (eq <= 0) {
      if (part.trim()) extras.push({ name: part.trim(), amount: 0 });
      continue;
    }
    const name = part.slice(0, eq).trim() || 'Adicional';
    const amount = Number(part.slice(eq + 1));
    extras.push({ name, amount: Number.isFinite(amount) ? amount : 0 });
  }
  return { base, extras };
}

/** Texto legible para ticket, historial y tarjetas de pedido. */
export function displayItemSize(size: string): string {
  const { base, extras } = decodeItemSize(size);
  if (!extras.length) return base;
  return `${base}${MARK}${extras.map((e) => `${e.name} (${cop(e.amount)})`).join(' + ')}`;
}

export function extrasTotal(extras: CartExtra[] | undefined): number {
  return (extras || []).reduce((sum, e) => sum + e.amount, 0);
}
