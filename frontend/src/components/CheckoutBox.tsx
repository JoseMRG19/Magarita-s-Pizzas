import { cop } from '../utils/format';
import { ExtraAdder } from './ExtraAdder';

export function CheckoutBox(props: {
  delivery: string; pay: string; client: string; phone: string; addr: string; total: number; disabled: boolean;
  deliveryFee: string;
  onDelivery: (v: string) => void; onPay: (v: string) => void; onClient: (v: string) => void; onPhone: (v: string) => void; onAddr: (v: string) => void; onDeliveryFee: (v: string) => void;
  onAddExtra: (name: string, amount: number) => boolean;
  onSubmit: () => void; submitLabel: string;
  submitting?: boolean;
  hideSubmit?: boolean;
  editingOrderId?: number | null; onCancelEdit?: () => void;
}) {
  const { delivery, pay, client, phone, addr, total, disabled, deliveryFee, onDelivery, onPay, onClient, onPhone, onAddr, onDeliveryFee, onAddExtra, onSubmit, submitLabel, submitting, hideSubmit, editingOrderId, onCancelEdit } = props;
  return (
    <div className="checkout-box">
      {editingOrderId ? (
        <div style={{ background: 'rgba(245,158,11,.15)', border: '1px solid rgba(245,158,11,.45)', color: '#fbbf24', padding: '8px 10px', borderRadius: 8, fontSize: 12, display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
          <span>Editando pedido #{String(editingOrderId).padStart(4, '0')}</span>
          <button className="btn-xs" onClick={onCancelEdit}>Cancelar</button>
        </div>
      ) : null}
      <div className="seg-group">
        {['Domicilio', 'Mesa', 'Recoger'].map((v) => (
          <button key={v} className={`seg-btn ${delivery === v ? 'active' : ''}`} onClick={() => onDelivery(v)}>
            {v === 'Domicilio' ? '🛵 Domicilio' : v === 'Mesa' ? '🍽️ Mesa' : '🛍️ Recoger'}
          </button>
        ))}
      </div>
      <input className="field" placeholder="Nombre cliente / # Mesa" value={client} onChange={(e) => onClient(e.target.value)} />
      {delivery === 'Domicilio' && (
        <input className="field" placeholder="Teléfono (para el domicilio)" value={phone} onChange={(e) => onPhone(e.target.value)} inputMode="tel" />
      )}
      <input className="field" placeholder={delivery === 'Mesa' ? 'Nota' : delivery === 'Recoger' ? 'Nota (opcional)' : 'Dirección o barrio'} value={addr} onChange={(e) => onAddr(e.target.value)} />
      {delivery === 'Domicilio' && (
        <div>
          <input
            className="field"
            type="number"
            min={0}
            placeholder="Valor del domicilio (obligatorio)"
            value={deliveryFee}
            onChange={(e) => onDeliveryFee(e.target.value)}
            required
          />
          <div style={{ fontSize: 12, color: 'var(--muted)', marginTop: 4 }}>
            Ingresa el valor del domicilio según distancia/pueblo/hora.
          </div>
        </div>
      )}
      <div className="seg-group">
        {['Efectivo', 'Transferencia', 'Tarjeta'].map((v) => (
          <button key={v} className={`seg-btn pay ${pay === v ? 'active' : ''}`} onClick={() => onPay(v)}>
            {v === 'Efectivo' ? '💵 Efectivo' : v === 'Transferencia' ? '📲 Transf.' : '💳 Tarjeta'}
          </button>
        ))}
      </div>
      <ExtraAdder onAdd={onAddExtra} />
      {delivery === 'Domicilio' && (
        <div className="total-row" style={{ fontSize: 13, color: 'var(--muted)' }}>
          <span>Domicilio</span>
          <span>{cop(Math.max(0, Math.round(Number(deliveryFee) || 0)))}</span>
        </div>
      )}
      <div className="total-row">
        <span>TOTAL</span>
        <span className="big-num">{cop(total)}</span>
      </div>
      {hideSubmit ? null : (
        <button className="btn-submit" disabled={disabled || submitting} onClick={onSubmit}>
          {submitting ? '⏳ Guardando...' : submitLabel}
        </button>
      )}
    </div>
  );
}
