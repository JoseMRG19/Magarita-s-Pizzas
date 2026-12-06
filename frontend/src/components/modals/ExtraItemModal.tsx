import { useState } from 'react';
import { cop } from '../../utils/format';

export function ExtraItemModal({ itemName, itemQty, onAdd, onClose }: {
  itemName: string;
  itemQty: number;
  onAdd: (name: string, amount: number) => boolean;
  onClose: () => void;
}) {
  const [name, setName] = useState('');
  const [amount, setAmount] = useState('');

  const submit = (e: { preventDefault: () => void }) => {
    e.preventDefault();
    if (onAdd(name, Number(amount))) onClose();
  };

  return (
    <>
      <h3>➕ Adicional al producto</h3>
      <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: -6 }}>
        Producto: <b style={{ color: 'var(--text)' }}>{itemName}</b>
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
          <label>Monto del adicional</label>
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
        {amount && Number(amount) > 0 ? (
          <div style={{ fontSize: 12, color: 'var(--gold)', fontWeight: 700 }}>
            Se sumarán {cop(Number(amount))} por unidad
            {itemQty > 1 ? ` (${itemQty} unidades = ${cop(Number(amount) * itemQty)})` : ''}
          </div>
        ) : null}
        <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', marginTop: 4 }}>
          <button type="button" className="btn-xs" onClick={onClose}>Cancelar</button>
          <button type="submit" className="btn-xs ok" disabled={!name.trim() || !amount || Number(amount) <= 0}>
            Agregar adicional
          </button>
        </div>
      </form>
    </>
  );
}
