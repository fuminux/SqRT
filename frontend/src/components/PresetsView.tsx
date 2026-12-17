import React, { useMemo, useState } from 'react';
import { api } from '../api/bridge';
import { getT } from '../i18n';
import type { AppState, ChainPreset, ServerNode } from '../types';
import { Icon } from './Icons';

interface PresetsViewProps {
  state: AppState;
  chainLocked?: boolean;
  onStateChange: (s: AppState) => void;
  onNotify: (msg: string) => void;
  onNavigateChain: () => void;
}

export const PresetsView: React.FC<PresetsViewProps> = ({
  state,
  chainLocked = false,
  onStateChange,
  onNotify,
  onNavigateChain,
}) => {
  const t = getT(state.settings.language);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editing, setEditing] = useState<ChainPreset | null>(null);
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [tunnelMode, setTunnelMode] = useState<'tun' | 'systemproxy' | 'mixed'>('tun');
  const [hopIds, setHopIds] = useState<string[]>([]);
  const [addNodeId, setAddNodeId] = useState('');

  const nodeMap = useMemo(() => {
    const m = new Map<string, ServerNode>();
    for (const n of state.nodes) m.set(n.id, n);
    return m;
  }, [state.nodes]);

  const openNewFromCurrent = () => {
    setEditing(null);
    setName('');
    setDescription('');
    setTunnelMode(state.settings.tunnelMode);
    setHopIds([...state.activeChain]);
    setAddNodeId(state.nodes[0]?.id || '');
    setDialogOpen(true);
  };

  const openEdit = (p: ChainPreset) => {
    setEditing(p);
    setName(p.name);
    setDescription(p.description || '');
    setTunnelMode(p.tunnelMode || 'tun');
    setHopIds([...p.hopIds]);
    setAddNodeId(state.nodes[0]?.id || '');
    setDialogOpen(true);
  };

  const handleSave = async () => {
    if (!name.trim()) return;
    try {
      const updated = await api.savePreset({
        id: editing?.id || '',
        name: name.trim(),
        description: description.trim(),
        hopIds,
        tunnelMode,
        routing: editing?.routing || state.routing,
      });
      onStateChange(updated);
      setDialogOpen(false);
      onNotify(editing ? 'Пресет обновлён' : 'Пресет создан');
    } catch (e: any) {
      onNotify(e?.message || String(e));
    }
  };

  const handleApply = async (id: string, connectAfter: boolean) => {
    try {
      const updated = await api.applyPreset(id);
      onStateChange(updated);
      if (connectAfter) {
        await api.connect();
        onNotify('Пресет активирован и подключён');
      } else {
        onNotify('Пресет загружен в активную цепочку');
        onNavigateChain();
      }
    } catch (e: any) {
      onNotify(e?.message || String(e));
    }
  };

  const handleDuplicate = async (p: ChainPreset) => {
    try {
      const updated = await api.savePreset({
        ...p,
        id: '',
        name: `${p.name} (копия)`,
      });
      onStateChange(updated);
      onNotify('Пресет дублирован');
    } catch (e: any) {
      onNotify(e?.message || String(e));
    }
  };

  const handleDelete = async (id: string) => {
    try {
      const updated = await api.deletePreset(id);
      onStateChange(updated);
      onNotify('Пресет удалён');
    } catch (e: any) {
      onNotify(e?.message || String(e));
    }
  };

  return (
    <div className="page-container">
      <div className="page-header">
        <div>
          <h1 className="page-title">{t.presets.title}</h1>
          <p className="page-subtitle">{t.presets.subtitle}</p>
        </div>
        <button type="button" className="btn btn-filled" onClick={openNewFromCurrent}>
          <Icon name="add" size={18} />
          {t.presets.create}
        </button>
      </div>

      {state.presets.length === 0 ? (
        <div className="empty-state">
          <Icon name="presets" size={32} />
          <strong>{t.presets.emptyTitle}</strong>
          <p className="field-helper" style={{ margin: 0 }}>
            {t.presets.emptySub}
          </p>
          <button type="button" className="btn btn-tonal" onClick={openNewFromCurrent}>
            {t.presets.create}
          </button>
        </div>
      ) : (
        <div className="preset-grid">
          {state.presets.map((p) => {
            const active = state.settings.activePresetId === p.id;
            const hopNames = p.hopIds
              .map((id) => nodeMap.get(id)?.name || '?')
              .join(' → ');
            return (
              <article
                key={p.id}
                className="surface-card outlined"
                style={{
                  borderColor: active ? 'var(--md-sys-color-primary)' : undefined,
                  display: 'flex',
                  flexDirection: 'column',
                  gap: 12,
                }}
              >
                <div style={{ display: 'flex', justifyContent: 'space-between', gap: 8 }}>
                  <div style={{ minWidth: 0 }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <h2 className="section-title" style={{ margin: 0 }}>
                        {p.name}
                      </h2>
                      {active && <span className="tag ok">{t.presets.active}</span>}
                    </div>
                    {p.description && (
                      <p className="field-helper" style={{ margin: '4px 0 0' }}>
                        {p.description}
                      </p>
                    )}
                  </div>
                  <div style={{ display: 'flex', gap: 2 }}>
                    <button
                      type="button"
                      className="icon-btn"
                      onClick={() => handleDuplicate(p)}
                      aria-label="Duplicate"
                    >
                      <Icon name="duplicate" size={17} />
                    </button>
                    <button
                      type="button"
                      className="icon-btn danger"
                      onClick={() => handleDelete(p.id)}
                      aria-label="Delete"
                    >
                      <Icon name="delete" size={17} />
                    </button>
                  </div>
                </div>

                <div className="hop-sub">
                  <span className="tag">{t.presets.hops(p.hopIds.length)}</span>
                  <span className="tag">{p.tunnelMode}</span>
                  <span className="tag">{p.routing?.mode || 'rules'}</span>
                </div>

                <div
                  style={{
                    fontSize: 13,
                    color: 'var(--md-sys-color-on-surface-variant)',
                    background: 'var(--md-sys-color-surface-container)',
                    padding: '8px 10px',
                    borderRadius: 'var(--md-sys-shape-corner-sm)',
                    lineHeight: 1.4,
                  }}
                >
                  {hopNames || '—'}
                </div>

                <div style={{ display: 'flex', gap: 8, marginTop: 'auto', flexWrap: 'wrap' }}>
                  <button
                    type="button"
                    className="btn btn-filled"
                    style={{ flex: 1 }}
                    disabled={chainLocked}
                    title={chainLocked ? t.chain.chainLockedHint : undefined}
                    onClick={() => handleApply(p.id, true)}
                  >
                    <Icon name="play" size={17} />
                    {t.presets.connect}
                  </button>
                  <button
                    type="button"
                    className="btn btn-outlined"
                    disabled={chainLocked}
                    title={chainLocked ? t.chain.chainLockedHint : undefined}
                    onClick={() => handleApply(p.id, false)}
                  >
                    {t.presets.select}
                  </button>
                  <button type="button" className="btn btn-text" onClick={() => openEdit(p)}>
                    {t.presets.edit}
                  </button>
                </div>
              </article>
            );
          })}
        </div>
      )}

      {dialogOpen && (
        <div className="dialog-backdrop" onClick={() => setDialogOpen(false)}>
          <div className="dialog" role="dialog" aria-modal="true" onClick={(e) => e.stopPropagation()}>
            <div className="dialog-head">{editing ? 'Редактировать пресет' : 'Новый пресет'}</div>
            <div className="dialog-body">
              <div className="field">
                <label className="field-label">Название</label>
                <input
                  className="input"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="Например: Работа · 2 узла + Обход РФ"
                  autoFocus
                />
              </div>
              <div className="field">
                <label className="field-label">Описание</label>
                <input
                  className="input"
                  value={description}
                  onChange={(e) => setDescription(e.target.value)}
                  placeholder="Необязательно"
                />
              </div>
              <div className="field">
                <label className="field-label">Режим подключения к системе</label>
                <select
                  className="select"
                  value={tunnelMode}
                  onChange={(e) => setTunnelMode(e.target.value as any)}
                >
                  <option value="tun">TUN-адаптер (Wintun)</option>
                  <option value="systemproxy">Системный прокси</option>
                  <option value="mixed">TUN + Системный прокси</option>
                </select>
              </div>
              <div className="field">
                <label className="field-label">Узлы цепочки ({hopIds.length})</label>
                <div style={{ display: 'flex', gap: 8 }}>
                  <select
                    className="select"
                    value={addNodeId}
                    onChange={(e) => setAddNodeId(e.target.value)}
                  >
                    {state.nodes.map((n) => (
                      <option key={n.id} value={n.id}>
                        {n.name} ({n.protocol})
                      </option>
                    ))}
                  </select>
                  <button
                    type="button"
                    className="btn btn-tonal"
                    disabled={!addNodeId}
                    onClick={() => addNodeId && setHopIds([...hopIds, addNodeId])}
                  >
                    Добавить
                  </button>
                </div>
                {hopIds.length > 0 && (
                  <div className="md-list" style={{ marginTop: 8 }}>
                    {hopIds.map((hid, i) => (
                      <div key={`${hid}-${i}`} className="md-list-row" style={{ padding: '8px 12px' }}>
                        <span className="hop-index" style={{ width: 24, height: 24, fontSize: 12 }}>
                          {i + 1}
                        </span>
                        <span className="hop-name" style={{ flex: 1 }}>
                          {nodeMap.get(hid)?.name || hid}
                        </span>
                        <button
                          type="button"
                          className="icon-btn danger"
                          onClick={() => setHopIds(hopIds.filter((_, idx) => idx !== i))}
                          aria-label="Удалить узел из пресета"
                        >
                          <Icon name="close" size={16} />
                        </button>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            </div>
            <div className="dialog-foot">
              <button type="button" className="btn btn-text" onClick={() => setDialogOpen(false)}>
                Отмена
              </button>
              <button
                type="button"
                className="btn btn-filled"
                disabled={!name.trim()}
                onClick={handleSave}
              >
                Сохранить
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
