import type { Order } from '../../types';
import { cop } from '../../utils/format';
import { displayItemSize } from '../../utils/extras';

export function TicketModal({ order: o, onClose }: { order: Order; onClose: () => void }) {
  const handlePrint = () => {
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
      <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
        <button className="btn-xs ok" onClick={handlePrint}>🖨️ Imprimir</button>
        <button className="btn-xs" onClick={onClose}>Cerrar</button>
      </div>
    </>
  );
}
