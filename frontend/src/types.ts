export type DownloadStatus =
  | "queued"
  | "downloading"
  | "paused"
  | "completed"
  | "error";

export type FilterKey = "all" | "downloading" | "paused" | "completed";
export type ThemeMode = "light" | "dark";

export interface ChunkState {
  index: number;
  start: number;
  end: number;
  downloaded: number;
}

export interface RequestHeaders {
  referer?: string;
  cookie?: string;
  userAgent?: string;
}

export interface MediaFormat {
  id: string;
  label: string;
  ext: string;
  resolution?: string;
  size?: number;
  isAudioOnly?: boolean;
}

export interface ProbeResult {
  url: string;
  finalUrl: string;
  filename: string;
  totalSize: number;
  acceptRanges: boolean;
  contentType: string;
  isMedia?: boolean;
  extractor?: string;
  formats?: MediaFormat[];
}

export interface DownloadItem {
  id: string;
  url: string;
  finalUrl?: string;
  filename: string;
  saveDir: string;
  filePath: string;
  totalSize: number;
  downloaded: number;
  speed: number;
  status: DownloadStatus;
  error?: string;
  acceptRanges: boolean;
  connections: number;
  isMedia?: boolean;
  formatId?: string;
  formatLabel?: string;
  headers?: RequestHeaders;
  chunks?: ChunkState[];
  createdAt?: string;
  updatedAt?: string;
}

export interface AppConfig {
  defaultSaveDir: string;
  maxConcurrent: number;
  connectionsPerFile: number;
  bridgePort: number;
  minimizeToTray: boolean;
  runOnStartup: boolean;
}

export interface IncomingDownload {
  url: string;
  filename?: string;
  saveDir?: string;
  referer?: string;
  cookie?: string;
  userAgent?: string;
  autoStart: boolean;
  fromBrowser: boolean;
  isMedia?: boolean;
  formatId?: string;
  formatLabel?: string;
}

export interface BridgeNewDownloadPayload {
  request?: Partial<IncomingDownload>;
  probe?: ProbeResult | null;
  compact?: boolean;
}

export interface WailsApp {
  GetConfig(): Promise<AppConfig>;
  SaveConfig(cfg: AppConfig): Promise<void>;
  ListDownloads(): Promise<DownloadItem[]>;
  ProbeURL(rawURL: string, headers: RequestHeaders): Promise<ProbeResult>;
  AddDownload(req: IncomingDownload): Promise<DownloadItem>;
  StartOrResume(id: string): Promise<void>;
  Pause(id: string): Promise<void>;
  PauseAll(): Promise<void>;
  Delete(id: string, deleteFile: boolean): Promise<void>;
  SelectSaveDir(): Promise<string>;
  OpenFolder(filePath: string): Promise<void>;
  UseBrowser(rawURL: string): Promise<void>;
  FinishCompactDialog?(showMain: boolean): Promise<void>;
}

export interface WailsRuntime {
  EventsOn<T = unknown>(eventName: string, callback: (data: T) => void): (() => void) | void;
  EventsOff?(eventName: string, ...additionalEventNames: string[]): void;
}

declare global {
  interface Window {
    go?: {
      app?: { App?: WailsApp };
      main?: { App?: WailsApp };
    };
    runtime?: WailsRuntime;
  }
}
