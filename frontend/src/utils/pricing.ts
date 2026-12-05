import type { BordePrices, Product } from '../types';

export const getBordePrice = (sizeName: string, sizeIndex: number, prices: BordePrices) => {
  const byName = (prices as unknown as Record<string, number>)[sizeName];
  if (typeof byName === 'number' && Number.isFinite(byName)) return byName;
  const order: (keyof BordePrices)[] = ['P', 'S', 'M', 'L', 'XL'];
  return prices[order[sizeIndex] ?? 'P'] ?? 0;
};

export const calcUnit = (p: Product, si: number, b: boolean, bordePrices: BordePrices) => {
  const safeIndex = Math.max(0, Math.min(si, p.sizes.length - 1));
  const base = p.sizes[safeIndex]?.price ?? 0;
  const sizeName = p.sizes[safeIndex]?.name || '';
  return base + (b && p.borde ? getBordePrice(sizeName, safeIndex, bordePrices) : 0);
};
