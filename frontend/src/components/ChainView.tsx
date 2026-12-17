import React, { useMemo, useState } from 'react';
import { api } from '../api/bridge';
import { getT } from '../i18n';
import type { AppState, ChainTestResult, ConnectionStatus, ServerNode } from '../types';
import { CountryBadge } from './CountryBadge';
import { Icon } from './Icons';
import { parseCountryFromName } from '../utils/country';

interface ChainViewProps {
  state: AppState;
  status: ConnectionStatus;
  onStateChange: (s: AppState) => void;
  onNotify: (msg: string) => void;
  onNavigateServers: () => void;
}

export function formatBytes(bytes: number): string {
  if (!bytes || bytes <= 0) return '0 Б';
  const units = ['Б', 'КБ', 'МБ', 'ГБ', 'ТБ'];
  const i = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1);
  return `${(bytes / Math.pow(1024, i)).toFixed(i === 0 ? 0 : 1)} ${units[i]}`;
}

export const ChainView: React.FC<ChainViewProps> = ({
  state,
  status,
  onStateChange,
  onNotify,
  onNavigateServers,
}) => {
  const [busyConnect, setBusyConnect] = useState(false);
  const [testingChain, setTestingChain] = useState(false);
  const [testResult, setTestResult] = useState<ChainTestResult | null>(null);
  const [pickerOpen, setPickerOpen] = useState(false);
  const [pickerSearch, setPickerSearch] = useState('');
  const [presetDialogOpen, setPresetDialogOpen] = useState(false);
  const [presetName, setPresetName] = useState('');
  const [presetDesc, setPresetDesc] = useState('');

  const nodeMap = useMemo(() => {
    const m = new Map<string, ServerNode>();
    for (const n of state.nodes) m.set(n.id, n);
    return m;
  }, [state.nodes]);

  const chainNodes = useMemo(
    () => state.activeChain.map((id) => nodeMap.get(id)).filter((x): x is ServerNode => !!x),
    [state.activeChain, nodeMap],
  );

  const isConnected = status.state === 'connected';
  const isConnecting = status.state === 'connecting' || busyConnect;
  const isChainLocked = isConnected || isConnecting;
  const needAdminForTun =
    (state.settings.tunnelMode === 'tun' || state.settings.tunnelMode === 'mixed') &&
    !status.isElevated;

  const handleToggleConnect = async () => {
    setBusyConnect(true);
    try {
      if (isConnected) {
        await api.disconnect();
        onNotify('Отключено');
      } else {
        await api.connect();
        onNotify(`Подключено (${chainNodes.length} узел/узлов)`);
      }
    } catch (e: any) {
      onNotify(e?.message || String(e));
    } finally {
      setBusyConnect(false);
    }
  };

  const updateChain = async (nextIds: string[]) => {
    if (isChainLocked) {
      onNotify(t.chain.chainLockedHint);
      return;
    }
    try {
      const updated = await api.setActiveChain(nextIds);
      onStateChange(updated);
      setTestResult(null);
    } catch (e: any) {
      onNotify(e?.message || String(e));
    }
  };

  const moveHop = (index: number, delta: number) => {
    const target = index + delta;
    if (target < 0 || target >= state.activeChain.length) return;
    const next = [...state.activeChain];
    [next[index], next[target]] = [next[target], next[index]];
    updateChain(next);
  };

  const removeHop = (index: number) => {
    const next = state.activeChain.filter((_, i) => i !== index);
    updateChain(next);
  };

  const toggleHopInPicker = (nodeId: string) => {
    if (state.activeChain.includes(nodeId)) {
      updateChain(state.activeChain.filter((id) => id !== nodeId));
    } else {
      updateChain([...state.activeChain, nodeId]);
      setPickerOpen(false);
      setPickerSearch('');
    }
  };

  const handleTestChain = async () => {
    setTestingChain(true);
    setTestResult(null);
    try {
      const res = await api.testCurrentChain();
      setTestResult(res);
    } catch (e: any) {
      setTestResult({ success: false, latencyMs: -1, error: e?.message || String(e) });
    } finally {
      setTestingChain(false);
    }
  };

  const handleSavePreset = async () => {
    if (!presetName.trim()) return;
    try {
      const updated = await api.savePreset({
        id: '',
        name: presetName.trim(),
        description: presetDesc.trim(),
        hopIds: [...state.activeChain],
        tunnelMode: state.settings.tunnelMode,
        routing: state.routing,
      });
      onStateChange(updated);
      setPresetDialogOpen(false);
      setPresetName('');
      setPresetDesc('');
      onNotify('Пресет сохранён');
    } catch (e: any) {
      onNotify(e?.message || String(e));
    }
  };

  const handleSwitchToProxy = async () => {
    const updated = await api.saveSettings({
      ...state.settings,
      tunnelMode: 'systemproxy',
    });
    onStateChange(updated);
    onNotify('Включён режим системного прокси (без прав администратора)');
  };

  const handleApplyPreset = async (id: string) => {
    if (!id) return;
    try {
      const updated = await api.applyPreset(id);
      onStateChange(updated);
      setTestResult(null);
      onNotify('Пресет применён');
    } catch (e: any) {
      onNotify(e?.message || String(e));
    }
  };

  const filteredPickerNodes = useMemo(() => {
    const q = pickerSearch.trim().toLowerCase();
    if (!q) return state.nodes;
    return state.nodes.filter((n) => {
      const country = parseCountryFromName(n.name);
      return (
        n.name.toLowerCase().includes(q) ||
        country.code.toLowerCase().includes(q) ||
        (country.label || '').toLowerCase().includes(q) ||
        n.address.toLowerCase().includes(q) ||
        n.protocol.toLowerCase().includes(q)
      );
    });
  }, [state.nodes, pickerSearch]);

  const lang = state.settings.language === 'en' ? 'en' : 'ru';
  const t = getT(lang);

  const tunnelLabel =
    state.settings.tunnelMode === 'tun'
      ? `TUN (${state.settings.tunName || 'SqRT'})`
      : state.settings.tunnelMode === 'mixed'
        ? t.settings.mixedMode
        : `${t.settings.proxyMode} (127.0.0.1:${state.settings.httpPort})`;

  const routingLabel =
    state.routing.mode === 'rules'
      ? t.routing.modeRules
      : state.routing.mode === 'global'
        ? t.routing.modeGlobal
        : t.routing.modeDirect;

  return (
    <div className="page-container">
      <div className="page-header">
        <div>
          <h1 className="page-title">{t.chain.title}</h1>
          <p className="page-subtitle">{t.chain.subtitle}</p>
        </div>

        <div className="header-actions">
          {state.presets.length > 0 && (
            <select
              className="select"
              style={{ width: 210 }}
              aria-label={t.chain.quickPreset}
              disabled={isChainLocked}
              title={isChainLocked ? t.chain.chainLockedHint : undefined}
              value={state.settings.activePresetId || ''}
              onChange={(e) => handleApplyPreset(e.target.value)}
            >
              <option value="">{t.chain.quickPreset}</option>
              {state.presets.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name} ({p.hopIds.length} {t.chain.hopsCount(p.hopIds.length)})
                </option>
              ))}
            </select>
          )}
        </div>
      </div>

      {needAdminForTun && (
        <div className="banner" role="alert">
          <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <Icon name="warning" size={20} />
            <span>{status.platform === 'linux' ? t.chain.adminWarnLinux : t.chain.adminWarn}</span>
          </div>
          <div style={{ display: 'flex', gap: 8, flexShrink: 0 }}>
            <button type="button" className="btn btn-outlined" onClick={handleSwitchToProxy}>
              {t.chain.useProxyBtn}
            </button>
            <button type="button" className="btn btn-filled" onClick={() => api.relaunchAsAdmin()}>
              {status.platform === 'linux' ? t.chain.relaunchAdminBtnLinux : t.chain.relaunchAdminBtn}
            </button>
          </div>
        </div>
      )}

      {status.error && (
        <div className="banner" role="alert">
          <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <Icon name="error" size={20} />
            <span>{status.error}</span>
          </div>
        </div>
      )}

      {/* Hero Connection Surface */}
      <section className={`hero-connect ${isConnected ? 'is-connected' : ''}`}>
        <div>
          <div className="hero-kicker">
            <Icon name="shield" size={16} />
            <span>
              {status.xrayVersion} · {tunnelLabel} · {routingLabel}
            </span>
          </div>
          <h2 className="hero-title">
            {isConnected
              ? t.chain.activeTitle(chainNodes.length)
              : isConnecting
                ? t.chain.connectingTitle
                : chainNodes.length > 0
                  ? t.chain.readyTitle(chainNodes.length)
                  : t.chain.emptyTitle}
          </h2>
          <div className="hero-meta">
            <span className="meta-stat">
              <Icon name="up" size={15} />
              {t.chain.upload}: {formatBytes(status.uplinkBps)}/s ({formatBytes(status.uplinkBytes)})
            </span>
            <span className="meta-stat">
              <Icon name="down" size={15} />
              {t.chain.download}: {formatBytes(status.downlinkBps)}/s ({formatBytes(status.downlinkBytes)})
            </span>
          </div>
        </div>

        <div className="hero-actions">
          <button
            type="button"
            className={`btn power-cta ${isConnected ? 'btn-danger' : 'btn-filled'}`}
            disabled={isConnecting || (!isConnected && chainNodes.length === 0 && state.routing.mode !== 'direct')}
            onClick={handleToggleConnect}
          >
            <Icon name="power" size={20} />
            {isConnected ? t.chain.disconnect : isConnecting ? t.status.connecting : t.chain.connect}
          </button>
          {isChainLocked && <span className="field-helper">{t.chain.chainLockedHint}</span>}
        </div>
      </section>

      {/* Chain Builder Section */}
      <section className="surface-card outlined">
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 12,
            marginBottom: 16,
            flexWrap: 'wrap',
          }}
        >
          <div>
            <h3 className="section-title" style={{ margin: 0 }}>
              {t.chain.routeHeader(chainNodes.length)}
            </h3>
            <p className="field-helper" style={{ margin: '4px 0 0' }}>
              {t.chain.routeDesc}
            </p>
          </div>

          <div className="header-actions">
            <button
              type="button"
              className="btn btn-outlined"
              disabled={chainNodes.length === 0 || testingChain}
              onClick={handleTestChain}
            >
              <Icon name="speed" size={18} />
              {testingChain ? t.chain.testing : t.chain.testChain}
            </button>
            <button
              type="button"
              className="btn btn-tonal"
              disabled={chainNodes.length === 0}
              onClick={() => setPresetDialogOpen(true)}
            >
              <Icon name="presets" size={18} />
              {t.chain.savePreset}
            </button>
            <button
              type="button"
              className="btn btn-filled"
              disabled={isChainLocked}
              title={isChainLocked ? t.chain.chainLockedHint : undefined}
              onClick={() => !isChainLocked && setPickerOpen(true)}
            >
              <Icon name="add" size={18} />
              {t.chain.addNode}
            </button>
          </div>
        </div>

        {testResult && (
          <div
            className={`banner ${testResult.success ? 'success' : ''}`}
            style={{ marginBottom: 14 }}
            role="status"
          >
            <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
              <Icon name={testResult.success ? 'check' : 'error'} size={18} />
              {testResult.success ? (
                <span>
                  {t.chain.chainWorks} <strong>{testResult.latencyMs} {t.chain.ms}</strong>
                  {testResult.exitIp ? (
                    <>
                      {' '}
                      · {t.chain.exitIp}: <strong className="selectable">{testResult.exitIp}</strong>
                    </>
                  ) : null}
                </span>
              ) : (
                <span>{testResult.error}</span>
              )}
            </div>
          </div>
        )}

        {chainNodes.length === 0 ? (
          <div className="empty-state">
            <Icon name="chain" size={32} />
            <div>
              <strong>{t.chain.emptyChainTitle}</strong>
              <p className="field-helper" style={{ marginTop: 4 }}>
                {state.nodes.length > 0
                  ? t.chain.emptyChainWithNodes
                  : t.chain.emptyChainNoNodes}
              </p>
            </div>
            {state.nodes.length > 0 ? (
              <button
                type="button"
                className="btn btn-filled"
                disabled={isChainLocked}
                title={isChainLocked ? t.chain.chainLockedHint : undefined}
                onClick={() => !isChainLocked && setPickerOpen(true)}
              >
                <Icon name="add" size={18} />
                {t.chain.pickFirstNode}
              </button>
            ) : (
              <button type="button" className="btn btn-filled" onClick={onNavigateServers}>
                {t.chain.goToServers}
              </button>
            )}
          </div>
        ) : (
          <div className="chain-flow">
            <div className="chain-endpoint">
              <Icon name="shield" size={18} />
              <span>{t.chain.yourPc} · {tunnelLabel}</span>
            </div>

            {chainNodes.map((node, idx) => {
              const isEntry = idx === 0;
              const isExit = idx === chainNodes.length - 1;
              const roleText =
                chainNodes.length === 1
                  ? t.chain.roleSingle
                  : isEntry
                    ? t.chain.roleEntry
                    : isExit
                      ? t.chain.roleExit
                      : t.chain.roleTransit(idx + 1);

              return (
                <React.Fragment key={`${node.id}-${idx}`}>
                  <div className="chain-connector">
                    <div className="chain-line" />
                    <span>
                      {idx === 0 ? t.chain.directConn : t.chain.hopConn(idx)}
                    </span>
                  </div>

                  <div className="hop-row">
                    <div className="hop-index" title={`Hop ${idx + 1}`}>
                      {idx + 1}
                    </div>
                    <CountryBadge name={node.name} protocol={node.protocol} />
                    <div className="hop-info">
                      <div className="hop-name">{parseCountryFromName(node.name).cleanName}</div>
                      <div className="hop-sub">
                        <span className="tag">{node.protocol}</span>
                        <span>{roleText}</span>
                        <span>
                          {node.address}:{node.port}
                        </span>
                        {node.security && node.security !== 'none' && (
                          <span className="tag">{node.security}</span>
                        )}
                        {node.latencyMs >= 0 && (
                          <span className={`tag ${node.latencyMs < 250 ? 'ok' : ''}`}>
                            {node.latencyMs} {t.chain.ms}
                          </span>
                        )}
                      </div>
                    </div>

                    <div style={{ display: 'flex', alignItems: 'center', gap: 2 }}>
                      <button
                        type="button"
                        className="icon-btn"
                        disabled={isChainLocked || idx === 0}
                        title={isChainLocked ? t.chain.chainLockedHint : undefined}
                        onClick={() => !isChainLocked && moveHop(idx, -1)}
                        aria-label="Move up"
                      >
                        <Icon name="up" size={18} />
                      </button>
                      <button
                        type="button"
                        className="icon-btn"
                        disabled={isChainLocked || idx === chainNodes.length - 1}
                        title={isChainLocked ? t.chain.chainLockedHint : undefined}
                        onClick={() => !isChainLocked && moveHop(idx, 1)}
                        aria-label="Move down"
                      >
                        <Icon name="down" size={18} />
                      </button>
                      <button
                        type="button"
                        className="icon-btn danger"
                        disabled={isChainLocked}
                        title={isChainLocked ? t.chain.chainLockedHint : undefined}
                        onClick={() => !isChainLocked && removeHop(idx)}
                        aria-label="Remove from chain"
                      >
                        <Icon name="delete" size={18} />
                      </button>
                    </div>
                  </div>
                </React.Fragment>
              );
            })}

            <div className="chain-connector">
              <div className="chain-line" />
              <span>{t.chain.toInternet}</span>
            </div>
            <div className="chain-endpoint">
              <Icon name="routing" size={18} />
              <span>{t.chain.internetExit(chainNodes.length)}</span>
            </div>
          </div>
        )}
      </section>

      {/* Node Picker Dialog */}
      {pickerOpen && (
        <div className="dialog-backdrop" onClick={() => setPickerOpen(false)}>
          <div
            className="dialog"
            role="dialog"
            aria-modal="true"
            aria-labelledby="picker-title"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="dialog-head" id="picker-title">
              {t.chain.pickerTitle(chainNodes.length + 1)}
            </div>
            <div className="dialog-body">
              <div className="search-box">
                <Icon name="search" size={18} />
                <input
                  type="text"
                  placeholder={t.chain.searchPlaceholder}
                  value={pickerSearch}
                  onChange={(e) => setPickerSearch(e.target.value)}
                  autoFocus
                />
              </div>

              {filteredPickerNodes.length === 0 ? (
                <div className="empty-state">
                  <span>{t.chain.nothingFound}</span>
                  <button
                    type="button"
                    className="btn btn-tonal"
                    onClick={() => {
                      setPickerOpen(false);
                      onNavigateServers();
                    }}
                  >
                    {t.chain.goToServers}
                  </button>
                </div>
              ) : (
                <div className="md-list" style={{ maxHeight: 360, overflowY: 'auto' }}>
                  {filteredPickerNodes.map((n) => {
                    const idx = state.activeChain.indexOf(n.id);
                    const inChain = idx !== -1;
                    return (
                      <div key={n.id} className="md-list-row">
                        <CountryBadge name={n.name} protocol={n.protocol} />
                        <div className="hop-info">
                          <div className="hop-name">{parseCountryFromName(n.name).cleanName}</div>
                          <div className="hop-sub">
                            <span className="tag">{n.protocol}</span>
                            <span>
                              {n.address}:{n.port}
                            </span>
                            {n.latencyMs >= 0 && <span className="tag ok">{n.latencyMs} {t.chain.ms}</span>}
                          </div>
                        </div>
                        <button
                          type="button"
                          className={`btn ${inChain ? 'btn-outlined' : 'btn-tonal'}`}
                          onClick={() => toggleHopInPicker(n.id)}
                        >
                          {inChain ? t.chain.removeStep(idx + 1) : t.chain.pick}
                        </button>
                      </div>
                    );
                  })}
                </div>
              )}
            </div>
            <div className="dialog-foot">
              <button type="button" className="btn btn-text" onClick={() => setPickerOpen(false)}>
                {t.chain.close}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Save Preset Dialog */}
      {presetDialogOpen && (
        <div className="dialog-backdrop" onClick={() => setPresetDialogOpen(false)}>
          <div
            className="dialog"
            role="dialog"
            aria-modal="true"
            aria-labelledby="save-preset-title"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="dialog-head" id="save-preset-title">
              {t.chain.savePresetTitle}
            </div>
            <div className="dialog-body">
              <div className="field">
                <label className="field-label" htmlFor="preset-name-input">
                  {t.chain.presetName}
                </label>
                <input
                  id="preset-name-input"
                  className="input"
                  value={presetName}
                  onChange={(e) => setPresetName(e.target.value)}
                  autoFocus
                />
              </div>
              <div className="field">
                <label className="field-label" htmlFor="preset-desc-input">
                  {t.chain.presetDesc}
                </label>
                <input
                  id="preset-desc-input"
                  className="input"
                  value={presetDesc}
                  onChange={(e) => setPresetDesc(e.target.value)}
                />
              </div>
            </div>
            <div className="dialog-foot">
              <button type="button" className="btn btn-text" onClick={() => setPresetDialogOpen(false)}>
                {t.chain.cancel}
              </button>
              <button
                type="button"
                className="btn btn-filled"
                disabled={!presetName.trim()}
                onClick={handleSavePreset}
              >
                {t.chain.save}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
