import { api } from './http';

/**
 * 在线状态 API。对应后端 internal/presence/handler.go，
 * 后台地址挂在 /api/v1/presence/admin 下（浏览器侧再多 /admin 前缀，由代理改写）。
 */
const BASE = '/api/v1/presence/admin';

export type PresencePlatform =
  | 'ios'
  | 'android'
  | 'web'
  | 'harmony'
  | 'macos'
  | 'windows';

export type PresenceSession = {
  user_id: string;
  device_id: string;
  platform: PresencePlatform;
  app_version?: string;
  os_version?: string;
  channel?: string;
  ip?: string;
  last_seen_at: string;
  expire_at: string;
};

export type OnlineListResult = {
  items: PresenceSession[];
  total: number;
  page: number;
  page_size: number;
  truncated: boolean;
  generated_at: string;
};

export type PresenceVersionCount = {
  platform: PresencePlatform;
  version: string;
  count: number;
};

export type PresenceStats = {
  versions_truncated?: boolean;
  total: number;
  by_platform: Record<string, number>;
  by_version: PresenceVersionCount[];
  generated_at: string;
};

export type PresenceHistoryPoint = {
  at: string;
  total: number;
  by_platform: Record<string, number>;
};

export type PresenceHistory = {
  points: PresenceHistoryPoint[];
  hours: number;
  interval_seconds: number;
  generated_at: string;
};

export type OnlineCount = {
  total: number;
  by_platform: Record<string, number>;
};

export type OnlineListParams = {
  platform?: PresencePlatform;
  app_version?: string;
  user_id?: string;
  keyword?: string;
  page?: number;
  pageSize?: number;
};

export const listOnline = ({
  platform,
  app_version,
  user_id,
  keyword,
  page = 1,
  pageSize = 20,
}: OnlineListParams) =>
  api<OnlineListResult>(`${BASE}/online`, {
    method: 'GET',
    params: {
      platform: platform || undefined,
      app_version: app_version?.trim() || undefined,
      user_id: user_id?.trim() || undefined,
      keyword: keyword?.trim() || undefined,
      page,
      page_size: pageSize,
    },
  });

export const getPresenceStats = () =>
  api<PresenceStats>(`${BASE}/stats`, { method: 'GET' });

export const getPresenceHistory = (hours = 24) =>
  api<PresenceHistory>(`${BASE}/history`, { method: 'GET', params: { hours } });

export const getOnlineCount = () =>
  api<OnlineCount>(`${BASE}/count`, { method: 'GET' });

export const kickDevice = (userId: string, deviceId: string) =>
  api<{ user_id: string; device_id: string; kicked: boolean }>(
    `${BASE}/users/${encodeURIComponent(userId)}/devices/${encodeURIComponent(deviceId)}`,
    { method: 'DELETE' },
  );

export const cleanupPresence = () =>
  api<{ removed: number }>(`${BASE}/cleanup`, { method: 'POST' });
