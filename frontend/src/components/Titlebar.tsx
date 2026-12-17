import React, { useEffect, useState } from 'react';
import { api } from '../api/bridge';
import { getT } from '../i18n';
import type { ConnectionStatus, LangCode } from '../types';
import { Icon } from './Icons';

interface TitlebarProps {
  status: ConnectionStatus;
  theme: 'dark' | 'light';
  lang: LangCode;
  closeToTray: boolean;
  updateAvailable?: boolean;
  onOpenSettings?: () => void;
  onToggleTheme: (e: React.MouseEvent) => void;
  onElevate: () => void;
}

export const Titlebar: React.FC<TitlebarProps> = ({
  status,
  theme,
  lang,
  closeToTray,
  updateAvailable,
  onOpenSettings,
  onToggleTheme,
  onElevate,
}) => {
  const [maximised, setMaximised] = useState(false);
  const t = getT(lang);

  useEffect(() => {
    api.windowIsMaximised().then(setMaximised).catch(() => {});
  }, []);

  const handleToggleMax = async () => {
    await api.windowToggleMaximize();
    const m = await api.windowIsMaximised().catch(() => !maximised);
    setMaximised(m);
  };

  const stateLabel =
    status.state === 'connected'
      ? `${t.status.connected} · ${status.hopCount} ${t.chain.hopsCount(status.hopCount)}`
      : status.state === 'connecting'
        ? t.status.connecting
        : status.state === 'error'
          ? t.status.error
          : t.status.disconnected;

  return (
    <header className="titlebar" onDoubleClick={handleToggleMax}>
      <div className="titlebar-left">
        <div className="brand-mark" aria-hidden="true">
          √
        </div>
        <span className="brand-title">SqRT</span>
        <span className="brand-exponent">{t.brandSubtitle}</span>
        <span className={`status-badge ${status.state}`} role="status" aria-live="polite">
          <Icon
            name={
              status.state === 'connected'
                ? 'check'
                : status.state === 'error'
                  ? 'error'
                  : 'shield'
            }
            size={14}
          />
          {stateLabel}
        </span>
      </div>

      <div className="titlebar-right">
        {updateAvailable && onOpenSettings && (
          <button
            type="button"
            className="admin-pill"
            style={{
              background: 'var(--md-sys-color-primary-container)',
              color: 'var(--md-sys-color-on-primary-container)',
              borderColor: 'transparent',
            }}
            onClick={onOpenSettings}
          >
            <Icon name="arrowDown" size={14} />
            {lang === 'en' ? 'Update' : 'Обновление'}
          </button>
        )}

        {status.isElevated ? (
          <span
            className="admin-pill elevated"
            title={status.platform === 'linux' ? t.status.tunReadyTitleLinux : t.status.tunReadyTitle}
          >
            <Icon name="shield" size={14} />
            {t.status.tunReady}
          </span>
        ) : (
          <button
            type="button"
            className="admin-pill warn"
            onClick={onElevate}
            title={status.platform === 'linux' ? t.status.noAdminTitleLinux : t.status.noAdminTitle}
          >
            <Icon name="admin" size={14} />
            {t.status.noAdmin}
          </button>
        )}

        <button
          type="button"
          className="win-btn"
          onClick={(e) => onToggleTheme(e)}
          aria-label={theme === 'dark' ? t.status.lightTheme : t.status.darkTheme}
          title={theme === 'dark' ? t.status.lightTheme : t.status.darkTheme}
        >
          <Icon name={theme === 'dark' ? 'sun' : 'moon'} size={17} />
        </button>

        <button
          type="button"
          className="win-btn"
          onClick={() => api.windowMinimize()}
          aria-label={t.status.minimize}
          title={t.status.minimize}
        >
          <Icon name="minimize" size={17} />
        </button>

        <button
          type="button"
          className="win-btn"
          onClick={handleToggleMax}
          aria-label={maximised ? t.status.restore : t.status.maximize}
          title={maximised ? t.status.restore : t.status.maximize}
        >
          <Icon name={maximised ? 'restore' : 'maximize'} size={15} />
        </button>

        <button
          type="button"
          className="win-btn close"
          onClick={() => api.windowClose()}
          aria-label={closeToTray ? t.status.hideToTray : t.status.close}
          title={closeToTray ? t.status.hideToTray : t.status.close}
        >
          <Icon name="close" size={17} />
        </button>
      </div>
    </header>
  );
};
