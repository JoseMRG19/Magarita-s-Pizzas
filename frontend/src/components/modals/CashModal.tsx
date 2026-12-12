import { useEffect, useMemo, useState } from 'react';
import { api } from '../../api';
import type { CashDay, CashMovement, CashMovementKind } from '../../types';
import { cop } from '../../utils/format';

type CashTab = 'open' | 'movements' | 'summary';

const KIND_LABELS: Record<CashMovementKind, string> = {
  supplies: '🧾 Insumos',
  worker: '👷 Pago trabajador',
  other: '📦 Otro gasto',
  base_in: '➕ Ingreso a base',
};

function methodLabel(method?: string) {
  if (method === 'cash') return 'Efectivo';
  if (method === 'online') return 'Online';
  return '';
}

export function CashModal({
  cash,
  initialTab = 'open',
  onClose,
  onRefresh,
  onSkip,
}: {
  cash: CashDay | null;
  initialTab?: CashTab;
  onClose: () => void;
  onRefresh: () => Promise<void> | void;
  onSkip?: () => void;
}) {
  const session = cash?.session || null;
  const [tab, setTab] = useState<CashTab>(initialTab);
  const [openingCash, setOpeningCash] = useState('');
  const [openingOnline, setOpeningOnline] = useState('');
  const [note, setNote] = useState('');
  const [kind, setKind] = useState<CashMovementKind>('supplies');
  const [workerName, setWorkerName] = useState('');
  const [description, setDescription] = useState('');
  const [amount, setAmount] = useState('');
  const [method, setMethod] = useState<'cash' | 'online'>('cash');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [okMsg, setOkMsg] = useState('');
  const [exporting, setExporting] = useState(false);
  const [pendingDelete, setPendingDelete] = useState<CashMovement | null>(null);
  const [confirmSkip, setConfirmSkip] = useState(false);

  useEffect(() => {
    setTab(initialTab);
  }, [initialTab]);

  useEffect(() => {
    if (!session) return;
    setOpeningCash(String(session.opening_cash ?? ''));
    setOpeningOnline(String(session.opening_online ?? ''));
    setNote(session.note || '');
  }, [session?.id, session?.updated_at]);

  useEffect(() => {
    setError('');
    setOkMsg('');
  }, [tab]);

  const movements = cash?.movements || [];
  const hasSession = !!session;
  const expenseMovements = useMemo(
    () => movements.filter((m) => m.kind !== 'base_in'),
    [movements],
  );

  const saveOpening = async () => {
    setBusy(true);
    setError('');
    setOkMsg('');
    try {
      const payload = {
        opening_cash: Math.max(0, Number(openingCash) || 0),
        opening_online: Math.max(0, Number(openingOnline) || 0),
        note: note.trim(),
      };
      await api.saveCashOpening(payload, hasSession);
      await onRefresh();
      setOkMsg(hasSession ? 'Base actualizada.' : 'Caja abierta correctamente.');
      setTab(hasSession ? 'open' : 'movements');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No se pudo guardar la base');
    } finally {
      setBusy(false);
    }
  };

  const addMovement = async () => {
    const value = Number(amount);
    if (!value || value <= 0) {
      setError('Ingresa un valor mayor a cero.');
      return;
    }
    if (kind === 'worker' && !workerName.trim()) {
      setError('Ingresa el nombre del trabajador.');
      return;
    }
    setBusy(true);
    setError('');
    setOkMsg('');
    try {
      await api.createCashMovement({
        kind,
        description: description.trim(),
        worker_name: kind === 'worker' ? workerName.trim() : '',
        amount: value,
        method: kind === 'base_in' ? method : undefined,
      });
      setAmount('');
      setDescription('');
      setWorkerName('');
      await onRefresh();
      setOkMsg('Movimiento registrado.');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No se pudo registrar el movimiento');
    } finally {
      setBusy(false);
    }
  };

  const deleteMovement = async (movement: CashMovement) => {
    setBusy(true);
    setError('');
    setOkMsg('');
    try {
      await api.deleteCashMovement(movement.id);
      setPendingDelete(null);
      await onRefresh();
      setOkMsg('Movimiento eliminado.');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No se pudo eliminar el movimiento');
    } finally {
      setBusy(false);
    }
  };

  const exportExcel = async () => {
    setExporting(true);
    setError('');
    try {
      await api.exportCierre(cash?.date);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No se pudo exportar');
    } finally {
      setExporting(false);
    }
  };

  const tabButton = (value: CashTab, label: string) => (
    <button
      key={value}
      className={`q-tab ${tab === value ? 'active' : ''}`}
      onClick={() => setTab(value)}
      type="button"
    >
      {label}
    </button>
  );

  const movementForm = (
    <>
      <div style={{ display: 'grid', gap: 8 }}>
        <div>
          <label>Tipo de movimiento</label>
          <select
            className="field"
            value={kind}
            onChange={(e) => setKind(e.target.value as CashMovementKind)}
          >
            <option value="supplies">Insumos</option>
            <option value="worker">Pago trabajador</option>
            <option value="other">Otro gasto</option>
            <option value="base_in">Ingreso a base</option>
          </select>
        </div>
        {kind === 'worker' && (
          <div>
            <label>Nombre del trabajador</label>
            <input
              className="field"
              value={workerName}
              onChange={(e) => setWorkerName(e.target.value)}
              placeholder="Ej: Juan"
            />
          </div>
        )}
        {kind === 'base_in' && (
          <div>
            <label>¿A qué saldo ingresa?</label>
            <select
              className="field"
              value={method}
              onChange={(e) => setMethod(e.target.value as 'cash' | 'online')}
            >
              <option value="cash">Efectivo</option>
              <option value="online">Nequi / transferencia</option>
            </select>
          </div>
        )}
        <div>
          <label>{kind === 'base_in' ? 'Valor del ingreso' : 'Valor del gasto'}</label>
          <input
            className="field"
            type="number"
            min={0}
            step={1}
            value={amount}
            onChange={(e) => setAmount(e.target.value)}
            placeholder="0"
          />
        </div>
        <div>
          <label>Descripción (opcional)</label>
          <input
            className="field"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder="Ej: queso, harina, pago del día..."
          />
        </div>
      </div>
      {error && <div className="login-error">{error}</div>}
      {okMsg && <div className="login-error ok">{okMsg}</div>}
      <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', margin: '10px 0' }}>
        <button className="btn-xs ok" onClick={addMovement} disabled={busy} type="button">
          {busy ? 'Guardando...' : '➕ Registrar movimiento'}
        </button>
      </div>
    </>
  );

  return (
    <>
      <h3>💰 Caja y balance del día</h3>
      <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: -6 }}>
        Día operativo: <b>{cash?.date || '—'}</b>
        {session?.opened_by_name ? <> · Abierta por <b>{session.opened_by_name}</b></> : null}
      </p>

      {!hasSession ? (
        <>
          <p style={{ fontSize: 13, marginTop: 4 }}>
            Registra la base con la que empiezas el día. Puedes editarla o agregar más dinero
            después.
          </p>
          <div style={{ display: 'grid', gap: 8 }}>
            <div>
              <label>💵 Base en efectivo</label>
              <input
                className="field"
                type="number"
                min={0}
                step={1}
                value={openingCash}
                onChange={(e) => setOpeningCash(e.target.value)}
                placeholder="0"
                autoFocus
              />
            </div>
            <div>
              <label>📲 Base en Nequi / transferencia</label>
              <input
                className="field"
                type="number"
                min={0}
                step={1}
                value={openingOnline}
                onChange={(e) => setOpeningOnline(e.target.value)}
                placeholder="0"
              />
            </div>
            <div>
              <label>Nota (opcional)</label>
              <input
                className="field"
                value={note}
                onChange={(e) => setNote(e.target.value)}
                placeholder="Ej: base del lunes"
              />
            </div>
          </div>
          {error && <div className="login-error">{error}</div>}
          {okMsg && <div className="login-error ok">{okMsg}</div>}
          <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', marginTop: 12, flexWrap: 'wrap' }}>
            {onSkip && (
              confirmSkip ? (
                <>
                  <span style={{ fontSize: 12, color: 'var(--muted)', alignSelf: 'center' }}>
                    ¿Seguir sin base? Verás un aviso.
                  </span>
                  <button className="btn-xs" onClick={onSkip} type="button">Sí, continuar</button>
                  <button className="btn-xs" onClick={() => setConfirmSkip(false)} type="button">Cancelar</button>
                </>
              ) : (
                <button className="btn-xs" onClick={() => setConfirmSkip(true)} type="button">
                  Saltar por ahora
                </button>
              )
            )}
            <button className="btn-xs ok" onClick={saveOpening} disabled={busy} type="button">
              {busy ? 'Guardando...' : '💾 Guardar y empezar'}
            </button>
          </div>
        </>
      ) : (
        <>
          <div className="queue-filters" style={{ marginBottom: 10, flexWrap: 'wrap' }}>
            {tabButton('open', '🏦 Apertura')}
            {tabButton('movements', '🧾 Movimientos')}
            {tabButton('summary', '📊 Cierre / Balance')}
          </div>

          {tab === 'open' && (
            <>
              <div style={{ display: 'grid', gap: 8 }}>
                <div>
                  <label>💵 Base en efectivo</label>
                  <input
                    className="field"
                    type="number"
                    min={0}
                    step={1}
                    value={openingCash}
                    onChange={(e) => setOpeningCash(e.target.value)}
                  />
                </div>
                <div>
                  <label>📲 Base en Nequi / transferencia</label>
                  <input
                    className="field"
                    type="number"
                    min={0}
                    step={1}
                    value={openingOnline}
                    onChange={(e) => setOpeningOnline(e.target.value)}
                  />
                </div>
                <div>
                  <label>Nota (opcional)</label>
                  <input className="field" value={note} onChange={(e) => setNote(e.target.value)} />
                </div>
              </div>
              <p style={{ fontSize: 12, color: 'var(--muted)' }}>
                ¿Entró más dinero durante el día? Regístralo en <b>Movimientos → Ingreso a base</b>.
              </p>
              <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
                <button className="btn-xs ok" onClick={saveOpening} disabled={busy} type="button">
                  {busy ? 'Guardando...' : 'Guardar base'}
                </button>
                <button className="btn-xs" onClick={onClose} type="button">Cerrar</button>
              </div>
            </>
          )}

          {tab === 'movements' && (
            <>
              {movementForm}

              <div className="stats-row" style={{ flexWrap: 'wrap', marginBottom: 8 }}>
                <span>🧾 Insumos: <b>{cop(cash?.supplies_total || 0)}</b></span>
                <span>👷 Trabajadores: <b>{cop(cash?.workers_total || 0)}</b></span>
                <span>📦 Otros: <b>{cop(cash?.other_total || 0)}</b></span>
                <span>➖ Total gastos: <b>{cop(cash?.expenses_total || 0)}</b></span>
              </div>

              {expenseMovements.length === 0 && (
                <p style={{ fontSize: 13, color: 'var(--muted)' }}>Aún no hay gastos registrados hoy.</p>
              )}
              {expenseMovements.map((m) => (
                <div
                  key={m.id}
                  className="row"
                  style={{ display: 'flex', alignItems: 'center', gap: 8, padding: '6px 0', borderBottom: '1px solid var(--line)', flexWrap: 'wrap' }}
                >
                  <div style={{ flex: 1, fontSize: 13 }}>
                    <b>{KIND_LABELS[m.kind] || m.kind}</b>
                    {m.worker_name ? <> · {m.worker_name}</> : null}
                    {m.description ? <span style={{ color: 'var(--muted)' }}> · {m.description}</span> : null}
                  </div>
                  <b style={{ color: 'var(--red)' }}>-{cop(m.amount)}</b>
                  {pendingDelete?.id === m.id ? (
                    <>
                      <button className="btn-xs" onClick={() => deleteMovement(m)} disabled={busy} type="button">Sí</button>
                      <button className="btn-xs" onClick={() => setPendingDelete(null)} type="button">No</button>
                    </>
                  ) : (
                    <button className="btn-xs" onClick={() => setPendingDelete(m)} type="button">🗑️</button>
                  )}
                </div>
              ))}

              {(cash?.extra_base_cash || cash?.extra_base_online) ? (
                <p style={{ fontSize: 12, color: 'var(--muted)' }}>
                  Ingresos extra a base: efectivo {cop(cash?.extra_base_cash || 0)} · online {cop(cash?.extra_base_online || 0)}
                </p>
              ) : null}

              <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', marginTop: 10 }}>
                <button className="btn-xs" onClick={onClose} type="button">Cerrar</button>
              </div>
            </>
          )}

          {tab === 'summary' && (
            <>
              <h4 style={{ margin: '0 0 6px' }}>Registrar gasto del día</h4>
              <p style={{ fontSize: 12, color: 'var(--muted)', margin: '0 0 8px' }}>
                Antes de cerrar, agrega insumos, pagos de trabajadores u otros gastos.
              </p>
              {movementForm}
              <div style={{ overflowX: 'auto' }}>
              <table className="excel-table">
                <tbody>
                  <tr><th>Concepto</th><th>Efectivo</th><th>Online</th><th>Total</th></tr>
                  <tr>
                    <td>Base inicial</td>
                    <td>{cop(cash?.base_cash || 0)}</td>
                    <td>{cop(cash?.base_online || 0)}</td>
                    <td>{cop((cash?.base_cash || 0) + (cash?.base_online || 0))}</td>
                  </tr>
                  <tr>
                    <td>Ingresos a base</td>
                    <td>{cop(cash?.extra_base_cash || 0)}</td>
                    <td>{cop(cash?.extra_base_online || 0)}</td>
                    <td>{cop((cash?.extra_base_cash || 0) + (cash?.extra_base_online || 0))}</td>
                  </tr>
                  <tr>
                    <td>Ventas (productos)</td>
                    <td>{cop(cash?.sales_cash || 0)}</td>
                    <td>{cop(cash?.sales_online || 0)}</td>
                    <td>{cop(cash?.sales_total || 0)}</td>
                  </tr>
                  <tr>
                    <td>Domicilios cobrados</td>
                    <td>{cop(cash?.delivery_cash || 0)}</td>
                    <td>{cop(cash?.delivery_online || 0)}</td>
                    <td>{cop(cash?.delivery_total || 0)}</td>
                  </tr>
                  <tr>
                    <th>Total recaudado</th>
                    <th>{cop(cash?.collected_cash || 0)}</th>
                    <th>{cop(cash?.collected_online || 0)}</th>
                    <th>{cop((cash?.collected_cash || 0) + (cash?.collected_online || 0))}</th>
                  </tr>
                  <tr><td>Gastos de insumos</td><td colSpan={3}>{cop(cash?.supplies_total || 0)}</td></tr>
                  <tr><td>Pagos a trabajadores</td><td colSpan={3}>{cop(cash?.workers_total || 0)}</td></tr>
                  <tr><td>Otros gastos</td><td colSpan={3}>{cop(cash?.other_total || 0)}</td></tr>
                  <tr><th>Total gastos</th><th colSpan={3}>{cop(cash?.expenses_total || 0)}</th></tr>
                </tbody>
              </table>
              </div>

              <div className="stats-row" style={{ flexWrap: 'wrap', marginTop: 10 }}>
                <span>💰 Saldo disponible: <b>{cop(cash?.balance_total || 0)}</b></span>
                <span>📈 Ganancia neta: <b>{cop(cash?.net_profit || 0)}</b></span>
              </div>
              <p style={{ fontSize: 12, color: 'var(--muted)' }}>
                Saldo disponible = base + ingresos + ventas + domicilios − gastos.
                La ganancia neta resta los gastos solo a las ventas de productos; los domicilios
                siguen mostrándose aparte.
              </p>

              {error && <div className="login-error">{error}</div>}
              <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', flexWrap: 'wrap' }}>
                <button className="btn-xs ok" onClick={exportExcel} disabled={exporting} type="button">
                  {exporting ? 'Generando...' : '⬇️ Descargar Excel'}
                </button>
                <button className="btn-xs" onClick={() => setTab('movements')} type="button">
                  ➕ Agregar gasto
                </button>
                <button className="btn-xs" onClick={onClose} type="button">Cerrar</button>
              </div>
            </>
          )}
        </>
      )}
    </>
  );
}
