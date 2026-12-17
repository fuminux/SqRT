export interface ServerNode {
  id: string;
  subscriptionId?: string;
  name: string;
  protocol: 'vless' | 'vmess' | 'trojan' | 'shadowsocks' | 'socks' | 'http' | string;
  address: string;
  port: number;
  rawUri?: string;
  latencyMs: number;
  lastTestedAt?: string;

  uuid?: string;
  password?: string;
  method?: string;
  encryption?: string;
  flow?: string;
  alterId?: number;
  username?: string;

  network?: string;
  host?: string;
  path?: string;
  serviceName?: string;
  mode?: string;
  headerType?: string;

  security?: string;
  sni?: string;
  fingerprint?: string;
  alpn?: string;
  allowInsecure?: boolean;
  publicKey?: string;
  shortId?: string;
  spiderX?: string;
}

export interface Subscription {
  id: string;
  name: string;
  url: string;
  enabled: boolean;
  autoUpdateMin: number;
  nodeCount: number;
  uploadBytes?: number;
  downloadBytes?: number;
  totalBytes?: number;
  expireUnix?: number;
  lastUpdated?: string;
  lastError?: string;
}

export interface RoutingConfig {
  mode: 'rules' | 'global' | 'direct';
  bypassLan: boolean;
  bypassRu: boolean;
  blockAds: boolean;
  customBypassDomains: string[];
  customBypassIps: string[];
  customProxyDomains: string[];
  customBlockDomains: string[];
  remoteDns: string;
  directDns: string;
}

export interface ChainPreset {
  id: string;
  name: string;
  description?: string;
  hopIds: string[];
  tunnelMode: 'tun' | 'systemproxy' | 'mixed';
  routing: RoutingConfig;
  updatedAt?: string;
}

export type ColorThemeId = 'ocean' | 'amber' | 'radiation' | 'winter' | 'sakura' | 'bloody';
export type LangCode = 'ru' | 'en';

export interface UpdateInfo {
  available: boolean;
  currentVersion: string;
  latestVersion: string;
  releaseUrl: string;
  assetName?: string;
  assetUrl?: string;
  assetSize?: number;
  notes?: string;
}

export interface AppSettings {
  language: LangCode;
  theme: 'dark' | 'light';
  colorTheme: ColorThemeId;
  disableParticles: boolean;
  tunnelMode: 'tun' | 'systemproxy' | 'mixed';
  socksPort: number;
  httpPort: number;
  tunName: string;
  tunMtu: number;
  enableIpv6: boolean;
  logLevel: string;
  autoConnect: boolean;
  activePresetId?: string;
  sendHwid: boolean;
  deviceHwid: string;
  subUserAgent: string;
  closeBehavior: 'tray' | 'exit' | string;
}

export interface AppState {
  settings: AppSettings;
  subscriptions: Subscription[];
  nodes: ServerNode[];
  activeChain: string[];
  routing: RoutingConfig;
  presets: ChainPreset[];
}

export interface ConnectionStatus {
  state: 'disconnected' | 'connecting' | 'connected' | 'error';
  error?: string;
  platform?: 'windows' | 'linux' | string;
  isElevated: boolean;
  tunnelMode: string;
  routingMode: string;
  hopCount: number;
  hopNames: string[];
  connectedAt?: number;
  uplinkBytes: number;
  downlinkBytes: number;
  uplinkBps: number;
  downlinkBps: number;
  xrayVersion: string;
}

export interface ChainTestResult {
  success: boolean;
  latencyMs: number;
  exitIp?: string;
  country?: string;
  error?: string;
}
