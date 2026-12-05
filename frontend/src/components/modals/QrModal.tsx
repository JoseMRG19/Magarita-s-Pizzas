import { useEffect, useState } from 'react';
import { QRCodeSVG } from 'qrcode.react';
import { api } from '../../api';

export function QrModal({ onClose }: { onClose: () => void }) {
  const defaultUrl = window.location.origin;
  const [url, setUrl] = useState(defaultUrl);
  const [loadingIp, setLoadingIp] = useState(true);
  const isLocal = /localhost|127\.0\.0\.1/i.test(url);

  useEffect(() => {
    api.getNetwork()
      .then((n) => {
        if (n?.url && /localhost|127\.0\.0\.1/i.test(defaultUrl)) {
          setUrl(n.url);
        }
      })
      .catch(() => {})
      .finally(() => setLoadingIp(false));
  }, [defaultUrl]);

  return (
    <>
      <h3>📱 Conectar desde otro dispositivo</h3>
      <p style={{ fontSize: 13, color: 'var(--muted)' }}>
        Escanea el código QR con el teléfono conectado a la misma red WiFi.
      </p>
      <div style={{ background: '#fff', padding: 16, borderRadius: 12, width: 220, margin: '12px auto', textAlign: 'center' }}>
        <QRCodeSVG value={url || window.location.origin} size={180} />
      </div>
      <input className="field" value={url} onChange={(e) => setUrl(e.target.value)} placeholder="Dirección de conexión" />
      {loadingIp && <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: 8 }}>Cargando enlace de conexión...</p>}
      {!loadingIp && isLocal && <p style={{ fontSize: 12, color: 'var(--muted)', marginTop: 8 }}>Si no conecta, verifica la WiFi o escribe la dirección manualmente.</p>}
      <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 10 }}><button className="btn-xs" onClick={onClose}>Cerrar</button></div>
    </>
  );
}
