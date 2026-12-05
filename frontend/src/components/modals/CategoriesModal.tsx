import { useState } from 'react';
import type { Category } from '../../types';
import { api } from '../../api';
import { ConfirmDialog } from '../ConfirmDialog';

export function CategoriesModal({ categories, onClose, onSaved }: { categories: Category[]; onClose: () => void; onSaved: () => Promise<void> }) {
  const [name, setName] = useState('');
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState('');
  const [confirmCreate, setConfirmCreate] = useState<string | null>(null);
  const [confirmDelete, setConfirmDelete] = useState<Category | null>(null);

  const runCreate = async (trimmed: string) => {
    setSaving(true);
    setMessage('');
    try {
      await api.createCategory(trimmed);
      setName('');
      setMessage(`✅ Categoría "${trimmed}" creada`);
      await onSaved();
    } catch (e) {
      setMessage(e instanceof Error ? e.message : 'No se pudo crear la categoría');
    } finally {
      setSaving(false);
    }
  };

  const runDelete = async (category: Category) => {
    setSaving(true);
    setMessage('');
    try {
      await api.deleteCategory(category.id);
      setMessage(`✅ Categoría "${category.name}" eliminada`);
      await onSaved();
    } catch (e) {
      setMessage(e instanceof Error ? e.message : 'No se pudo eliminar la categoría');
    } finally {
      setSaving(false);
    }
  };

  const create = () => {
    const trimmed = name.trim();
    if (!trimmed) { setMessage('Escribe el nombre de la categoría.'); return; }
    setConfirmCreate(trimmed);
  };

  return (
    <>
      <h3>📁 Categorías</h3>
      <div className="login-form">
        <div>
          <label>Nueva categoría</label>
          <input className="field" value={name} onChange={(e) => setName(e.target.value)} placeholder="Ej: Hamburguesas" maxLength={40} />
        </div>
        <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
          <button className="btn-xs ok" onClick={create} disabled={saving || !name.trim()}>
            {saving ? 'Guardando...' : '➕ Crear categoría'}
          </button>
        </div>
        {message && <div className={message.startsWith('✅') ? 'login-error ok' : 'login-error'}>{message}</div>}

        <div>
          <label>Categorías existentes</label>
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', marginTop: 6 }}>
            {categories.length ? categories.map((c) => (
              <span key={c.id} className="status-pill status-ready" style={{ fontSize: 12, display: 'inline-flex', alignItems: 'center', gap: 8 }}>
                {c.name}
                <button
                  type="button"
                  onClick={() => setConfirmDelete(c)}
                  disabled={saving}
                  title={`Eliminar ${c.name}`}
                  style={{ border: 0, background: 'transparent', color: '#ff9b9b', cursor: 'pointer', fontWeight: 700 }}
                >
                  ✕
                </button>
              </span>
            )) : <span style={{ color: 'var(--muted)', fontSize: 13 }}>No hay categorías.</span>}
          </div>
          <div style={{ fontSize: 12, color: 'var(--muted)', marginTop: 8 }}>
            Solo se pueden eliminar categorías que no tengan productos.
          </div>
        </div>
      </div>
      <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 12 }}>
        <button className="btn-xs" onClick={onClose}>Cerrar</button>
      </div>

      {confirmCreate && (
        <ConfirmDialog
          title="Confirmar creación"
          text={`¿Deseas crear la categoría "${confirmCreate}"?`}
          confirmLabel="Sí, crear"
          onCancel={() => setConfirmCreate(null)}
          onConfirm={() => { const v = confirmCreate; setConfirmCreate(null); void runCreate(v); }}
          busy={saving}
        />
      )}

      {confirmDelete && (
        <ConfirmDialog
          title="Eliminar categoría"
          text={`¿Deseas eliminar la categoría "${confirmDelete.name}"?`}
          confirmLabel="Sí, eliminar"
          danger
          onCancel={() => setConfirmDelete(null)}
          onConfirm={() => { const c = confirmDelete; setConfirmDelete(null); void runDelete(c); }}
          busy={saving}
        />
      )}
    </>
  );
}
