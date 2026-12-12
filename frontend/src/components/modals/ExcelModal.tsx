import { useState } from 'react';
import type { DailySummary, Order } from '../../types';
import { api } from '../../api';
import { cop } from '../../utils/format';
import { localDateKey } from '../../utils/date';

export function ExcelModal({ summary, orders, onClose }: { summary: DailySummary; orders: Order[]; onClose: () => void }) {
  const sums = summary.by_payment || {};
  const salesTotal = summary.total_sales || 0;
  const deliveryTotal = summary.total_delivery || 0;
  const [exporting, setExporting] = useState(false);
  const [exportError, setExportError] = useState('');

  const day = summary.date || localDateKey();
  const dayDeliveries = (orders || [])
    .filter((o) => (o.created_at || '').startsWith(day) && o.delivery === 'Domicilio' && (o.delivery_fee || 0) > 0)
    .sort((a, b) => a.id - b.id);

  const handleExport = async () => {
    setExporting(true);
    setExportError('');
    try {
      await api.exportCierre(summary.date);
    } catch (e) {
      setExportError(e instanceof Error ? e.message : 'No se pudo exportar');
    } finally {
      setExporting(false);
    }
  };

  return (
    <>
      <h3>📊 Cierre de Caja Diario</h3>
      <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: -6 }}>
        Fecha: <b>{day}</b>
      </p>
      <table className="excel-table">
        <tbody>
          <tr><th>Método de Pago (ventas)</th><th>Total Recaudado</th></tr>
          <tr><td>💵 Efectivo</td><td>{cop(sums['Efectivo'] || 0)}</td></tr>
          <tr><td>📲 Transferencia</td><td>{cop(sums['Transferencia'] || 0)}</td></tr>
          <tr><td>💳 Tarjeta</td><td>{cop(sums['Tarjeta'] || 0)}</td></tr>
          <tr><th>TOTAL VENTAS (sin domicilio) ({summary.total_orders || 0} pedidos)</th><th>{cop(salesTotal)}</th></tr>
        </tbody>
      </table>

      <h4 style={{ margin: '10px 0 6px' }}>🛵 Domicilios del día (separados)</h4>
      {dayDeliveries.length ? (
        <table className="excel-table">
          <tbody>
            <tr><th>Pedido</th><th>Cliente</th><th>Valor domicilio</th></tr>
            {dayDeliveries.map((o) => (
              <tr key={o.id}>
                <td>#{String(o.id).padStart(4, '0')}</td>
                <td>{o.client || '—'}</td>
                <td>{cop(o.delivery_fee || 0)}</td>
              </tr>
            ))}
            <tr><th colSpan={2}>TOTAL DOMICILIOS</th><th>{cop(deliveryTotal)}</th></tr>
          </tbody>
        </table>
      ) : (
        <p style={{ fontSize: 13, color: 'var(--muted)', marginTop: 0 }}>No hubo domicilios cobrados este día.</p>
      )}

      <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: -2 }}>
        * Los domicilios se muestran aparte y no se suman a la ganancia del día.
      </p>
      {exportError && <div className="login-error">{exportError}</div>}
      <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
        <button className="btn-xs ok" onClick={handleExport} disabled={exporting}>
          {exporting ? 'Generando...' : '⬇️ Descargar Excel'}
        </button>
        <button className="btn-xs" onClick={onClose}>Cerrar</button>
      </div>
    </>
  );
}
