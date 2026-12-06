import { useState } from 'react';

export function ExtraAdder({ onAdd }: { onAdd: (name: string, amount: number) => boolean }) {
  const [open, setOpen] = useState(false);
  const [name, setName] = useState('');
  const [amount, setAmount] = useState('');

  const add = () => {
    const ok = onAdd(name, Number(amount));
    if (ok) {
      setName('');
      setAmount('');
      setOpen(false);
    }
  };

  return (
    <div className="extra-box">
      <button type="button" className="extra-toggle" onClick={() => setOpen((v) => !v)}>
        {open ? '➖ Cerrar adicional' : '➕ Agregar ingrediente adicional'}
      </button>
      {open && (
        <div className="extra-form">
          <input
            className="field"
            placeholder="Ingrediente extra (ej: queso, tocineta)"
            value={name}
            onChange={(e) => setName(e.target.value)}
            maxLength={60}
          />
          <div className="extra-row">
            <input
              className="field"
              type="number"
              min={0}
              placeholder="Monto del adicional"
              value={amount}
              onChange={(e) => setAmount(e.target.value)}
              inputMode="numeric"
            />
            <button type="button" className="btn-xs ok" onClick={add} disabled={!name.trim() || !amount}>
              Agregar
            </button>
          </div>
          <div style={{ fontSize: 11.5, color: 'var(--muted)' }}>
            Escribe el ingrediente y el monto que se cobra por el adicional.
          </div>
        </div>
      )}
    </div>
  );
}
