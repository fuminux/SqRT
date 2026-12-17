import React, { useEffect, useState } from 'react';
import { api } from '../api/bridge';
import { getT } from '../i18n';
import type { AppState, RoutingConfig } from '../types';
import { Icon } from './Icons';

interface RoutingViewProps {
  state: AppState;
  onStateChange: (s: AppState) => void;
  onNotify: (msg: string) => void;
}

function linesToArray(raw: string): string[] {
  return raw
    .split(/[\n,;]+/)
    .map((s) => s.trim())
    .filter(Boolean);
}

function arrayToLines(arr: string[]): string {
  return (arr || []).join('\n');
}

export const RoutingView: React.FC<RoutingViewProps> = ({ state, onStateChange, onNotify }) => {
  const t = getT(state.settings.language);
  const [bypassDomains, setBypassDomains] = useState(arrayToLines(state.routing.customBypassDomains));
  const [bypassIps, setBypassIps] = useState(arrayToLines(state.routing.customBypassIps));
  const [proxyDomains, setProxyDomains] = useState(arrayToLines(state.routing.customProxyDomains));
  const [blockDomains, setBlockDomains] = useState(arrayToLines(state.routing.customBlockDomains));
  const [remoteDns, setRemoteDns] = useState(state.routing.remoteDns);
  const [directDns, setDirectDns] = useState(state.routing.directDns);

  useEffect(() => {
    setBypassDomains(arrayToLines(state.routing.customBypassDomains));
    setBypassIps(arrayToLines(state.routing.customBypassIps));
    setProxyDomains(arrayToLines(state.routing.customProxyDomains));
    setBlockDomains(arrayToLines(state.routing.customBlockDomains));
    setRemoteDns(state.routing.remoteDns);
    setDirectDns(state.routing.directDns);
  }, [state.routing]);

  const saveImmediate = async (patch: Partial<RoutingConfig>, notice?: string) => {
    try {
      const next: RoutingConfig = {
        ...state.routing,
        ...patch,
      };
      const updated = await api.saveRouting(next);
      onStateChange(updated);
      if (notice) onNotify(notice);
    } catch (e: any) {
      onNotify(e?.message || String(e));
    }
  };

  const handleSaveLists = async () => {
    await saveImmediate(
      {
        customBypassDomains: linesToArray(bypassDomains),
        customBypassIps: linesToArray(bypassIps),
        customProxyDomains: linesToArray(proxyDomains),
        customBlockDomains: linesToArray(blockDomains),
        remoteDns: remoteDns.trim() || '1.1.1.1',
        directDns: directDns.trim() || '77.88.8.8',
      },
      'Правила маршрутизации сохранены',
    );
  };

  return (
    <div className="page-container">
      <div className="page-header">
        <div>
          <h1 className="page-title">{t.routing.title}</h1>
          <p className="page-subtitle">{t.routing.subtitle}</p>
        </div>
      </div>

      {/* Mode Selection */}
      <section className="surface-card outlined">
        <h2 className="section-title">{t.routing.modeTitle}</h2>
        <div className="segmented" role="radiogroup" aria-label={t.routing.modeTitle}>
          <button
            type="button"
            className={`seg-btn ${state.routing.mode === 'rules' ? 'selected' : ''}`}
            onClick={() => saveImmediate({ mode: 'rules' }, t.routing.modeRules)}
          >
            {t.routing.modeRules}
          </button>
          <button
            type="button"
            className={`seg-btn ${state.routing.mode === 'global' ? 'selected' : ''}`}
            onClick={() => saveImmediate({ mode: 'global' }, t.routing.modeGlobal)}
          >
            {t.routing.modeGlobal}
          </button>
          <button
            type="button"
            className={`seg-btn ${state.routing.mode === 'direct' ? 'selected' : ''}`}
            onClick={() => saveImmediate({ mode: 'direct' }, t.routing.modeDirect)}
          >
            {t.routing.modeDirect}
          </button>
        </div>
      </section>

      {/* Immediate Switches */}
      <section className="surface-card outlined">
        <h2 className="section-title">{t.routing.builtinTitle}</h2>

        <div className="switch-row">
          <div>
            <div style={{ fontWeight: 500 }}>{t.routing.bypassLan}</div>
            <div className="field-helper">{t.routing.bypassLanDesc}</div>
          </div>
          <button
            type="button"
            role="switch"
            aria-checked={state.routing.bypassLan}
            aria-label={t.routing.bypassLan}
            className={`switch-btn ${state.routing.bypassLan ? 'checked' : ''}`}
            onClick={() => saveImmediate({ bypassLan: !state.routing.bypassLan })}
          />
        </div>

        <div className="switch-row">
          <div>
            <div style={{ fontWeight: 500 }}>{t.routing.bypassRu}</div>
            <div className="field-helper">{t.routing.bypassRuDesc}</div>
          </div>
          <button
            type="button"
            role="switch"
            aria-checked={state.routing.bypassRu}
            aria-label={t.routing.bypassRu}
            className={`switch-btn ${state.routing.bypassRu ? 'checked' : ''}`}
            onClick={() => saveImmediate({ bypassRu: !state.routing.bypassRu })}
          />
        </div>

        <div className="switch-row">
          <div>
            <div style={{ fontWeight: 500 }}>{t.routing.blockAds}</div>
            <div className="field-helper">{t.routing.blockAdsDesc}</div>
          </div>
          <button
            type="button"
            role="switch"
            aria-checked={state.routing.blockAds}
            aria-label={t.routing.blockAds}
            className={`switch-btn ${state.routing.blockAds ? 'checked' : ''}`}
            onClick={() => saveImmediate({ blockAds: !state.routing.blockAds })}
          />
        </div>
      </section>

      {/* Custom Lists & DNS */}
      <section className="surface-card outlined">
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            marginBottom: 14,
            gap: 12,
          }}
        >
          <h2 className="section-title" style={{ margin: 0 }}>
            {t.routing.listsTitle}
          </h2>
          <button type="button" className="btn btn-filled" onClick={handleSaveLists}>
            <Icon name="check" size={17} />
            {t.routing.applyLists}
          </button>
        </div>

        <div className="grid-2">
          <div className="field">
            <label className="field-label" htmlFor="bypass-domains">
              {t.routing.alwaysBypass}
            </label>
            <textarea
              id="bypass-domains"
              className="textarea"
              placeholder="gosuslugi.ru&#10;ozon.ru&#10;full:myip.ru"
              value={bypassDomains}
              onChange={(e) => setBypassDomains(e.target.value)}
            />
          </div>

          <div className="field">
            <label className="field-label" htmlFor="proxy-domains">
              {t.routing.alwaysProxy}
            </label>
            <textarea
              id="proxy-domains"
              className="textarea"
              placeholder="youtube.com&#10;discord.com&#10;geosite:openai"
              value={proxyDomains}
              onChange={(e) => setProxyDomains(e.target.value)}
            />
          </div>

          <div className="field">
            <label className="field-label" htmlFor="bypass-ips">
              {t.routing.bypassIps}
            </label>
            <textarea
              id="bypass-ips"
              className="textarea"
              placeholder="192.168.100.0/24&#10;185.15.172.0/24"
              value={bypassIps}
              onChange={(e) => setBypassIps(e.target.value)}
            />
          </div>

          <div className="field">
            <label className="field-label" htmlFor="block-domains">
              {t.routing.blockDomains}
            </label>
            <textarea
              id="block-domains"
              className="textarea"
              placeholder="ads.example.com"
              value={blockDomains}
              onChange={(e) => setBlockDomains(e.target.value)}
            />
          </div>
        </div>

        <div className="grid-2" style={{ marginTop: 14 }}>
          <div className="field">
            <label className="field-label" htmlFor="remote-dns">
              {t.routing.remoteDns}
            </label>
            <input
              id="remote-dns"
              className="input"
              value={remoteDns}
              onChange={(e) => setRemoteDns(e.target.value)}
            />
          </div>
          <div className="field">
            <label className="field-label" htmlFor="direct-dns">
              {t.routing.directDns}
            </label>
            <input
              id="direct-dns"
              className="input"
              value={directDns}
              onChange={(e) => setDirectDns(e.target.value)}
            />
          </div>
        </div>
      </section>
    </div>
  );
};
