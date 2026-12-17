import React, { useEffect, useRef, useState } from 'react';
import { api } from '../api/bridge';
import { getT } from '../i18n';
import type { AppSettings, AppState, ColorThemeId, ConnectionStatus, UpdateInfo } from '../types';
import { runThemeTransition } from '../utils/themeTransition';
import { Icon } from './Icons';

interface SettingsViewProps {
  state: AppState;
  status: ConnectionStatus;
  logs: string[];
  updateInfo: UpdateInfo | null;
  onUpdateInfoChange: (u: UpdateInfo | null) => void;
  onClearLogs: () => void;
  onStateChange: (s: AppState) => void;
  onNotify: (msg: string) => void;
}

export const SettingsView: React.FC<SettingsViewProps> = ({
  state,
  status,
  logs,
  updateInfo,
  onUpdateInfoChange,
  onClearLogs,
  onStateChange,
  onNotify,
}) => {
  const lang = state.settings.language === 'en' ? 'en' : 'ru';
  const t = getT(lang);

  const [tunName, setTunName] = useState(state.settings.tunName);
  const [tunMtu, setTunMtu] = useState(state.settings.tunMtu);
  const [socksPort, setSocksPort] = useState(state.settings.socksPort);
  const [httpPort, setHttpPort] = useState(state.settings.httpPort);
  const [logLevel, setLogLevel] = useState(state.settings.logLevel);
  const [deviceHwid, setDeviceHwid] = useState(state.settings.deviceHwid || '');
  const [subUserAgent, setSubUserAgent] = useState(state.settings.subUserAgent || 'Happ/2.4.0/Windows');
  const [configPreview, setConfigPreview] = useState('');
  const [showConfig, setShowConfig] = useState(false);

  const [appVersion, setAppVersion] = useState('1.0.0');
  const [checkingUpdate, setCheckingUpdate] = useState(false);
  const [downloadingPct, setDownloadingPct] = useState<number | null>(null);
  const logRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    api.getAppVersion().then(setAppVersion).catch(() => {});
    const offProg = api.onEvent('updater:progress', (pct: number) => {
      setDownloadingPct(pct);
    });
    return () => offProg();
  }, []);

  useEffect(() => {
    setTunName(state.settings.tunName);
    setTunMtu(state.settings.tunMtu);
    setSocksPort(state.settings.socksPort);
    setHttpPort(state.settings.httpPort);
    setLogLevel(state.settings.logLevel);
    setDeviceHwid(state.settings.deviceHwid || '');
    setSubUserAgent(state.settings.subUserAgent || 'Happ/2.4.0/Windows');
  }, [state.settings]);

  useEffect(() => {
    if (logRef.current) {
      logRef.current.scrollTop = logRef.current.scrollHeight;
    }
  }, [logs]);

  const colorThemes: {
    id: ColorThemeId;
    title: string;
    subtitle: string;
    primary: string;
    surface: string;
    accent: string;
  }[] = [
    {
      id: 'ocean',
      title: lang === 'en' ? 'Ocean' : 'Океан',
      subtitle: 'Material 3',
      primary: '#76D1FF',
      surface: '#101417',
      accent: '#7FE2B4',
    },
    {
      id: 'amber',
      title: lang === 'en' ? 'Amber' : 'Янтарь',
      subtitle: lang === 'en' ? 'Autumn leaves' : 'Осенние листья',
      primary: '#F5BC48',
      surface: '#15120C',
      accent: '#B2CEA6',
    },
    {
      id: 'radiation',
      title: lang === 'en' ? 'Radiation' : 'Радиация',
      subtitle: lang === 'en' ? 'Biohazard particles' : 'Знаки biohazard',
      primary: '#90EA47',
      surface: '#0D130D',
      accent: '#A0CFD0',
    },
    {
      id: 'winter',
      title: lang === 'en' ? 'Winter' : 'Зима',
      subtitle: lang === 'en' ? 'Snow & drifts' : 'Снег и сугробы',
      primary: '#7CD2FF',
      surface: '#0D1419',
      accent: '#C9BFE8',
    },
    {
      id: 'sakura',
      title: lang === 'en' ? 'Sakura' : 'Сакура',
      subtitle: lang === 'en' ? 'Falling petals' : 'Падающие лепестки',
      primary: '#FFA8C5',
      surface: '#171014',
      accent: '#F3BA94',
    },
    {
      id: 'bloody',
      title: 'Bloody',
      subtitle: lang === 'en' ? 'Streaks & drops' : 'Подтёки и капли',
      primary: '#FF525E',
      surface: '#14090A',
      accent: '#F2B880',
    },
  ];

  const saveImmediate = async (patch: Partial<AppSettings>, notice?: string) => {
    try {
      const updated = await api.saveSettings({
        ...state.settings,
        ...patch,
      });
      onStateChange(updated);
      if (notice) onNotify(notice);
    } catch (e: any) {
      onNotify(e?.message || String(e));
    }
  };

  const handleSaveNumeric = async () => {
    await saveImmediate(
      {
        tunName: tunName.trim() || 'SqRT',
        tunMtu: Number(tunMtu) || 1500,
        socksPort: Number(socksPort) || 10808,
        httpPort: Number(httpPort) || 10809,
        logLevel,
        deviceHwid: deviceHwid.trim(),
        subUserAgent: subUserAgent.trim() || 'Happ/2.4.0/Windows',
      },
      lang === 'en' ? 'Parameters saved' : 'Параметры сохранены',
    );
  };

  const handlePreviewConfig = async () => {
    try {
      const json = await api.previewConfigJSON();
      setConfigPreview(json);
      setShowConfig(true);
    } catch (e: any) {
      onNotify(e?.message || String(e));
    }
  };

  const handleCopyConfig = async () => {
    try {
      await navigator.clipboard.writeText(configPreview);
      onNotify(lang === 'en' ? 'Xray config.json copied' : 'Xray config.json скопирован');
    } catch {
      onNotify(lang === 'en' ? 'Copy failed' : 'Не удалось скопировать');
    }
  };

  const handleCheckUpdate = async () => {
    setCheckingUpdate(true);
    try {
      const info = await api.checkForUpdates();
      onUpdateInfoChange(info);
      onNotify(info.available ? t.settings.updateFound(info.latestVersion) : t.settings.upToDate);
    } catch (e: any) {
      onNotify(e?.message || String(e));
    } finally {
      setCheckingUpdate(false);
    }
  };

  const handleInstallUpdate = async () => {
    if (!updateInfo?.assetUrl) return;
    setDownloadingPct(0);
    const fallbackAsset =
      status.platform === 'linux' ? 'SqRT-linux-amd64.tar.gz' : 'SqRT-Setup.exe';
    try {
      await api.installUpdate(updateInfo.assetUrl, updateInfo.assetName || fallbackAsset);
    } catch (e: any) {
      setDownloadingPct(null);
      onNotify(e?.message || String(e));
    }
  };

  return (
    <div className="page-container">
      <div className="page-header">
        <div>
          <h1 className="page-title">{t.settings.title}</h1>
          <p className="page-subtitle">
            {status.platform === 'linux' ? t.settings.subtitleLinux : t.settings.subtitle}
          </p>
        </div>
      </div>

      {/* Themes, Language & Light/Dark */}
      <section className="surface-card outlined">
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            gap: 12,
            flexWrap: 'wrap',
            marginBottom: 8,
          }}
        >
          <div>
            <h2 className="section-title" style={{ margin: 0 }}>
              {t.settings.themesTitle}
            </h2>
            <p className="field-helper" style={{ margin: '4px 0 0' }}>
              {t.settings.themesSub}
            </p>
          </div>
          <div className="segmented" role="radiogroup" aria-label={t.settings.languageLabel}>
            <button
              type="button"
              className={`seg-btn ${lang === 'ru' ? 'selected' : ''}`}
              onClick={() => saveImmediate({ language: 'ru' }, 'Язык: Русский')}
            >
              Русский
            </button>
            <button
              type="button"
              className={`seg-btn ${lang === 'en' ? 'selected' : ''}`}
              onClick={() => saveImmediate({ language: 'en' }, 'Language: English')}
            >
              English
            </button>
          </div>
        </div>

        <div className="theme-grid" role="radiogroup" aria-label={t.settings.themesTitle}>
          {colorThemes.map((th) => {
            const active = (state.settings.colorTheme || 'ocean') === th.id;
            return (
              <button
                key={th.id}
                type="button"
                role="radio"
                aria-checked={active}
                className={`theme-card ${active ? 'selected' : ''}`}
                onClick={(e) => {
                  runThemeTransition(e, () => {
                    document.documentElement.dataset.colorTheme = th.id;
                    saveImmediate({ colorTheme: th.id });
                  });
                }}
              >
                <div className="theme-swatches" aria-hidden="true">
                  <span className="theme-swatch-dot" style={{ background: th.surface }} />
                  <span className="theme-swatch-dot" style={{ background: th.primary }} />
                  <span className="theme-swatch-dot" style={{ background: th.accent }} />
                </div>
                <div>
                  <div className="theme-card-title">{th.title}</div>
                  <div className="theme-card-sub">{th.subtitle}</div>
                </div>
              </button>
            );
          })}
        </div>

        <div className="switch-row">
          <div>
            <div style={{ fontWeight: 500 }}>{t.settings.lightSwitch}</div>
            <div className="field-helper">{t.settings.lightSwitchDesc}</div>
          </div>
          <button
            type="button"
            role="switch"
            aria-checked={state.settings.theme === 'light'}
            aria-label={t.settings.lightSwitch}
            className={`switch-btn ${state.settings.theme === 'light' ? 'checked' : ''}`}
            onClick={(e) => {
              const nextMode = state.settings.theme === 'light' ? 'dark' : 'light';
              runThemeTransition(e, () => {
                document.documentElement.dataset.mode = nextMode;
                saveImmediate({ theme: nextMode });
              });
            }}
          />
        </div>

        <div className="switch-row">
          <div>
            <div style={{ fontWeight: 500 }}>{t.settings.particlesSwitch}</div>
            <div className="field-helper">{t.settings.particlesSwitchDesc}</div>
          </div>
          <button
            type="button"
            role="switch"
            aria-checked={!state.settings.disableParticles}
            aria-label={t.settings.particlesSwitch}
            className={`switch-btn ${!state.settings.disableParticles ? 'checked' : ''}`}
            onClick={() => saveImmediate({ disableParticles: !state.settings.disableParticles })}
          />
        </div>
      </section>

      {/* Adapter & Behavior */}
      <section className="surface-card outlined">
        <h2 className="section-title">{t.settings.adapterSection}</h2>

        <div className="switch-row">
          <div>
            <div style={{ fontWeight: 500 }}>{t.settings.attachMode}</div>
            <div className="field-helper">
              {status.platform === 'linux' ? t.settings.attachDescLinux : t.settings.attachDesc}
            </div>
          </div>
          <div className="segmented" role="radiogroup" aria-label={t.settings.attachMode}>
            <button
              type="button"
              className={`seg-btn ${state.settings.tunnelMode === 'tun' ? 'selected' : ''}`}
              onClick={() => saveImmediate({ tunnelMode: 'tun' })}
            >
              {t.settings.tunMode}
            </button>
            <button
              type="button"
              className={`seg-btn ${state.settings.tunnelMode === 'systemproxy' ? 'selected' : ''}`}
              onClick={() => saveImmediate({ tunnelMode: 'systemproxy' })}
            >
              {t.settings.proxyMode}
            </button>
            <button
              type="button"
              className={`seg-btn ${state.settings.tunnelMode === 'mixed' ? 'selected' : ''}`}
              onClick={() => saveImmediate({ tunnelMode: 'mixed' })}
            >
              {t.settings.mixedMode}
            </button>
          </div>
        </div>

        <div className="switch-row">
          <div>
            <div style={{ fontWeight: 500 }}>{t.settings.ipv6Switch}</div>
            <div className="field-helper">
              {status.platform === 'linux' ? t.settings.ipv6DescLinux : t.settings.ipv6Desc}
            </div>
          </div>
          <button
            type="button"
            role="switch"
            aria-checked={state.settings.enableIpv6}
            aria-label={t.settings.ipv6Switch}
            className={`switch-btn ${state.settings.enableIpv6 ? 'checked' : ''}`}
            onClick={() => saveImmediate({ enableIpv6: !state.settings.enableIpv6 })}
          />
        </div>

        <div className="switch-row">
          <div>
            <div style={{ fontWeight: 500 }}>{t.settings.autoConnectSwitch}</div>
            <div className="field-helper">{t.settings.autoConnectDesc}</div>
          </div>
          <button
            type="button"
            role="switch"
            aria-checked={state.settings.autoConnect}
            aria-label={t.settings.autoConnectSwitch}
            className={`switch-btn ${state.settings.autoConnect ? 'checked' : ''}`}
            onClick={() => saveImmediate({ autoConnect: !state.settings.autoConnect })}
          />
        </div>

        <div className="switch-row">
          <div>
            <div style={{ fontWeight: 500 }}>{t.settings.traySwitch}</div>
            <div className="field-helper">{t.settings.trayDesc}</div>
          </div>
          <button
            type="button"
            role="switch"
            aria-checked={state.settings.closeBehavior !== 'exit'}
            aria-label={t.settings.traySwitch}
            className={`switch-btn ${state.settings.closeBehavior !== 'exit' ? 'checked' : ''}`}
            onClick={() =>
              saveImmediate({
                closeBehavior: state.settings.closeBehavior !== 'exit' ? 'exit' : 'tray',
              })
            }
          />
        </div>

        {!status.isElevated && (
          <div style={{ marginTop: 12 }}>
            <button type="button" className="btn btn-tonal" onClick={() => api.relaunchAsAdmin()}>
              <Icon name="admin" size={18} />
              {status.platform === 'linux' ? t.settings.relaunchAdminLinux : t.settings.relaunchAdmin}
            </button>
          </div>
        )}
      </section>

      {/* Auto-Updater & About */}
      <section className="surface-card outlined">
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            gap: 12,
            flexWrap: 'wrap',
          }}
        >
          <div>
            <h2 className="section-title" style={{ margin: 0 }}>
              {t.settings.updaterTitle}
            </h2>
            <p className="field-helper" style={{ margin: '4px 0 0' }}>
              SqRT v{appVersion} · github.com/fuminux/SqRT · fuminux & Antigravity (Gemini)
            </p>
          </div>
          <div className="header-actions">
            <button
              type="button"
              className="btn btn-outlined"
              disabled={checkingUpdate || downloadingPct !== null}
              onClick={handleCheckUpdate}
            >
              <Icon name="refresh" size={17} />
              {checkingUpdate ? t.settings.checkingUpdate : t.settings.checkUpdate}
            </button>
            {updateInfo?.available && updateInfo.assetUrl && (
              <button
                type="button"
                className="btn btn-filled"
                disabled={downloadingPct !== null}
                onClick={handleInstallUpdate}
              >
                <Icon name="arrowDown" size={17} />
                {downloadingPct !== null
                  ? t.settings.downloading(downloadingPct)
                  : `${t.settings.installUpdate} (v${updateInfo.latestVersion})`}
              </button>
            )}
          </div>
        </div>

        {updateInfo && (
          <div
            className={`banner ${updateInfo.available ? 'info' : 'success'}`}
            style={{ marginTop: 12 }}
          >
            <span>
              {updateInfo.available
                ? t.settings.updateFound(updateInfo.latestVersion)
                : `${t.settings.upToDate} (v${appVersion})`}
            </span>
          </div>
        )}
      </section>

      {/* Subscription HWID & Client-ID */}
      <section className="surface-card outlined">
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            marginBottom: 10,
          }}
        >
          <h2 className="section-title" style={{ margin: 0 }}>
            {t.settings.hwidSection}
          </h2>
          <button type="button" className="btn btn-filled" onClick={handleSaveNumeric}>
            {t.settings.saveBtn}
          </button>
        </div>

        <div className="switch-row">
          <div>
            <div style={{ fontWeight: 500 }}>{t.settings.sendHwid}</div>
            <div className="field-helper">{t.settings.sendHwidDesc}</div>
          </div>
          <button
            type="button"
            role="switch"
            aria-checked={state.settings.sendHwid}
            aria-label={t.settings.sendHwid}
            className={`switch-btn ${state.settings.sendHwid ? 'checked' : ''}`}
            onClick={() => saveImmediate({ sendHwid: !state.settings.sendHwid })}
          />
        </div>

        <div className="grid-2" style={{ marginTop: 12 }}>
          <div className="field">
            <label className="field-label" htmlFor="sub-ua">
              User-Agent
            </label>
            <input
              id="sub-ua"
              className="input"
              value={subUserAgent}
              onChange={(e) => setSubUserAgent(e.target.value)}
            />
            <div className="chip-row" style={{ marginTop: 4 }}>
              {['Happ/2.4.0/Windows', 'v2RayTun/3.0.0', 'FlClashX/0.8.0', 'v2rayN/6.60'].map((ua) => (
                <button
                  key={ua}
                  type="button"
                  className={`chip ${subUserAgent === ua ? 'selected' : ''}`}
                  onClick={() => {
                    setSubUserAgent(ua);
                    saveImmediate({ subUserAgent: ua }, `User-Agent: ${ua}`);
                  }}
                >
                  {ua.split('/')[0]}
                </button>
              ))}
            </div>
          </div>

          <div className="field">
            <label className="field-label" htmlFor="device-hwid">
              Device HWID (x-hwid)
            </label>
            <div style={{ display: 'flex', gap: 8 }}>
              <input
                id="device-hwid"
                className="input selectable"
                value={deviceHwid}
                onChange={(e) => setDeviceHwid(e.target.value)}
              />
              <button
                type="button"
                className="btn btn-outlined"
                onClick={async () => {
                  const updated = await api.regenerateHwid();
                  onStateChange(updated);
                  onNotify('HWID updated');
                }}
              >
                {t.settings.newBtn}
              </button>
            </div>
          </div>
        </div>
      </section>

      {/* Adapter & Ports */}
      <section className="surface-card outlined">
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            marginBottom: 14,
          }}
        >
          <h2 className="section-title" style={{ margin: 0 }}>
            {t.settings.coreParamsTitle(status.xrayVersion)}
          </h2>
          <button type="button" className="btn btn-filled" onClick={handleSaveNumeric}>
            {t.settings.saveParams}
          </button>
        </div>

        <div className="grid-2">
          <div className="field">
            <label className="field-label" htmlFor="tun-name">
              TUN Name
            </label>
            <input
              id="tun-name"
              className="input"
              value={tunName}
              onChange={(e) => setTunName(e.target.value)}
            />
          </div>
          <div className="field">
            <label className="field-label" htmlFor="tun-mtu">
              MTU
            </label>
            <input
              id="tun-mtu"
              className="input"
              type="number"
              value={tunMtu}
              onChange={(e) => setTunMtu(Number(e.target.value))}
            />
          </div>
          <div className="field">
            <label className="field-label" htmlFor="socks-port">
              SOCKS5 Port
            </label>
            <input
              id="socks-port"
              className="input"
              type="number"
              value={socksPort}
              onChange={(e) => setSocksPort(Number(e.target.value))}
            />
          </div>
          <div className="field">
            <label className="field-label" htmlFor="http-port">
              HTTP Port
            </label>
            <input
              id="http-port"
              className="input"
              type="number"
              value={httpPort}
              onChange={(e) => setHttpPort(Number(e.target.value))}
            />
          </div>
        </div>

        <div className="field" style={{ marginTop: 14, maxWidth: 260 }}>
          <label className="field-label" htmlFor="log-level">
            Log Level
          </label>
          <select
            id="log-level"
            className="select"
            value={logLevel}
            onChange={(e) => setLogLevel(e.target.value)}
          >
            <option value="none">none</option>
            <option value="error">error</option>
            <option value="warning">warning</option>
            <option value="info">info</option>
            <option value="debug">debug</option>
          </select>
        </div>
      </section>

      {/* Logs & Config Inspector */}
      <section className="surface-card outlined">
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            marginBottom: 12,
            gap: 8,
            flexWrap: 'wrap',
          }}
        >
          <h2 className="section-title" style={{ margin: 0 }}>
            {t.settings.logsTitle}
          </h2>
          <div className="header-actions">
            <button type="button" className="btn btn-outlined" onClick={handlePreviewConfig}>
              <Icon name="terminal" size={17} />
              {t.settings.showConfig}
            </button>
            <button
              type="button"
              className="btn btn-text"
              onClick={() => {
                api.clearLogs();
                onClearLogs();
              }}
            >
              {t.settings.clearLogs}
            </button>
          </div>
        </div>

        <div ref={logRef} className="log-box selectable">
          {logs.length === 0 ? t.settings.emptyLogs : logs.join('\n')}
        </div>
      </section>

      {showConfig && (
        <div className="dialog-backdrop" onClick={() => setShowConfig(false)}>
          <div
            className="dialog"
            style={{ maxWidth: 740 }}
            role="dialog"
            aria-modal="true"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="dialog-head">Xray config.json</div>
            <div className="dialog-body">
              <pre className="log-box selectable" style={{ height: 420, margin: 0 }}>
                {configPreview}
              </pre>
            </div>
            <div className="dialog-foot">
              <button type="button" className="btn btn-outlined" onClick={handleCopyConfig}>
                <Icon name="copy" size={16} />
                Copy
              </button>
              <button type="button" className="btn btn-filled" onClick={() => setShowConfig(false)}>
                {t.chain.close}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
