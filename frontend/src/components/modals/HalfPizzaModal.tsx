import { useMemo, useState } from 'react';
import type { BordePrices, Product } from '../../types';
import { cop } from '../../utils/format';
import { getBordePrice } from '../../utils/pricing';
import { isSuperSpecialCat } from '../../constants';

export function HalfPizzaModal({ product: first, pizzas, bordePrices, onAdd, onClose }: {
  product: Product;
  pizzas: Product[];
  bordePrices: BordePrices;
  onAdd: (second: Product, sizeName: string, borde: boolean, bordeIncluded: boolean) => void;
  onClose: () => void;
}) {
  const options = useMemo(
    () => pizzas.filter((p) => p.id !== first.id && p.active !== false),
    [pizzas, first.id],
  );

  const [secondId, setSecondId] = useState(options[0]?.id || '');
  const second = options.find((p) => p.id === secondId) || null;

  // Tamaños que existen en las dos pizzas (normalmente P, S, M, L y XL).
  const commonSizes = useMemo(() => {
    if (!second) return first.sizes.map((s) => s.name);
    return first.sizes
      .filter((s) => second.sizes.some((x) => x.name === s.name))
      .map((s) => s.name);
  }, [first, second]);

  const [sizeChoice, setSizeChoice] = useState(commonSizes[0] || '');
  const sizeName = commonSizes.includes(sizeChoice) ? sizeChoice : (commonSizes[0] || '');

  const priceFirst = first.sizes.find((s) => s.name === sizeName)?.price ?? 0;
  const priceSecond = second?.sizes.find((s) => s.name === sizeName)?.price ?? 0;
  const base = Math.max(priceFirst, priceSecond);

  // Las Súper Especiales ya incluyen borde de queso en su precio. Si alguna
  // mitad es Súper Especial, el borde cubre toda la pizza y no se cobra aparte.
  const includesBorde = isSuperSpecialCat(first.cat) || (!!second && isSuperSpecialCat(second.cat));
  const allowsBorde = !includesBorde && (!!first.borde || !!second?.borde);
  const [borde, setBorde] = useState(false);
  const withBorde = allowsBorde && borde;

  const sizeIndex = Math.max(0, first.sizes.findIndex((s) => s.name === sizeName));
  const bordePrice = withBorde ? getBordePrice(sizeName, sizeIndex, bordePrices) : 0;
  const total = base + bordePrice;

  const canAdd = !!second && !!sizeName;

  return (
    <>
      <h3>🍕 Pizza mitad y mitad</h3>
      <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: -6 }}>
        Primera mitad: <b style={{ color: 'var(--text)' }}>{first.name}</b>. Elige la otra mitad y el
        tamaño: se cobra el precio más alto de las dos.
      </p>

      {options.length === 0 ? (
        <p style={{ fontSize: 13, color: 'var(--muted)' }}>
          No hay otras pizzas activas para combinar en este momento.
        </p>
      ) : (
        <div className="login-form">
          <div>
            <label>Segunda mitad</label>
            <select className="field" value={secondId} onChange={(e) => setSecondId(e.target.value)}>
              {options.map((p) => (
                <option key={p.id} value={p.id}>{p.name} · {p.cat}</option>
              ))}
            </select>
          </div>

          <div>
            <label>Tamaño</label>
            <div className="sizes">
              {commonSizes.map((name) => (
                <button
                  key={name}
                  type="button"
                  className={`sz ${name === sizeName ? 'active' : ''}`}
                  onClick={() => setSizeChoice(name)}
                >
                  {name}
                </button>
              ))}
            </div>
          </div>

          {includesBorde ? (
            <div className="borde-included">
              ✓ Borde de queso incluido · alguna mitad es Súper Especial, no se cobra aparte.
            </div>
          ) : allowsBorde ? (
            <button
              type="button"
              className={`bord-btn ${withBorde ? 'active' : ''}`}
              onClick={() => setBorde((v) => !v)}
            >
              {withBorde ? '✓ ' : ''}Borde de queso +{cop(getBordePrice(sizeName, sizeIndex, bordePrices))}
            </button>
          ) : null}

          <div style={{ fontSize: 12, color: 'var(--muted)' }}>
            {first.name}: {cop(priceFirst)} · {second?.name || '—'}: {cop(priceSecond)}
            <div style={{ fontSize: 13, color: 'var(--gold)', fontWeight: 700, marginTop: 2 }}>
              Se cobra la más cara: {cop(base)}
              {includesBorde
                ? ' · incluye borde'
                : bordePrice > 0
                  ? ` + borde ${cop(bordePrice)}`
                  : ''}
            </div>
          </div>
        </div>
      )}

      <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', marginTop: 12 }}>
        <button className="btn-xs" onClick={onClose}>Cancelar</button>
        <button
          className="btn-xs ok"
          disabled={!canAdd}
          onClick={() => { if (second) onAdd(second, sizeName, withBorde, includesBorde); }}
        >
          Agregar — {cop(total)}
        </button>
      </div>
    </>
  );
}
