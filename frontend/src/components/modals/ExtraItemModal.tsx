import { useState } from 'react';
import { cop } from '../../utils/format';

export function ExtraItemModal({ itemName, itemQty, onAdd, onClose }: {
  itemName: string;
  itemQty: number;
  onAdd: (name: string, amount: number, qty: number) => boolean;
  onClose: () => void;
}) {
  const [name, setName] = useState('');
  const [amount, setAmount] = useState('');
  const [extraQty, setExtraQty] = useState('1');

  const qty = Math.max(1, Math.min(itemQty, Math.round(Number(extraQty) || 1)));
  const value = Number(amount);

  const submit = (e: { preventDefault: () => void }) => {
    e.preventDefault();
    if (onAdd(name, value, qty)) onClose();
  };

  return (
    <>
      <h3>➕ Adicional al producto</h3>
      <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: -6 }}>
        Producto: <b style={{ color: 'var(--text)' }}>{itemName}</b>
        {itemQty > 1 ? ` · ${itemQty} en el pedido` : ''}
      </p>
      <form className="login-form" onSubmit={submit}>
        <div>
          <label>Ingrediente adicional</label>
          <input
            className="field"
            autoFocus
            placeholder="Ej: queso, tocineta, pollo"
            value={name}
            onChange={(e) => setName(e.target.value)}
            maxLength={60}
          />
        </div>
        <div>
          <label>Monto del adicional (por unidad)</label>
          <input
            className="field"
            type="number"
            min={0}
            inputMode="numeric"
            placeholder="Ej: 2000"
            value={amount}
            onChange={(e) => setAmount(e.target.value)}
          />
        </div>
        {itemQty > 1 && (
          <div>
            <label>¿Para cuántas unidades?</label>
            <input
              className="field"
              type="number"
              min={1}
              max={itemQty}
              inputMode="numeric"
              value={extraQty}
              onChange={(e) => setExtraQty(e.target.value)}
            />
            <div style={{ fontSize: 11.5, color: 'var(--muted)', marginTop: 4 }}>
              El adicional se aplicará a {qty} de {itemQty} unidades. Las demás quedan sin él.
            </div>
          </div>
        )}
        {value > 0 ? (
          <div style={{ fontSize: 12, color: 'var(--gold)', fontWeight: 700 }}>
            Se sumarán {cop(value)} por unidad
            {qty > 1 ? ` (${qty} unidades = ${cop(value * qty)})` : ''}
          </div>
        ) : null}
        <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', marginTop: 4 }}>
          <button type="button" className="btn-xs" onClick={onClose}>Cancelar</button>
          <button type="submit" className="btn-xs ok" disabled={!name.trim() || !amount || value <= 0}>
            Agregar adicional
          </button>
        </div>
      </form>
    </>
  );
}
