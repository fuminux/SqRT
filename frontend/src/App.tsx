import React, { useCallback, useEffect, useState } from 'react';
import { api } from './api/bridge';
import { ChainView } from './components/ChainView';
import { Icon } from './components/Icons';
import { PresetsView } from './components/PresetsView';
import { RoutingView } from './components/RoutingView';
import { ServersView } from './components/ServersView';
import { SettingsView } from './components/SettingsView';
import { ThemeEffects } from './components/ThemeEffects';
import { Titlebar } from './components/Titlebar';
import { getT } from './i18n';
import type { AppState, ColorThemeId, ConnectionStatus, LangCode, UpdateInfo } from './types';
import { runThemeTransition } from './utils/themeTransition';

type NavTab = 'chain' | 'servers' | 'presets' | 'routing' | 'settings';

export const App: React.FC = () => {
  const [tab, setTab] = useState<NavTab>('chain');
  const [state, setState] = useState<AppState | null>(null);
  const [status, setStatus] = useState<ConnectionStatus>({
    state: 'disconnected',
    isElevated: false,
    tunnelMode: 'tun',
    routingMode: 'rules',
    hopCount: 0,
    hopNames: [],
    uplinkBytes: 0,
    downlinkBytes: 0,
    uplinkBps: 0,
    downlinkBps: 0,
    xrayVersion: 'Xray',
  });
  const [logs, setLogs] = useState<string[]>([]);
  const [snack, setSnack] = useState<string | null>(null);
  const [updateInfo, setUpdateInfo] = useState<UpdateInfo | null>(null);

  const notify = useCallback((msg: string) => {
    setSnack(msg);
  }, []);

  useEffect(() => {
    if (!snack) return;
    const t = setTimeout(() => setSnack(null), 4200);
    return () => clearTimeout(t);
  }, [snack]);

  useEffect(() => {
    let mounted = true;
    const init = async () => {
      try {
        const [st, statusVal, logLines] = await Promise.all([
          api.getState(),
          api.getStatus(),
          api.getLogs(),
        ]);
        if (!mounted) return;
        setState(st);
        setStatus(statusVal);
        setLogs(logLines || []);
      } catch (e: any) {
        if (mounted) notify(e?.message || 'State load error');
      }
    };
    init();

    const updTimer = setTimeout(() => {
      api
        .checkForUpdates()
        .then((u) => {
          if (mounted && u) setUpdateInfo(u);
        })
        .catch(() => {});
    }, 2200);

    const offStatus = api.onEvent('vpn:status', (s: ConnectionStatus) => {
      setStatus(s);
    });
    const offLog = api.onEvent('vpn:log', (line: string) => {
      setLogs((prev) => [...prev.slice(-450), line]);
    });

    return () => {
      mounted = false;
      clearTimeout(updTimer);
      offStatus();
      offLog();
    };
  }, [notify]);

  const lang: LangCode = state?.settings.language === 'en' ? 'en' : 'ru';
  const t = getT(lang);
  const activeMode: 'dark' | 'light' = state?.settings.theme === 'light' ? 'light' : 'dark';
  const colorTheme: ColorThemeId = state?.settings.colorTheme || 'ocean';
  const disableParticles = !!state?.settings.disableParticles;

  useEffect(() => {
    document.documentElement.dataset.mode = activeMode;
    document.documentElement.dataset.colorTheme = colorTheme;
    document.documentElement.dataset.particles = disableParticles ? 'off' : 'on';
    document.documentElement.lang = lang;
  }, [activeMode, colorTheme, disableParticles, lang]);

  const handleToggleTheme = (e: React.MouseEvent) => {
    if (!state) return;
    const nextTheme = activeMode === 'dark' ? 'light' : 'dark';
    runThemeTransition(e, () => {
      document.documentElement.dataset.mode = nextTheme;
      api
        .saveSettings({
          ...state.settings,
          theme: nextTheme,
        })
        .then(setState)
        .catch(() => {});
    });
  };

  if (!state) {
    return (
      <div className="app-shell">
        <div
          style={{
            flex: 1,
            display: 'grid',
            placeItems: 'center',
            color: 'var(--md-sys-color-on-surface-variant)',
          }}
        >
          {t.loadingApp}
        </div>
      </div>
    );
  }

  const navItems: { id: NavTab; label: string; icon: 'chain' | 'servers' | 'presets' | 'routing' | 'settings' }[] = [
    { id: 'chain', label: t.nav.chain, icon: 'chain' },
    { id: 'servers', label: t.nav.servers, icon: 'servers' },
    { id: 'presets', label: t.nav.presets, icon: 'presets' },
    { id: 'routing', label: t.nav.routing, icon: 'routing' },
    { id: 'settings', label: t.nav.settings, icon: 'settings' },
  ];

  return (
    <div className="app-shell">
      <ThemeEffects colorTheme={colorTheme} mode={activeMode} disabled={disableParticles} />

      <Titlebar
        status={status}
        theme={activeMode}
        lang={lang}
        closeToTray={state.settings.closeBehavior !== 'exit'}
        updateAvailable={!!updateInfo?.available}
        onOpenSettings={() => setTab('settings')}
        onToggleTheme={handleToggleTheme}
        onElevate={() => api.relaunchAsAdmin().catch((e: any) => notify(e?.message || String(e)))}
      />

      <div className="app-body">
        <nav className="nav-rail" aria-label="Main navigation">
          {navItems.map((item) => {
            const active = tab === item.id;
            return (
              <button
                key={item.id}
                type="button"
                className={`nav-item ${active ? 'active' : ''}`}
                aria-current={active ? 'page' : undefined}
                onClick={() => setTab(item.id)}
              >
                <span className="nav-indicator">
                  <Icon name={item.icon} size={20} />
                </span>
                <span className="nav-label">{item.label}</span>
              </button>
            );
          })}
        </nav>

        <main className="main-pane">
          <div key={tab} className="page-transition">
            {tab === 'chain' && (
              <ChainView
                state={state}
                status={status}
                onStateChange={setState}
                onNotify={notify}
                onNavigateServers={() => setTab('servers')}
              />
            )}
            {tab === 'servers' && (
              <ServersView
                state={state}
                chainLocked={status.state === 'connected' || status.state === 'connecting'}
                onStateChange={setState}
                onNotify={notify}
              />
            )}
            {tab === 'presets' && (
              <PresetsView
                state={state}
                chainLocked={status.state === 'connected' || status.state === 'connecting'}
                onStateChange={setState}
                onNotify={notify}
                onNavigateChain={() => setTab('chain')}
              />
            )}
            {tab === 'routing' && (
              <RoutingView state={state} onStateChange={setState} onNotify={notify} />
            )}
            {tab === 'settings' && (
              <SettingsView
                state={state}
                status={status}
                logs={logs}
                updateInfo={updateInfo}
                onUpdateInfoChange={setUpdateInfo}
                onClearLogs={() => setLogs([])}
                onStateChange={setState}
                onNotify={notify}
              />
            )}
          </div>
        </main>
      </div>

      {snack && (
        <div className="snackbar" role="status" aria-live="polite">
          <span>{snack}</span>
          <button
            type="button"
            className="btn btn-text"
            style={{ color: 'inherit', minHeight: 28, padding: '0 8px' }}
            onClick={() => setSnack(null)}
          >
            OK
          </button>
        </div>
      )}
    </div>
  );
};

export default App;
