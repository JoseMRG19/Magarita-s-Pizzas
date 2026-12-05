import { useEffect, useState } from 'react';
import type { BordePrices } from '../../types';
import { api } from '../../api';
import { ConfirmDialog } from '../ConfirmDialog';

export function BordesModal({ prices, onClose, onSaved }: { prices: BordePrices; onClose: () => void; onSaved: () => Promise<void> }) {
  const [form, setForm] = useState<BordePrices>(prices);
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState('');
  const [confirmSave, setConfirmSave] = useState(false);

  useEffect(() => { setForm(prices); }, [prices]);

  const setVal = (key: keyof BordePrices, value: string) => {
    const n = Number(value);
    setForm((prev) => ({ ...prev, [key]: Number.isFinite(n) && n >= 0 ? Math.round(n) : 0 }));
  };

  const save = async () => {
    setSaving(true);
    setMessage('');
    try {
      await api.setBordePrices(form);
      setMessage('✅ Precios de borde actualizados');
      await onSaved();
    } catch (e) {
      setMessage(e instanceof Error ? e.message : 'No se pudo guardar');
    } finally {
      setSaving(false);
      setConfirmSave(false);
    }
  };

  return (
    <>
      <h3>🧀 Precios de borde</h3>
      <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: -6 }}>
        Estos precios se usan solo cuando una pizza tiene activada la opción de borde.
      </p>
      <div className="login-form">
        {(['P', 'S', 'M', 'L', 'XL'] as (keyof BordePrices)[]).map((k) => (
          <div key={k}>
            <label>Tamaño {k}</label>
            <input className="field" type="number" min={0} value={form[k]} onChange={(e) => setVal(k, e.target.value)} />
          </div>
        ))}
        {message && <div className={message.startsWith('✅') ? 'login-error ok' : 'login-error'}>{message}</div>}
      </div>
      <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', marginTop: 12 }}>
        <button className="btn-xs" onClick={onClose}>Cerrar</button>
        <button className="btn-xs ok" onClick={() => setConfirmSave(true)} disabled={saving}>{saving ? 'Guardando...' : '💾 Guardar'}</button>
      </div>
      {confirmSave && (
        <ConfirmDialog
          title="Guardar precios de borde"
          text="¿Deseas actualizar los precios del borde de queso?"
          confirmLabel="Sí, guardar"
          onCancel={() => setConfirmSave(false)}
          onConfirm={() => void save()}
          busy={saving}
        />
      )}
    </>
  );
}
