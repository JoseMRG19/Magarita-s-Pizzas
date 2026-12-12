import { useEffect, useState } from 'react';
import type { AuditLog } from '../../types';
import { api } from '../../api';

const ACTION_LABELS: Record<string, string> = {
  'auth.login': 'Inicio de sesión',
  'auth.setup': 'Se creó el administrador inicial',
  'user.create': 'Se creó un usuario',
  'order.create': 'Se registró un pedido',
  'order.update': 'Se editó un pedido',
  'order.delete': 'Se eliminó un pedido',
  'order.status': 'Cambió el estado de un pedido',
  'order.print': 'Se imprimió un pedido',
  'order.print_error': 'Error al imprimir un pedido',
  'product.create': 'Se creó un producto',
  'product.update': 'Se actualizó un producto',
  'product.deactivate': 'Se desactivó un producto',
  'category.create': 'Se creó una categoría',
  'category.delete': 'Se eliminó una categoría',
  'settings.bordes': 'Se cambiaron los precios de bordes',
  'settings.printer': 'Se configuró la impresora',
  'report.export': 'Se descargó el cierre en Excel',
  'cash.open': 'Se guardó la base de caja',
  'cash.open.update': 'Se actualizó la base de caja',
  'cash.movement.create': 'Se registró un movimiento de caja',
  'cash.movement.delete': 'Se eliminó un movimiento de caja',
};

function formatAction(action: string): string {
  return ACTION_LABELS[action] || 'Acción en el sistema';
}

function formatDate(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value || '—';
  return date.toLocaleString('es-CO', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  });
}

function formatDetails(log: AuditLog): string {
  const detail = (log.details || '').trim();
  if (detail) return detail;
  // Respaldo por si hay registros viejos sin detalle.
  return formatAction(log.action);
}

export function AuditModal({ onClose }: { onClose: () => void }) {
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.getAudit()
      .then(setLogs)
      .catch((e) => setError(e instanceof Error ? e.message : 'No se pudo cargar el historial de cambios'))
      .finally(() => setLoading(false));
  }, []);

  return (
    <>
      <h3>📜 Historial de cambios</h3>
      <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: -6 }}>
        Aquí puedes ver quién hizo cada cambio en el sistema y cuándo lo hizo.
      </p>
      {loading && <p style={{ color: 'var(--muted)' }}>Cargando historial...</p>}
      {error && <div className="login-error">{error}</div>}
      {!loading && !logs.length && <p style={{ color: 'var(--muted)' }}>Todavía no hay cambios registrados.</p>}
      {!!logs.length && (
        <div className="audit-scroll">
          <table className="excel-table audit-table">
            <tbody>
              <tr>
                <th>Fecha y hora</th>
                <th>Quién lo hizo</th>
                <th>Qué se hizo</th>
                <th>Detalle</th>
              </tr>
              {logs.map((log) => (
                <tr key={log.id}>
                  <td style={{ whiteSpace: 'nowrap' }}>{formatDate(log.created_at)}</td>
                  <td>{log.username || 'Usuario desconocido'}</td>
                  <td>{formatAction(log.action)}</td>
                  <td>{formatDetails(log)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 10 }}>
        <button className="btn-xs" onClick={onClose}>Cerrar</button>
      </div>
    </>
  );
}
