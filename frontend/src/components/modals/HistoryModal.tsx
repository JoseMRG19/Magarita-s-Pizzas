import { useEffect, useState } from 'react';
import type { Order } from '../../types';
import { api } from '../../api';
import { cop } from '../../utils/format';
import { displayItemSize } from '../../utils/extras';
import { localDateKey } from '../../utils/date';
import { STATUS_LABELS } from '../../constants';

export function HistoryModal({ onClose }: { onClose: () => void }) {
  const [date, setDate] = useState(localDateKey());
  const [orders, setOrders] = useState<Order[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [selected, setSelected] = useState<Order | null>(null);

  const load = async (d: string) => {
    setLoading(true);
    setError('');
    try {
      const data = await api.getOrders(d);
      setOrders(data || []);
      setSelected(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No se pudo cargar el historial');
      setOrders([]);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { void load(date); }, [date]);

  const salesTotal = orders.reduce((sum, o) => sum + (o.total - (o.delivery_fee || 0)), 0);
  const deliveryTotal = orders.reduce((sum, o) => sum + (o.delivery_fee || 0), 0);

  return (
    <>
      <h3>🗂️ Historial de pedidos</h3>
      <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: -6 }}>
        Día operativo (corte 12:00 p. m.). Selecciona una fecha para ver los pedidos.
      </p>
      <div className="login-form">
        <div>
          <label>Fecha</label>
          <input className="field" type="date" value={date} onChange={(e) => setDate(e.target.value)} />
        </div>
      </div>

      {loading && <p style={{ color: 'var(--muted)' }}>Cargando...</p>}
      {error && <div className="login-error">{error}</div>}

      {!loading && !error && (
        <>
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', margin: '10px 0' }}>
            <span className="status-pill status-ready">Pedidos: {orders.length}</span>
            <span className="status-pill status-pending">Ventas: {cop(salesTotal)}</span>
            <span className="status-pill status-delivered">Domicilios: {cop(deliveryTotal)}</span>
          </div>

          <div className="audit-scroll" style={{ maxHeight: 260 }}>
            <table className="excel-table">
              <tbody>
                <tr><th>#</th><th>Hora</th><th>Cliente</th><th>Entrega</th><th>Total</th><th>Estado</th></tr>
                {orders.map((o) => (
                  <tr key={o.id} onClick={() => setSelected(o)} style={{ cursor: 'pointer', background: selected?.id === o.id ? 'rgba(226,169,59,.12)' : undefined }}>
                    <td>#{String(o.id).padStart(4, '0')}</td>
                    <td>{o.time}</td>
                    <td>{o.client}</td>
                    <td>{o.delivery}</td>
                    <td>{cop(o.total)}</td>
                    <td>{STATUS_LABELS[o.status] || o.status}</td>
                  </tr>
                ))}
                {!orders.length && <tr><td colSpan={6} style={{ color: 'var(--muted)' }}>No hay pedidos para esta fecha.</td></tr>}
              </tbody>
            </table>
          </div>

          {selected && (
            <div style={{ marginTop: 12, border: '1px solid var(--line)', borderRadius: 10, padding: 12, background: 'var(--surface-2)' }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' }}>
                <b>Pedido #{String(selected.id).padStart(4, '0')}</b>
                <span>{STATUS_LABELS[selected.status] || selected.status}</span>
              </div>
              <div style={{ fontSize: 13, color: 'var(--muted)', marginTop: 6 }}>
                {selected.delivery} · {selected.client} {selected.addr ? `(${selected.addr})` : ''} · {selected.pay}
              </div>
              {selected.phone ? <div style={{ fontSize: 13, color: 'var(--muted)', marginTop: 4 }}>📞 {selected.phone}</div> : null}
              <div style={{ marginTop: 8 }}>
                {(selected.items || []).map((i, idx) => (
                  <div key={idx} style={{ display: 'flex', justifyContent: 'space-between', gap: 8, fontSize: 13, padding: '2px 0' }}>
                    <span>{i.qty}x {i.name} ({displayItemSize(i.size)}){i.borde ? ' +borde' : ''}</span>
                    <span>{cop(i.total)}</span>
                  </div>
                ))}
              </div>
              {selected.delivery === 'Domicilio' && (selected.delivery_fee || 0) > 0 && (
                <div style={{ display: 'flex', justifyContent: 'space-between', gap: 8, fontSize: 13, marginTop: 6 }}>
                  <span>🛵 Domicilio</span><span>{cop(selected.delivery_fee || 0)}</span>
                </div>
              )}
              <div style={{ display: 'flex', justifyContent: 'space-between', gap: 8, fontWeight: 700, marginTop: 8 }}>
                <span>Total</span><span>{cop(selected.total)}</span>
              </div>
            </div>
          )}
        </>
      )}

      <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 12 }}>
        <button className="btn-xs" onClick={onClose}>Cerrar</button>
      </div>
    </>
  );
}
