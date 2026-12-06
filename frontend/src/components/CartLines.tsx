import type { CartItem } from '../types';
import { cop } from '../utils/format';

export function CartLines({ cart, onQty }: { cart: CartItem[]; onQty: (key: string, delta: number) => void }) {
  if (!cart.length) return <p style={{ textAlign: 'center', color: 'var(--muted)', fontSize: 12, padding: '16px 0' }}>Agrega pizzas o bebidas del menú.</p>;
  return (
    <>
      {cart.map((c) => (
        <div className={`cart-line ${c.productId === 'extra' ? 'extra' : ''}`} key={c.key}>
          <div>
            <b>{c.name}</b>
            <small>{c.size === 'Adicional' ? 'Adicional' : `Tam: ${c.size}`}{c.borde ? ' + Borde queso' : ''} · {cop(c.unit)}</small>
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
