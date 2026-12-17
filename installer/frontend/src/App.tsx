import React, { useEffect, useState } from 'react';

interface BootInfo {
  mode: 'install' | 'update' | 'uninstall';
  defaultDir: string;
  version: string;
  payloadMb: number;
}

interface ProgressEvent {
  percent: number;
  detail: string;
}

declare global {
  interface Window {
    go?: {
      main?: {
        SetupApp?: {
          GetBootInfo(): Promise<BootInfo>;
          BrowseFolder(cur: string): Promise<string>;
          StartInstall(dir: string, desktop: boolean, startMenu: boolean, launch: boolean): Promise<void>;
          LaunchInstalled(dir: string): Promise<void>;
          StartUninstall(dir: string): Promise<void>;
          WindowMinimize(): Promise<void>;
          WindowClose(): Promise<void>;
        };
      };
    };
    runtime?: {
      EventsOn(name: string, cb: (data: any) => void): () => void;
    };
  }
}

const dict = {
  ru: {
    setupTitle: 'SqRT Setup',
    welcomeInstall: 'Установка SqRT',
    welcomeUpdate: 'Обновление SqRT',
    welcomeUninstall: 'Удаление SqRT',
    desc: 'Многозвенный Xray-клиент (VPNⁿ) с Wintun TUN-адаптером, подписками, пресетами и Material Design 3.',
    descUninstall: 'Все файлы программы и ярлыки будут удалены. Настройки и подписки в %APPDATA%\\SqRT останутся нетронутыми.',
    folderLabel: 'Папка установки',
    browse: 'Обзор…',
    desktopShortcut: 'Создать ярлык на рабочем столе',
    startMenuShortcut: 'Добавить в меню Пуск',
    launchAfter: 'Запустить SqRT после установки',
    installBtn: 'Установить SqRT',
    updateBtn: 'Обновить SqRT',
    uninstallBtn: 'Удалить SqRT',
    cancelBtn: 'Отмена',
    installingTitle: 'Установка файлов…',
    uninstallingTitle: 'Удаление…',
    doneTitle: 'SqRT успешно установлен!',
    doneUpdateTitle: 'SqRT обновлён!',
    doneUninstallTitle: 'SqRT удалён',
    launchNow: 'Запустить SqRT',
    finish: 'Готово',
    sizeNote: (mb: number) => `Размер архива: ~${mb} МБ (Xray + Wintun + GeoData)`,
  },
  en: {
    setupTitle: 'SqRT Setup',
    welcomeInstall: 'Install SqRT',
    welcomeUpdate: 'Update SqRT',
    welcomeUninstall: 'Uninstall SqRT',
    desc: 'Multi-hop Xray VPNⁿ client with Wintun TUN adapter, subscriptions, presets, and Material Design 3.',
    descUninstall: 'Program files and shortcuts will be removed. Your config in %APPDATA%\\SqRT will be preserved.',
    folderLabel: 'Installation folder',
    browse: 'Browse…',
    desktopShortcut: 'Create Desktop shortcut',
    startMenuShortcut: 'Add to Start Menu',
    launchAfter: 'Launch SqRT after installation',
    installBtn: 'Install SqRT',
    updateBtn: 'Update SqRT',
    uninstallBtn: 'Uninstall SqRT',
    cancelBtn: 'Cancel',
    installingTitle: 'Installing files…',
    uninstallingTitle: 'Uninstalling…',
    doneTitle: 'SqRT installed successfully!',
    doneUpdateTitle: 'SqRT updated!',
    doneUninstallTitle: 'SqRT removed',
    launchNow: 'Launch SqRT',
    finish: 'Finish',
    sizeNote: (mb: number) => `Payload size: ~${mb} MB (Xray + Wintun + GeoData)`,
  },
};

