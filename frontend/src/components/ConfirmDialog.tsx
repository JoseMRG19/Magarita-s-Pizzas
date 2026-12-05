type Props = {
  title: string;
  text: string;
  confirmLabel: string;
  danger?: boolean;
  onCancel: () => void;
  onConfirm: () => void;
  busy?: boolean;
};

export function ConfirmDialog({ title, text, confirmLabel, danger, onCancel, onConfirm, busy }: Props) {
  return (
    <div className="confirm-overlay" role="dialog" aria-modal="true">
      <div className="confirm-box">
        <h4>{title}</h4>
        <p>{text}</p>
        <div className="confirm-actions">
          <button className="btn-xs" onClick={onCancel} disabled={busy}>Cancelar</button>
          <button className="btn-xs ok" style={danger ? { background: '#7a1b1b', borderColor: '#a33' } : undefined} onClick={onConfirm} disabled={busy}>{confirmLabel}</button>
        </div>
      </div>
    </div>
  );
}
