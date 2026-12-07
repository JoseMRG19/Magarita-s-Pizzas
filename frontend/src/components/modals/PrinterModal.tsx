import { useEffect, useState } from 'react';
import type { PrinterSettings } from '../../types';
import { api } from '../../api';

type Message = { kind: 'ok' | 'error'; text: string };

export function PrinterModal({ onClose }: { onClose: () => void }) {
  const [settings, setSettings] = useState<PrinterSettings | null>(null);
  const [name, setName] = useState('');
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [testing, setTesting] = useState(false);
  const [message, setMessage] = useState<Message | null>(null);

  useEffect(() => {
    let active = true;
    (async () => {
      try {
        const data = await api.getPrinterSettings();
        if (!active) return;
        setSettings(data);
        setName(data.name);
      } catch (e) {
        if (active) {
          setMessage({
            kind: 'error',
            text: e instanceof Error ? e.message : 'No se pudo cargar la configuración.',
          });
        }
      } finally {
        if (active) setLoading(false);
      }
    })();
    return () => {
      active = false;
    };
  }, []);

  const clean = name.trim();
  const installed = settings?.installed || [];
  const notDetected =
    clean !== '' &&
    installed.length > 0 &&
    !installed.some((p) => p.toLowerCase() === clean.toLowerCase());

  const save = async () => {
    if (!clean || saving) return;
    setSaving(true);
    setMessage(null);
    try {
      const data = await api.setPrinterSettings(clean);
      setSettings(data);
      setName(data.name);
      setMessage({ kind: 'ok', text: `Guardado. Los tickets se imprimirán en "${data.name}".` });
    } catch (e) {
      setMessage({ kind: 'error', text: e instanceof Error ? e.message : 'No se pudo guardar.' });
    } finally {
      setSaving(false);
    }
  };

  const test = async () => {
    if (!clean || testing) return;
    setTesting(true);
    setMessage(null);
    try {
      await api.testPrinter(clean);
      setMessage({ kind: 'ok', text: `Tirilla de prueba enviada a "${clean}".` });
    } catch (e) {
      setMessage({ kind: 'error', text: e instanceof Error ? e.message : 'No se pudo imprimir la prueba.' });
    } finally {
      setTesting(false);
    }
  };

  return (
    <>
      <h3>🖨️ Impresora térmica</h3>
      <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: -6 }}>
        Elige la impresora instalada en este PC. El nombre debe coincidir con el que muestra
        Windows en <b>Impresoras y escáneres</b>.
      </p>

      {loading ? (
        <p style={{ fontSize: 13, color: 'var(--muted)' }}>Cargando impresoras...</p>
      ) : (
        <div className="login-form">
          <div>
            <label>Impresora instalada en este PC</label>
            <input
              className="field"
              list="mp-printers"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="POS-80"
              autoComplete="off"
            />
            <datalist id="mp-printers">
              {installed.map((p) => (
                <option key={p} value={p} />
              ))}
            </datalist>
            <small style={{ display: 'block', marginTop: 4, fontSize: 11, color: 'var(--muted)' }}>
              {installed.length > 0
                ? `${installed.length} impresora(s) detectada(s) en Windows.`
                : 'Windows no reporta impresoras instaladas todavía.'}
            </small>
          </div>

          {notDetected ? (
            <div style={{ fontSize: 12, color: '#a12020' }}>
              ⚠️ Esa impresora no aparece en Windows. Revisa el nombre o instálala primero.
            </div>
          ) : null}

          {settings ? (
            <div style={{ fontSize: 11, color: 'var(--muted)' }}>
              Configuración actual: <b>{settings.name}</b> ({settings.source})
            </div>
          ) : null}
        </div>
      )}

      {message ? (
        <div
          role="status"
          style={{
            marginTop: 8,
            padding: '8px 10px',
            borderRadius: 8,
            fontSize: 13,
            background: message.kind === 'ok' ? '#e8f6ec' : '#fdecec',
            color: message.kind === 'ok' ? '#1d6b34' : '#a12020',
          }}
        >
          {message.kind === 'ok' ? '✅ ' : '⚠️ '}
          {message.text}
        </div>
      ) : null}

      <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', flexWrap: 'wrap', marginTop: 12 }}>
        <button className="btn-xs" onClick={onClose}>Cerrar</button>
        <button className="btn-xs" onClick={test} disabled={!clean || testing || loading}>
          {testing ? 'Probando...' : '🧪 Probar impresión'}
        </button>
        <button className="btn-xs ok" onClick={save} disabled={!clean || saving || loading}>
          {saving ? 'Guardando...' : '💾 Guardar'}
        </button>
      </div>
    </>
  );
}
