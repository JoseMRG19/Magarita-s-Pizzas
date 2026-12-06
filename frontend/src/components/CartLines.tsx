import type { CartItem } from '../types';
import { cop } from '../utils/format';

export function CartLines({ cart, onQty, onExtra, onRemoveExtra }: {
  cart: CartItem[];
  onQty: (key: string, delta: number) => void;
  onExtra?: (key: string) => void;
  onRemoveExtra?: (key: string, index: number) => void;
}) {
  if (!cart.length) return <p style={{ textAlign: 'center', color: 'var(--muted)', fontSize: 12, padding: '16px 0' }}>Agrega pizzas o bebidas del menú.</p>;
  return (
    <>
      {cart.map((c) => (
        <div className={`cart-line ${c.productId === 'extra' ? 'extra' : ''}`} key={c.key}>
          <div className="cart-line-info">
            <b>{c.name}</b>
            <small>
              {c.size === 'Adicional' ? 'Adicional' : `Tam: ${c.size}`}
              {c.borde ? ' + Borde queso' : ''} · {cop(c.baseUnit ?? c.unit)} c/u
            </small>
            {(c.extras || []).map((e, idx) => (
              <div className="cart-extra-row" key={`${e.name}-${idx}`}>
                <small className="cart-extra-line">
                  ＋ {e.name} · {cop(e.amount)} c/u
                  {c.qty > 1 ? ` · ${c.qty} un. = ${cop(e.amount * c.qty)}` : ''}
                </small>
                {onRemoveExtra && (
                  <button
                    type="button"
                    className="cart-extra-del"
                    title="Quitar adicional"
                    aria-label={`Quitar adicional ${e.name}`}
                    onClick={() => onRemoveExtra(c.key, idx)}
                  >
                    ✕
                  </button>
                )}
              </div>
            ))}
            {c.productId !== 'extra' && onExtra && (
              <button type="button" className="cart-extra-btn" onClick={() => onExtra(c.key)}>
                ＋ Adicional
              </button>
            )}
          </div>
          <div className="qty-ctrl">
            <button onClick={() => onQty(c.key, -1)}>-</button>
            <b>{c.qty}</b>
            <button onClick={() => onQty(c.key, 1)}>+</button>
          </div>
        </div>
      ))}
    </>
  );
}
