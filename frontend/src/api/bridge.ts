import type {
  AppSettings,
  AppState,
  ChainPreset,
  ChainTestResult,
  ConnectionStatus,
  RoutingConfig,
  ServerNode,
  UpdateInfo,
} from '../types';

declare global {
  interface Window {
    go?: {
      main?: {
        App?: {
          GetState(): Promise<AppState>;
          GetStatus(): Promise<ConnectionStatus>;
          GetLogs(): Promise<string[]>;
          ClearLogs(): Promise<void>;
          PreviewConfigJSON(): Promise<string>;
          SaveSettings(s: AppSettings): Promise<AppState>;
          SaveRouting(r: RoutingConfig): Promise<AppState>;
          SetActiveChain(hopIDs: string[]): Promise<AppState>;
          AddSubscription(name: string, url: string): Promise<AppState>;
          RefreshSubscription(id: string): Promise<AppState>;
          RefreshAllSubscriptions(): Promise<AppState>;
          DeleteSubscription(id: string): Promise<AppState>;
          ImportLinks(rawText: string): Promise<number>;
          AddManualNode(node: ServerNode): Promise<AppState>;
          DeleteNode(id: string): Promise<AppState>;
          PingNode(id: string): Promise<number>;
          PingAllNodes(): Promise<AppState>;
          SavePreset(preset: ChainPreset): Promise<AppState>;
          ApplyPreset(id: string): Promise<AppState>;
          DeletePreset(id: string): Promise<AppState>;
          Connect(): Promise<void>;
          Disconnect(): Promise<void>;
          TestCurrentChain(): Promise<ChainTestResult>;
          RelaunchAsAdmin(): Promise<void>;
          RegenerateHWID(): Promise<AppState>;
          GetAppVersion(): Promise<string>;
          CheckForUpdates(): Promise<UpdateInfo>;
          InstallUpdate(assetURL: string, assetName: string): Promise<void>;
          QuitApp(): Promise<void>;
          WindowMinimize(): Promise<void>;
          WindowToggleMaximize(): Promise<void>;
          WindowIsMaximised(): Promise<boolean>;
          WindowClose(): Promise<void>;
        };
      };
    };
    runtime?: {
      EventsOn(eventName: string, callback: (...data: any[]) => void): () => void;
    };
  }
}

function getApp() {
  const app = window.go?.main?.App;
  if (!app) {
    throw new Error('Wails runtime не инициализирован');
  }
  return app;
}

export const api = {
  getState: () => getApp().GetState(),
  getStatus: () => getApp().GetStatus(),
  getLogs: () => getApp().GetLogs(),
  clearLogs: () => getApp().ClearLogs(),
  previewConfigJSON: () => getApp().PreviewConfigJSON(),
  saveSettings: (s: AppSettings) => getApp().SaveSettings(s),
  saveRouting: (r: RoutingConfig) => getApp().SaveRouting(r),
  setActiveChain: (hopIDs: string[]) => getApp().SetActiveChain(hopIDs),
  addSubscription: (name: string, url: string) => getApp().AddSubscription(name, url),
  refreshSubscription: (id: string) => getApp().RefreshSubscription(id),
  refreshAllSubscriptions: () => getApp().RefreshAllSubscriptions(),
  deleteSubscription: (id: string) => getApp().DeleteSubscription(id),
  importLinks: (rawText: string) => getApp().ImportLinks(rawText),
  addManualNode: (node: ServerNode) => getApp().AddManualNode(node),
  deleteNode: (id: string) => getApp().DeleteNode(id),
  pingNode: (id: string) => getApp().PingNode(id),
  pingAllNodes: () => getApp().PingAllNodes(),
  savePreset: (preset: ChainPreset) => getApp().SavePreset(preset),
  applyPreset: (id: string) => getApp().ApplyPreset(id),
  deletePreset: (id: string) => getApp().DeletePreset(id),
  connect: () => getApp().Connect(),
  disconnect: () => getApp().Disconnect(),
  testCurrentChain: () => getApp().TestCurrentChain(),
  relaunchAsAdmin: () => getApp().RelaunchAsAdmin(),
  regenerateHwid: () => getApp().RegenerateHWID(),
  getAppVersion: () => getApp().GetAppVersion(),
  checkForUpdates: () => getApp().CheckForUpdates(),
  installUpdate: (assetURL: string, assetName: string) =>
    getApp().InstallUpdate(assetURL, assetName),
  quitApp: () => getApp().QuitApp(),
  windowMinimize: () => getApp().WindowMinimize(),
  windowToggleMaximize: () => getApp().WindowToggleMaximize(),
  windowIsMaximised: () => getApp().WindowIsMaximised(),
  windowClose: () => getApp().WindowClose(),
  onEvent: (name: string, cb: (...args: any[]) => void): (() => void) => {
    if (window.runtime?.EventsOn) {
      return window.runtime.EventsOn(name, cb);
    }
    return () => {};
  },
};
