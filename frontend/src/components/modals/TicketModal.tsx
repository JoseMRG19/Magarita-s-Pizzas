import { useState } from 'react';
import type { Order } from '../../types';
import { api } from '../../api';
import { cop } from '../../utils/format';
import { displayItemSize } from '../../utils/extras';

export function TicketModal({ order: o, showBrowser = true, onClose }: { order: Order; showBrowser?: boolean; onClose: () => void }) {
  const [printing, setPrinting] = useState(false);
  const [message, setMessage] = useState<{ kind: 'ok' | 'error'; text: string } | null>(null);

  // Imprime en la térmica configurada del PC (sirve igual desde el teléfono).
  const handlePrint = async () => {
    if (printing) return;
    setPrinting(true);
    setMessage(null);
    try {
      const res = await api.printOrder(o.id);
      setMessage({
        kind: 'ok',
        text: res.file
          ? `Tirilla guardada en: ${res.file}`
          : `Tirilla enviada a ${res.printer}.`,
      });
    } catch (e) {
      setMessage({
        kind: 'error',
        text: e instanceof Error ? e.message : 'No se pudo imprimir.',
      });
    } finally {
      setPrinting(false);
    }
  };

  // Respaldo: abre el diálogo de impresión del navegador (PC con impresora normal).
  const handleBrowserPrint = () => {
    const itemsHtml = (o.items || []).map((i) => `
      <div class="row"><span>${i.qty}x ${i.name} (${displayItemSize(i.size)})</span><span>${cop(i.total)}</span></div>
      ${i.borde ? '<div>  + Borde de queso</div>' : ''}
    `).join('');
    const html = `<!doctype html><html><head><meta charset="utf-8"><title>Ticket #${String(o.id).padStart(4, '0')}</title>
      <style>
        body{font-family:"Courier New",monospace;padding:16px;color:#111}
        .ticket{width:280px;margin:0 auto;font-size:12px;line-height:1.35}
        .center{text-align:center} hr{border:0;border-top:1px dashed #333;margin:8px 0}
        .row{display:flex;justify-content:space-between}
        @media print{body{padding:0}.ticket{margin:0}}
      </style></head><body>
      <div class="ticket">
        <div class="center"><b>MARGARITA'S PIZZAS</b><br/>Sabanagrande, Atlántico<br/>PEDIDO #${String(o.id).padStart(4, '0')} · ${o.time}</div>
        <hr/>
        <div><b>Entrega:</b> ${o.delivery}</div>
        <div><b>Cliente:</b> ${o.client}</div>
        ${o.phone ? `<div><b>Tel:</b> ${o.phone}</div>` : ''}
        ${o.addr ? `<div><b>Dir/Nota:</b> ${o.addr}</div>` : ''}
        <div><b>Pago:</b> ${o.pay}</div>
        <hr/>
        ${itemsHtml}
        ${o.delivery === 'Domicilio' && o.delivery_fee ? `<hr/><div class="row"><span>Domicilio</span><span>${cop(o.delivery_fee)}</span></div>` : ''}
        <hr/>
        <div class="row" style="font-size:15px"><b>TOTAL</b><b>${cop(o.total)}</b></div>
        <hr/>
        <div class="center">¡Gracias por su compra!</div>
      </div>
      <script>window.onload=()=>{window.print();}</script>
      </body></html>`;
    const w = window.open('', '_blank', 'width=360,height=600');
    if (!w) return;
    w.document.write(html);
    w.document.close();
  };

  return (
    <>
      <h3>🖨️ Vista Previa Tirilla</h3>
      <div className="ticket-paper">
        <div className="center"><b>MARGARITA&apos;S PIZZAS</b><br />Sabanagrande, Atlántico<br />PEDIDO #{String(o.id).padStart(4, '0')} · {o.time}</div>
        <hr />
        <div><b>Entrega:</b> {o.delivery}</div>
        <div><b>Cliente:</b> {o.client}</div>
        {o.phone ? <div><b>Tel:</b> {o.phone}</div> : null}
        {o.addr ? <div><b>Dir/Nota:</b> {o.addr}</div> : null}
        <div><b>Pago:</b> {o.pay}</div>
        <hr />
        {(o.items || []).map((i, idx) => (
          <div key={idx}>
            <div className="row"><span>{i.qty}x {i.name} ({displayItemSize(i.size)})</span><span>{cop(i.total)}</span></div>
            {i.borde ? <div>  + Borde de queso</div> : null}
          </div>
        ))}
        {o.delivery === 'Domicilio' && o.delivery_fee ? (
          <>
            <hr />
            <div className="row"><span>Domicilio</span><span>{cop(o.delivery_fee)}</span></div>
          </>
        ) : null}
        <hr />
        <div className="row" style={{ fontSize: 15 }}><b>TOTAL</b><b>{cop(o.total)}</b></div>
        <hr />
        <div className="center">¡Gracias por su compra!</div>
      </div>

      {message ? (
        <div
          role="status"
          style={{
            margin: '8px 0 0',
            padding: '8px 10px',
            borderRadius: 8,
            fontSize: 13,
            background: message.kind === 'ok' ? '#e8f6ec' : '#fdecec',
            color: message.kind === 'ok' ? '#1d6b34' : '#a12020',
          }}
        >
          {message.kind === 'ok' ? '✅ ' : '⚠️ '}
          {message.text}
          {message.kind === 'error' ? (
            <div style={{ marginTop: 4, fontSize: 12, opacity: 0.85 }}>
              Revisa que la impresora esté encendida, con papel y con el mismo nombre configurado en el PC.
            </div>
          ) : null}
        </div>
      ) : null}

      <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', flexWrap: 'wrap' }}>
        <button className="btn-xs ok" onClick={handlePrint} disabled={printing}>
          {printing ? 'Imprimiendo...' : '🖨️ Imprimir'}
        </button>
        {showBrowser ? <button className="btn-xs" onClick={handleBrowserPrint}>Navegador</button> : null}
        <button className="btn-xs" onClick={onClose}>Cerrar</button>
      </div>
    </>
  );
}
