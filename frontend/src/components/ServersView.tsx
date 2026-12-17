import React, { useMemo, useState } from 'react';
import { api } from '../api/bridge';
import { getT } from '../i18n';
import type { AppState, ServerNode } from '../types';
import { formatBytes } from './ChainView';
import { CountryBadge } from './CountryBadge';
import { Icon } from './Icons';
import { parseCountryFromName } from '../utils/country';

interface ServersViewProps {
  state: AppState;
  chainLocked?: boolean;
  onStateChange: (s: AppState) => void;
  onNotify: (msg: string) => void;
}

export const ServersView: React.FC<ServersViewProps> = ({
  state,
  chainLocked = false,
  onStateChange,
  onNotify,
}) => {
  const t = getT(state.settings.language);
  const [search, setSearch] = useState('');
  const [subFilter, setSubFilter] = useState<string>('all');
  const [busy, setBusy] = useState(false);

  const [subDialog, setSubDialog] = useState(false);
  const [subName, setSubName] = useState('');
  const [subUrl, setSubUrl] = useState('');

  const [importDialog, setImportDialog] = useState(false);
  const [importText, setImportText] = useState('');

  const [manualDialog, setManualDialog] = useState(false);
  const [manualNode, setManualNode] = useState<Partial<ServerNode>>({
    name: '',
    protocol: 'vless',
    address: '',
    port: 443,
    uuid: '',
    password: '',
    method: 'aes-256-gcm',
    network: 'tcp',
    security: 'reality',
    sni: '',
    fingerprint: 'chrome',
    publicKey: '',
    shortId: '',
    flow: 'xtls-rprx-vision',
  });

  const subMap = useMemo(() => {
    const m = new Map<string, string>();
    for (const s of state.subscriptions) m.set(s.id, s.name);
    return m;
  }, [state.subscriptions]);

  const filteredNodes = useMemo(() => {
    const q = search.trim().toLowerCase();
    return state.nodes.filter((n) => {
      if (subFilter === 'manual' && n.subscriptionId) return false;
      if (subFilter !== 'all' && subFilter !== 'manual' && n.subscriptionId !== subFilter) return false;
      if (!q) return true;
      const country = parseCountryFromName(n.name);
      return (
        n.name.toLowerCase().includes(q) ||
        country.code.toLowerCase().includes(q) ||
        (country.label || '').toLowerCase().includes(q) ||
        n.address.toLowerCase().includes(q) ||
        n.protocol.toLowerCase().includes(q)
      );
    });
  }, [state.nodes, subFilter, search]);

  const handleAddSubscription = async () => {
    if (!subUrl.trim()) return;
    setBusy(true);
    try {
      const updated = await api.addSubscription(subName.trim(), subUrl.trim());
      onStateChange(updated);
      setSubDialog(false);
      setSubName('');
      setSubUrl('');
      onNotify('Подписка добавлена');
    } catch (e: any) {
      onNotify(e?.message || String(e));
    } finally {
      setBusy(false);
    }
  };

  const handleRefreshSub = async (id: string) => {
    setBusy(true);
    try {
      const updated = await api.refreshSubscription(id);
      onStateChange(updated);
      onNotify('Подписка обновлена');
    } catch (e: any) {
      onNotify(e?.message || String(e));
    } finally {
      setBusy(false);
    }
  };

  const handleRefreshAll = async () => {
    setBusy(true);
    try {
      const updated = await api.refreshAllSubscriptions();
      onStateChange(updated);
      onNotify('Все подписки обновлены');
    } catch (e: any) {
      onNotify(e?.message || String(e));
    } finally {
      setBusy(false);
    }
  };

  const handleDeleteSub = async (id: string) => {
    try {
      const updated = await api.deleteSubscription(id);
      onStateChange(updated);
      if (subFilter === id) setSubFilter('all');
      onNotify('Подписка удалена');
    } catch (e: any) {
      onNotify(e?.message || String(e));
    }
  };

  const handleImportLinks = async () => {
    if (!importText.trim()) return;
    setBusy(true);
    try {
      const count = await api.importLinks(importText);
      const updated = await api.getState();
      onStateChange(updated);
      setImportDialog(false);
      setImportText('');
      onNotify(`Импортировано серверов: ${count}`);
    } catch (e: any) {
      onNotify(e?.message || String(e));
    } finally {
      setBusy(false);
    }
  };

  const handlePasteClipboard = async () => {
    try {
      const text = await navigator.clipboard.readText();
      if (!text.trim()) {
        onNotify('Буфер обмена пуст');
        return;
      }
      const count = await api.importLinks(text);
      const updated = await api.getState();
      onStateChange(updated);
      onNotify(`Из буфера импортировано: ${count}`);
    } catch (e: any) {
      onNotify(e?.message || 'Не удалось прочитать буфер — используйте «Импорт ссылок»');
    }
  };

  const handleAddManual = async () => {
    if (!manualNode.address || !manualNode.port) return;
    try {
      const updated = await api.addManualNode({
        id: '',
        name: manualNode.name || '',
        protocol: manualNode.protocol || 'vless',
        address: manualNode.address.trim(),
        port: Number(manualNode.port),
        latencyMs: -1,
        uuid: manualNode.uuid?.trim(),
        password: manualNode.password?.trim(),
        method: manualNode.method?.trim(),
        network: manualNode.network,
        security: manualNode.security,
        sni: manualNode.sni?.trim(),
        fingerprint: manualNode.fingerprint?.trim(),
        publicKey: manualNode.publicKey?.trim(),
        shortId: manualNode.shortId?.trim(),
        flow: manualNode.flow?.trim(),
      });
      onStateChange(updated);
      setManualDialog(false);
      onNotify('Сервер добавлен');
    } catch (e: any) {
      onNotify(e?.message || String(e));
    }
  };

  const handlePingAll = async () => {
    setBusy(true);
    try {
      const updated = await api.pingAllNodes();
      onStateChange(updated);
      onNotify('Проверка задержки завершена');
    } catch (e: any) {
      onNotify(e?.message || String(e));
    } finally {
      setBusy(false);
    }
  };

  const handlePingOne = async (id: string) => {
    try {
      await api.pingNode(id);
      const updated = await api.getState();
      onStateChange(updated);
    } catch (e: any) {
      onNotify(e?.message || String(e));
    }
  };

  const handleToggleChain = async (id: string) => {
    if (chainLocked) {
      onNotify(t.chain.chainLockedHint);
      return;
    }
    try {
      const exists = state.activeChain.includes(id);
      if (exists) {
        const updated = await api.setActiveChain(state.activeChain.filter((x) => x !== id));
        onStateChange(updated);
        onNotify('Убран из цепочки');
      } else {
        const updated = await api.setActiveChain([...state.activeChain, id]);
        onStateChange(updated);
        onNotify(`Добавлен в цепочку (шаг #${updated.activeChain.length})`);
      }
    } catch (e: any) {
      onNotify(e?.message || String(e));
    }
  };

  const handleDeleteNode = async (id: string) => {
    if (chainLocked && state.activeChain.includes(id)) {
      onNotify(t.chain.chainLockedHint);
      return;
    }
    try {
      const updated = await api.deleteNode(id);
      onStateChange(updated);
    } catch (e: any) {
      onNotify(e?.message || String(e));
    }
  };

  return (
    <div className="page-container">
      <div className="page-header">
        <div>
          <h1 className="page-title">{t.servers.title}</h1>
          <p className="page-subtitle">{t.servers.subtitle}</p>
        </div>
        <div className="header-actions">
          <button type="button" className="btn btn-outlined" onClick={handlePasteClipboard} disabled={busy}>
            <Icon name="copy" size={17} />
            {t.servers.fromClipboard}
          </button>
          <button type="button" className="btn btn-outlined" onClick={() => setImportDialog(true)}>
            <Icon name="link" size={17} />
            {t.servers.importLinks}
          </button>
          <button type="button" className="btn btn-tonal" onClick={() => setManualDialog(true)}>
            <Icon name="add" size={17} />
            {t.servers.manual}
          </button>
          <button type="button" className="btn btn-filled" onClick={() => setSubDialog(true)}>
            <Icon name="add" size={17} />
            {t.servers.subscription}
          </button>
        </div>
      </div>

      {/* Subscriptions Section */}
      {state.subscriptions.length > 0 && (
        <section className="surface-card outlined">
          <div
            style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              marginBottom: 12,
            }}
          >
            <h2 className="section-title" style={{ margin: 0 }}>
              {t.servers.subscriptionsCount(state.subscriptions.length)}
            </h2>
            <button type="button" className="btn btn-text" onClick={handleRefreshAll} disabled={busy}>
              <Icon name="refresh" size={17} />
              {t.servers.refreshAll}
            </button>
          </div>

          <div className="md-list">
            {state.subscriptions.map((sub) => {
              const used = (sub.uploadBytes || 0) + (sub.downloadBytes || 0);
              const exp = sub.expireUnix
                ? new Date(sub.expireUnix * 1000).toLocaleDateString(
                    state.settings.language === 'en' ? 'en-US' : 'ru-RU',
                  )
                : null;
              return (
                <div key={sub.id} className="md-list-row">
                  <div className="hop-info">
                    <div className="hop-name">{sub.name}</div>
                    <div className="hop-sub">
                      <span className="tag">{t.servers.nodesTag(sub.nodeCount)}</span>
                      {sub.totalBytes ? (
                        <span>
                          {formatBytes(used)} / {formatBytes(sub.totalBytes)}
                        </span>
                      ) : null}
                      {exp ? <span>→ {exp}</span> : null}
                      {sub.lastError ? <span className="tag bad">{sub.lastError}</span> : null}
                    </div>
                  </div>
                  <button
                    type="button"
                    className="icon-btn"
                    onClick={() => handleRefreshSub(sub.id)}
                    disabled={busy}
                    aria-label={t.servers.refreshAll}
                  >
                    <Icon name="refresh" size={18} />
                  </button>
                  <button
                    type="button"
                    className="icon-btn danger"
                    disabled={
                      chainLocked &&
                      state.nodes.some((n) => n.subscriptionId === sub.id && state.activeChain.includes(n.id))
                    }
                    title={
                      chainLocked &&
                      state.nodes.some((n) => n.subscriptionId === sub.id && state.activeChain.includes(n.id))
                        ? t.chain.chainLockedHint
                        : undefined
                    }
                    onClick={() => handleDeleteSub(sub.id)}
                    aria-label="Delete"
                  >
                    <Icon name="delete" size={18} />
                  </button>
                </div>
              );
            })}
          </div>
        </section>
      )}

      {/* Search + Filter Chips + Ping All */}
      <div style={{ display: 'flex', gap: 12, alignItems: 'center', flexWrap: 'wrap' }}>
        <div className="search-box">
          <Icon name="search" size={18} />
          <input
            type="text"
            placeholder={t.chain.searchPlaceholder}
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </div>
        <button
          type="button"
          className="btn btn-outlined"
          disabled={busy || state.nodes.length === 0}
          onClick={handlePingAll}
        >
          <Icon name="speed" size={17} />
          {t.servers.pingAll}
        </button>
      </div>

      <div className="chip-row" role="group">
        <button
          type="button"
          className={`chip ${subFilter === 'all' ? 'selected' : ''}`}
          onClick={() => setSubFilter('all')}
        >
          {t.servers.all} ({state.nodes.length})
        </button>
        <button
          type="button"
          className={`chip ${subFilter === 'manual' ? 'selected' : ''}`}
          onClick={() => setSubFilter('manual')}
        >
          {t.servers.manualFilter} ({state.nodes.filter((n) => !n.subscriptionId).length})
        </button>
        {state.subscriptions.map((sub) => (
          <button
            key={sub.id}
            type="button"
            className={`chip ${subFilter === sub.id ? 'selected' : ''}`}
            onClick={() => setSubFilter(sub.id)}
          >
            {sub.name} ({sub.nodeCount})
          </button>
        ))}
      </div>

      {/* Nodes List */}
      {filteredNodes.length === 0 ? (
        <div className="empty-state">
          <Icon name="servers" size={32} />
          <strong>{t.servers.emptyTitle}</strong>
          <p className="field-helper" style={{ margin: 0 }}>
            {t.servers.emptySub}
          </p>
        </div>
      ) : (
        <div className="md-list">
          {filteredNodes.map((node) => {
            const chainIdx = state.activeChain.indexOf(node.id);
            const inChain = chainIdx !== -1;
            const { cleanName } = parseCountryFromName(node.name);
            return (
              <div key={node.id} className="md-list-row">
                <CountryBadge name={node.name} protocol={node.protocol} />
                <div className="hop-info">
                  <div className="hop-name">{cleanName}</div>
                  <div className="hop-sub">
                    <span className="tag">{node.protocol}</span>
                    {node.network && <span className="tag">{node.network}</span>}
                    {node.security && node.security !== 'none' && (
                      <span className="tag">{node.security}</span>
                    )}
                    <span>
                      {node.address}:{node.port}
                    </span>
                    {node.subscriptionId && subMap.get(node.subscriptionId) && (
                      <span>· {subMap.get(node.subscriptionId)}</span>
                    )}
                    {node.latencyMs >= 0 && (
                      <span className={`tag ${node.latencyMs < 250 ? 'ok' : ''}`}>
                        {node.latencyMs} {t.chain.ms}
                      </span>
                    )}
                  </div>
                </div>

                <button
                  type="button"
                  className={`btn ${inChain ? 'btn-outlined' : 'btn-tonal'}`}
                  disabled={chainLocked}
                  title={chainLocked ? t.chain.chainLockedHint : undefined}
                  onClick={() => handleToggleChain(node.id)}
                >
                  <Icon name={inChain ? 'close' : 'add'} size={16} />
                  {inChain ? t.servers.removeFromChain(chainIdx + 1) : t.servers.inChain}
                </button>
                <button
                  type="button"
                  className="icon-btn"
                  onClick={() => handlePingOne(node.id)}
                  aria-label="Измерить пинг"
                  title="Проверить TCP-пинг"
                >
                  <Icon name="speed" size={18} />
                </button>
                <button
                  type="button"
                  className="icon-btn danger"
                  disabled={chainLocked && inChain}
                  onClick={() => handleDeleteNode(node.id)}
                  aria-label="Удалить сервер"
                  title={chainLocked && inChain ? t.chain.chainLockedHint : 'Удалить сервер'}
                >
                  <Icon name="delete" size={18} />
                </button>
              </div>
            );
          })}
        </div>
      )}

      {/* Add Subscription Dialog */}
      {subDialog && (
        <div className="dialog-backdrop" onClick={() => setSubDialog(false)}>
          <div className="dialog" role="dialog" aria-modal="true" onClick={(e) => e.stopPropagation()}>
            <div className="dialog-head">Добавить подписку</div>
            <div className="dialog-body">
              <div className="field">
                <label className="field-label" htmlFor="sub-name">
                  Название (необязательно)
                </label>
                <input
                  id="sub-name"
                  className="input"
                  placeholder="Определится автоматически, если пусто"
                  value={subName}
                  onChange={(e) => setSubName(e.target.value)}
                />
              </div>
              <div className="field">
                <label className="field-label" htmlFor="sub-url">
                  URL подписки
                </label>
                <input
                  id="sub-url"
                  className="input"
                  placeholder="https://example.com/sub/..."
                  value={subUrl}
                  onChange={(e) => setSubUrl(e.target.value)}
                  autoFocus
                />
                <span className="field-helper">
                  Поддерживаются Base64-подписки, списки URI и Clash/Mihomo YAML.
                </span>
              </div>
            </div>
            <div className="dialog-foot">
              <button type="button" className="btn btn-text" onClick={() => setSubDialog(false)}>
                Отмена
              </button>
              <button
                type="button"
                className="btn btn-filled"
                disabled={busy || !subUrl.trim()}
                onClick={handleAddSubscription}
              >
                {busy ? 'Загрузка…' : 'Добавить'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Import Links Dialog */}
      {importDialog && (
        <div className="dialog-backdrop" onClick={() => setImportDialog(false)}>
          <div className="dialog" role="dialog" aria-modal="true" onClick={(e) => e.stopPropagation()}>
            <div className="dialog-head">Импорт ссылок или конфига</div>
            <div className="dialog-body">
              <div className="field">
                <label className="field-label" htmlFor="import-ta">
                  Вставьте ссылки (по одной на строку), Base64 или Clash YAML
                </label>
                <textarea
                  id="import-ta"
                  className="textarea"
                  rows={6}
                  placeholder="vless://...&#10;vmess://...&#10;trojan://...&#10;ss://..."
                  value={importText}
                  onChange={(e) => setImportText(e.target.value)}
                  autoFocus
                />
              </div>
            </div>
            <div className="dialog-foot">
              <button type="button" className="btn btn-text" onClick={() => setImportDialog(false)}>
                Отмена
              </button>
              <button
                type="button"
                className="btn btn-filled"
                disabled={busy || !importText.trim()}
                onClick={handleImportLinks}
              >
                Импортировать
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Manual Server Dialog */}
      {manualDialog && (
        <div className="dialog-backdrop" onClick={() => setManualDialog(false)}>
          <div className="dialog" role="dialog" aria-modal="true" onClick={(e) => e.stopPropagation()}>
            <div className="dialog-head">Добавить сервер вручную</div>
            <div className="dialog-body">
              <div className="grid-2">
                <div className="field">
                  <label className="field-label">Название</label>
                  <input
                    className="input"
                    placeholder="Мой VPS"
                    value={manualNode.name || ''}
                    onChange={(e) => setManualNode({ ...manualNode, name: e.target.value })}
                  />
                </div>
                <div className="field">
                  <label className="field-label">Протокол</label>
                  <select
                    className="select"
                    value={manualNode.protocol}
                    onChange={(e) => {
                      const p = e.target.value;
                      const defaultSec =
                        p === 'vless' ? 'reality' : p === 'trojan' || p === 'vmess' ? 'tls' : 'none';
                      setManualNode({ ...manualNode, protocol: p, security: defaultSec });
                    }}
                  >
                    <option value="vless">VLESS</option>
                    <option value="vmess">VMess</option>
                    <option value="trojan">Trojan</option>
                    <option value="shadowsocks">Shadowsocks</option>
                    <option value="socks">SOCKS5</option>
                    <option value="http">HTTP/HTTPS</option>
                  </select>
                </div>
              </div>
              <div className="grid-2">
                <div className="field">
                  <label className="field-label">Адрес (IP или домен)</label>
                  <input
                    className="input"
                    placeholder="1.2.3.4"
                    value={manualNode.address || ''}
                    onChange={(e) => setManualNode({ ...manualNode, address: e.target.value })}
                  />
                </div>
                <div className="field">
                  <label className="field-label">Порт</label>
                  <input
                    className="input"
                    type="number"
                    value={manualNode.port || 443}
                    onChange={(e) => setManualNode({ ...manualNode, port: Number(e.target.value) })}
                  />
                </div>
              </div>
              {(manualNode.protocol === 'vless' || manualNode.protocol === 'vmess') && (
                <div className="field">
                  <label className="field-label">UUID</label>
                  <input
                    className="input"
                    placeholder="b831381d-6324-4d53-ad4f-8cda48b30811"
                    value={manualNode.uuid || ''}
                    onChange={(e) => setManualNode({ ...manualNode, uuid: e.target.value })}
                  />
                </div>
              )}
              {(manualNode.protocol === 'trojan' ||
                manualNode.protocol === 'shadowsocks' ||
                manualNode.protocol === 'socks' ||
                manualNode.protocol === 'http') && (
                <div className="field">
                  <label className="field-label">Пароль</label>
                  <input
                    className="input"
                    type="password"
                    value={manualNode.password || ''}
                    onChange={(e) => setManualNode({ ...manualNode, password: e.target.value })}
                  />
                </div>
              )}
              <div className="grid-2">
                <div className="field">
                  <label className="field-label">Транспорт</label>
                  <select
                    className="select"
                    value={manualNode.network || 'tcp'}
                    onChange={(e) => setManualNode({ ...manualNode, network: e.target.value })}
                  >
                    <option value="tcp">TCP</option>
                    <option value="ws">WebSocket</option>
                    <option value="grpc">gRPC</option>
                    <option value="xhttp">XHTTP</option>
                    <option value="httpupgrade">HTTPUpgrade</option>
                  </select>
                </div>
                <div className="field">
                  <label className="field-label">Безопасность</label>
                  <select
                    className="select"
                    value={manualNode.security || 'none'}
                    onChange={(e) => setManualNode({ ...manualNode, security: e.target.value })}
                  >
                    <option value="reality">REALITY</option>
                    <option value="tls">TLS</option>
                    <option value="none">Без шифрования</option>
                  </select>
                </div>
              </div>
              {manualNode.security === 'reality' && (
                <div className="grid-2">
                  <div className="field">
                    <label className="field-label">SNI</label>
                    <input
                      className="input"
                      placeholder="www.microsoft.com"
                      value={manualNode.sni || ''}
                      onChange={(e) => setManualNode({ ...manualNode, sni: e.target.value })}
                    />
                  </div>
                  <div className="field">
                    <label className="field-label">Public Key (pbk)</label>
                    <input
                      className="input"
                      value={manualNode.publicKey || ''}
                      onChange={(e) => setManualNode({ ...manualNode, publicKey: e.target.value })}
                    />
                  </div>
                </div>
              )}
            </div>
            <div className="dialog-foot">
              <button type="button" className="btn btn-text" onClick={() => setManualDialog(false)}>
                Отмена
              </button>
              <button
                type="button"
                className="btn btn-filled"
                disabled={!manualNode.address || !manualNode.port}
                onClick={handleAddManual}
              >
                Добавить
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
