import { useEffect, useState } from 'react';
import type { PrinterSettings } from '../../types';
import { api } from '../../api';

type Message = { kind: 'ok' | 'error'; text: string };

const SIMULATOR = 'SIMULADOR';

export function PrinterModal({ onClose }: { onClose: () => void }) {
  const [settings, setSettings] = useState<PrinterSettings | null>(null);
  const [name, setName] = useState('');
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [testing, setTesting] = useState(false);
  const [simulating, setSimulating] = useState(false);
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
  const simulator = clean.toUpperCase() === SIMULATOR;
  const notDetected =
    clean !== '' &&
    !simulator &&
    installed.length > 0 &&
    !installed.some((p) => p.toLowerCase() === clean.toLowerCase());

  const save = async (target = clean) => {
    if (!target || saving) return;
    setSaving(true);
    setMessage(null);
    try {
      const data = await api.setPrinterSettings(target);
      setSettings(data);
      setName(data.name);
      setMessage({
        kind: 'ok',
        text: target.toUpperCase() === SIMULATOR
          ? 'Modo prueba activo: las tirillas se guardarán en archivos en este PC.'
          : `Guardado. Los tickets se imprimirán en "${data.name}".`,
      });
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
      const res = await api.testPrinter(clean);
      setMessage({
        kind: 'ok',
        text: res.file
          ? `Tirilla de prueba guardada en: ${res.file}`
          : `Tirilla de prueba enviada a "${clean}".`,
      });
    } catch (e) {
      setMessage({ kind: 'error', text: e instanceof Error ? e.message : 'No se pudo imprimir la prueba.' });
    } finally {
      setTesting(false);
    }
  };

  // Sin impresora física: guarda la tirilla en un archivo y deja todo listo
  // para probar el flujo desde el teléfono.
  const simulate = async () => {
    if (simulating) return;
    setSimulating(true);
    setMessage(null);
    try {
      const data = await api.setPrinterSettings(SIMULATOR);
      setSettings(data);
      setName(data.name);
      const res = await api.testPrinter(SIMULATOR);
      setMessage({
        kind: 'ok',
        text: res.file
          ? `Modo prueba activo. Tirilla guardada en: ${res.file}`
          : 'Modo prueba activo: las tirillas se guardarán en archivos en este PC.',
      });
    } catch (e) {
      setMessage({ kind: 'error', text: e instanceof Error ? e.message : 'No se pudo activar el modo prueba.' });
    } finally {
      setSimulating(false);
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

          {simulator ? (
            <div style={{ fontSize: 12, color: '#1d6b34', background: '#e8f6ec', padding: '8px 10px', borderRadius: 8 }}>
              🧪 <b>Modo prueba activo.</b> No se necesita impresora física: cada tirilla se guarda
              como archivo <code>.txt</code> y <code>.escpos</code> en la carpeta <b>tickets</b>
              junto al programa. Sirve para probar desde el teléfono.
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
        <button className="btn-xs" onClick={simulate} disabled={simulating}>
          {simulating ? 'Activando...' : '🧪 Modo prueba (sin impresora)'}
        </button>
        <button className="btn-xs" onClick={test} disabled={!clean || testing || loading}>
          {testing ? 'Probando...' : '🧪 Probar impresión'}
        </button>
        <button className="btn-xs ok" onClick={() => save()} disabled={!clean || saving || loading}>
          {saving ? 'Guardando...' : '💾 Guardar'}
        </button>
      </div>
    </>
  );
}