export const App: React.FC = () => {
  const [lang, setLang] = useState<'ru' | 'en'>(() =>
    navigator.language.toLowerCase().startsWith('ru') ? 'ru' : 'en',
  );
  const [mode, setMode] = useState<'dark' | 'light'>('dark');
  const [boot, setBoot] = useState<BootInfo | null>(null);
  const [targetDir, setTargetDir] = useState('');
  const [desktopShortcut, setDesktopShortcut] = useState(true);
  const [startMenuShortcut, setStartMenuShortcut] = useState(true);
  const [launchAfter, setLaunchAfter] = useState(true);
  const [stage, setStage] = useState<'ready' | 'busy' | 'done'>('ready');
  const [progress, setProgress] = useState<ProgressEvent>({ percent: 0, detail: '' });
  const [error, setError] = useState<string | null>(null);

  const t = dict[lang];

  useEffect(() => {
    document.documentElement.dataset.mode = mode;
  }, [mode]);

  useEffect(() => {
    const app = window.go?.main?.SetupApp;
    if (!app) return;
    app.GetBootInfo().then((info) => {
      setBoot(info);
      setTargetDir(info.defaultDir);
      if (info.mode === 'update') {
        setStage('busy');
        app
          .StartInstall(info.defaultDir, false, true, true)
          .then(() => setStage('done'))
          .catch((e: any) => {
            setError(e?.message || String(e));
            setStage('ready');
          });
      }
    });

    const off = window.runtime?.EventsOn('setup:progress', (ev: ProgressEvent) => {
      setProgress(ev);
    });
    return () => {
      if (off) off();
    };
  }, []);

  const toggleTheme = (e: React.MouseEvent) => {
    const next = mode === 'dark' ? 'light' : 'dark';
    const doc = document as any;
    const x = e.clientX || window.innerWidth / 2;
    const y = e.clientY || window.innerHeight / 2;
    const r = Math.hypot(Math.max(x, window.innerWidth - x), Math.max(y, window.innerHeight - y));
    document.documentElement.style.setProperty('--vt-x', `${x}px`);
    document.documentElement.style.setProperty('--vt-y', `${y}px`);
    document.documentElement.style.setProperty('--vt-r', `${Math.ceil(r)}px`);
    if (typeof doc.startViewTransition === 'function') {
      doc.startViewTransition(() => {
        document.documentElement.dataset.mode = next;
        setMode(next);
      });
    } else {
      setMode(next);
    }
  };

  const handleBrowse = async () => {
    const dir = await window.go?.main?.SetupApp?.BrowseFolder(targetDir);
    if (dir) setTargetDir(dir);
  };

  const handleStartInstall = async () => {
    setError(null);
    setStage('busy');
    setProgress({ percent: 2, detail: '' });
    try {
      await window.go?.main?.SetupApp?.StartInstall(
        targetDir,
        desktopShortcut,
        startMenuShortcut,
        false,
      );
      setStage('done');
    } catch (e: any) {
      setError(e?.message || String(e));
      setStage('ready');
    }
  };

  const handleUninstall = async () => {
    setError(null);
    setStage('busy');
    try {
      await window.go?.main?.SetupApp?.StartUninstall(targetDir);
      setStage('done');
    } catch (e: any) {
      setError(e?.message || String(e));
      setStage('ready');
    }
  };

  const appApi = window.go?.main?.SetupApp;
  const isUninstall = boot?.mode === 'uninstall';
  const isUpdate = boot?.mode === 'update';

  return (
    <div className="shell">
      <header className="titlebar">
        <div className="tb-left">
          <div className="mark">√</div>
          <span className="tb-title">{t.setupTitle}</span>
          {boot && <span className="tb-badge">v{boot.version}</span>}
        </div>
        <div className="tb-right">
          <button
            type="button"
            className="lang-btn"
            onClick={() => setLang(lang === 'ru' ? 'en' : 'ru')}
          >
            {lang.toUpperCase()}
          </button>
          <button
            type="button"
            className="win-btn"
            onClick={toggleTheme}
            title={mode === 'dark' ? 'Light' : 'Dark'}
          >
            {mode === 'dark' ? '☀' : '☾'}
          </button>
          <button type="button" className="win-btn" onClick={() => appApi?.WindowMinimize()}>
            —
          </button>
          <button type="button" className="win-btn close" onClick={() => appApi?.WindowClose()}>
            ✕
          </button>
        </div>
      </header>

      <main className="content" key={`${stage}-${boot?.mode || 'init'}`}>
        <div className="hero">
          <div className="hero-icon">√</div>
          <div>
            <h1>
              {stage === 'done'
                ? isUninstall
                  ? t.doneUninstallTitle
                  : isUpdate
                    ? t.doneUpdateTitle
                    : t.doneTitle
                : stage === 'busy'
                  ? isUninstall
                    ? t.uninstallingTitle
                    : t.installingTitle
                  : isUninstall
                    ? t.welcomeUninstall
                    : isUpdate
                      ? t.welcomeUpdate
                      : t.welcomeInstall}
            </h1>
            <p>{isUninstall ? t.descUninstall : t.desc}</p>
          </div>
        </div>

        {error && <div className="err-box">{error}</div>}

        {stage === 'ready' && !isUninstall && (
          <>
            <div className="card">
              <div style={{ fontSize: 13, fontWeight: 500 }}>{t.folderLabel}</div>
              <div className="dir-row">
                <input
                  className="input"
                  value={targetDir}
                  onChange={(e) => setTargetDir(e.target.value)}
                />
                <button type="button" className="btn btn-outlined" onClick={handleBrowse}>
                  {t.browse}
                </button>
              </div>
              {boot && (
                <div style={{ fontSize: 12, opacity: 0.72 }}>{t.sizeNote(boot.payloadMb)}</div>
              )}
            </div>

            <div className="card">
              <div className="switch-row">
                <span>{t.desktopShortcut}</span>
                <button
                  type="button"
                  className={`switch ${desktopShortcut ? 'checked' : ''}`}
                  onClick={() => setDesktopShortcut(!desktopShortcut)}
                />
              </div>
              <div className="switch-row">
                <span>{t.startMenuShortcut}</span>
                <button
                  type="button"
                  className={`switch ${startMenuShortcut ? 'checked' : ''}`}
                  onClick={() => setStartMenuShortcut(!startMenuShortcut)}
                />
              </div>
              <div className="switch-row">
                <span>{t.launchAfter}</span>
                <button
                  type="button"
                  className={`switch ${launchAfter ? 'checked' : ''}`}
                  onClick={() => setLaunchAfter(!launchAfter)}
                />
              </div>
            </div>

            <div className="footer">
              <button type="button" className="btn btn-outlined" onClick={() => appApi?.WindowClose()}>
                {t.cancelBtn}
              </button>
              <button type="button" className="btn btn-filled" onClick={handleStartInstall}>
                {isUpdate ? t.updateBtn : t.installBtn}
              </button>
            </div>
          </>
        )}

        {stage === 'ready' && isUninstall && (
          <>
            <div className="card">
              <div style={{ fontSize: 13, fontWeight: 500 }}>{t.folderLabel}</div>
              <div style={{ fontSize: 13, opacity: 0.85 }}>{targetDir}</div>
            </div>
            <div className="footer">
              <button type="button" className="btn btn-outlined" onClick={() => appApi?.WindowClose()}>
                {t.cancelBtn}
              </button>
              <button type="button" className="btn btn-danger" onClick={handleUninstall}>
                {t.uninstallBtn}
              </button>
            </div>
          </>
        )}

        {stage === 'busy' && (
          <div className="card" style={{ marginTop: 12 }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 13 }}>
              <span>{progress.detail || '…'}</span>
              <strong>{progress.percent}%</strong>
            </div>
            <div className="progress-track">
              <div className="progress-bar" style={{ width: `${progress.percent}%` }} />
            </div>
          </div>
        )}

        {stage === 'done' && (
          <div className="footer">
            <span />
            <div style={{ display: 'flex', gap: 10 }}>
              {!isUninstall && launchAfter && (
                <button
                  type="button"
                  className="btn btn-filled"
                  onClick={() => appApi?.LaunchInstalled(targetDir)}
                >
                  {t.launchNow}
                </button>
              )}
              <button type="button" className="btn btn-outlined" onClick={() => appApi?.WindowClose()}>
                {t.finish}
              </button>
            </div>
          </div>
        )}
      </main>
    </div>
  );
};

export default App;
