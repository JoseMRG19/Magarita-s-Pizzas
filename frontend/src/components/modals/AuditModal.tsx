import { useEffect, useState } from 'react';
import type { AuditLog } from '../../types';
import { api } from '../../api';

export function AuditModal({ onClose }: { onClose: () => void }) {
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.getAudit()
      .then(setLogs)
      .catch((e) => setError(e instanceof Error ? e.message : 'No se pudo cargar la auditoría'))
      .finally(() => setLoading(false));
  }, []);

  return (
    <>
      <h3>📜 Auditoría</h3>
      {loading && <p style={{ color: 'var(--muted)' }}>Cargando...</p>}
      {error && <div className="login-error">{error}</div>}
      {!loading && !logs.length && <p style={{ color: 'var(--muted)' }}>Sin registros todavía.</p>}
      {!!logs.length && (
        <div className="audit-scroll">
          <table className="excel-table audit-table">
            <tbody>
              <tr><th>Fecha</th><th>Usuario</th><th>Acción</th><th>Detalle</th></tr>
              {logs.map((log) => (
                <tr key={log.id}>
                  <td>{log.created_at}</td>
                  <td>{log.username || '—'}</td>
                  <td>{log.action}</td>
                  <td>{log.details}</td>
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
