import type { Order } from '../types';
import { cop } from '../utils/format';
import { displayItemSize } from '../utils/extras';
import { STATUS_ACTION, STATUS_LABELS } from '../constants';

export function OrderCard({ order: o, onTicket, onToggle, onEdit, onDelete, showUser }: { order: Order; onTicket: () => void; onToggle: () => void; onEdit: () => void; onDelete?: () => void; showUser?: boolean }) {
  // Los pedidos creados por un admin se muestran como "Caja".
  const isCashier = o.user_role === 'admin' || (!o.user_role && /Caja|PC/i.test(o.source));
  return (
    <div className={`order-card status-${o.status}`}>
      <div className="order-top">
        <span className="order-num">#{String(o.id).padStart(4, '0')}</span>
        <span className={`status-pill status-${o.status}`}>{STATUS_LABELS[o.status] || o.status}</span>
        <span className="src-badge">{o.source} · {o.time}</span>
      </div>
      <div className="order-meta">{o.delivery} · {o.client} {o.addr ? `(${o.addr})` : ''}</div>
      {o.phone ? <div className="order-meta">📞 {o.phone}</div> : null}
      {o.delivery === 'Domicilio' && o.delivery_fee ? <div className="order-meta">🛵 Domicilio: {cop(o.delivery_fee)}</div> : null}
      {showUser && o.user_name ? (
        <div className={`order-user ${isCashier ? 'role-admin' : 'role-mesero'}`}>
          👤 {isCashier ? 'Caja' : 'Mesero'}: {o.user_name}
        </div>
      ) : null}
      <div className="order-items">
        {(o.items || []).map((i, idx) => (
          <div key={idx}><span>{i.qty}x {i.name} ({displayItemSize(i.size)}){i.borde ? ' +Borde' : ''}</span><span>{cop(i.total)}</span></div>
        ))}
      </div>
      <div className="order-foot">
        <div>
          <b style={{ fontSize: 16, color: 'var(--price)' }}>{cop(o.total)}</b>{' '}
          <span className={`pay-pill pay-${o.pay}`}>{o.pay}</span>
        </div>
        <div className="order-btns">
          <button className="btn-xs" onClick={onEdit}>✏️ Editar</button>
          <button className="btn-xs" onClick={onTicket}>🖨️ Ticket</button>
          {onDelete && <button className="btn-xs" style={{ background: '#7a1b1b', color: '#fff' }} onClick={onDelete}>🗑️</button>}
          <button className={`btn-xs ${o.status !== 'delivered' ? 'ok' : ''}`} onClick={onToggle}>
            {STATUS_ACTION[o.status] || '✅ Listo'}
          </button>
        </div>
      </div>
    </div>
  );
}
