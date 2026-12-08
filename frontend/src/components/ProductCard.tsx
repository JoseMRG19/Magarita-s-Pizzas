import { useState } from 'react';
import type { BordePrices, Product } from '../types';
import { cop } from '../utils/format';
import { calcUnit, getBordePrice } from '../utils/pricing';
import { isPizzaCat } from '../constants';

export function ProductCard({ product: p, sizeIdx, borde, bordePrices, onSize, onBorde, onAdd, onHalf }: {
  product: Product; sizeIdx: number; borde: boolean; bordePrices: BordePrices;
  onSize: (i: number) => void; onBorde: () => void; onAdd: () => void; onHalf?: () => void;
}) {
  const [ok, setOk] = useState(false);
  const si = Math.min(sizeIdx, p.sizes.length - 1);
  const b = borde && !!p.borde;
  const price = calcUnit(p, si, b, bordePrices);
  const sizeName = p.sizes[si]?.name || '';
  const bordePrice = getBordePrice(sizeName, si, bordePrices);
  const inactive = p.active === false;
  return (
    <article className={`p-card ${p.cat.includes('Súper') ? 'hot' : ''} ${inactive ? 'inactive' : ''}`}>
      <div className="p-top">
        <div className="p-emoji">{p.emoji}</div>
        <div>
          <h4 className="p-name">{p.name}</h4>
          {p.tag ? <span className="p-tag">{p.tag}</span> : null}
          {inactive && <div><span className="p-badge-off">DESACTIVADO</span></div>}
        </div>
      </div>
      <p className="p-desc">{p.desc}</p>
      <div className="sizes">
        {p.sizes.map((s, idx) => (
          <button key={s.name + idx} className={`sz ${idx === si ? 'active' : ''}`} onClick={() => onSize(idx)} disabled={inactive}>{s.name}</button>
        ))}
      </div>
      {!!p.borde && (
        <button className={`bord-btn ${b ? 'active' : ''}`} onClick={onBorde} disabled={inactive}>
          {b ? '✓ ' : ''}Borde de queso +{cop(bordePrice)}
        </button>
      )}
      {isPizzaCat(p.cat) && onHalf && (
        <button className="half-btn" onClick={onHalf} disabled={inactive}>
          ½ Mitad y mitad
        </button>
      )}
      <div className="p-buy">
        <span className="p-price">{cop(price)}</span>
        <button className={`btn-add ${ok ? 'ok' : ''}`} disabled={inactive} onClick={() => { if (inactive) return; onAdd(); setOk(true); setTimeout(() => setOk(false), 500); }}>
          {inactive ? 'No disponible' : (ok ? '✓' : 'Agregar')}
        </button>
      </div>
    </article>
  );
}
