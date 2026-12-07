import { api } from './http';

export type AppPlatform = 'ios' | 'android' | 'harmonyos';

export type AppVersionPolicy = {
  id: string;
  platform: AppPlatform;
  min_version: string;
  latest_version: string;
  download_url: string;
  release_note: string;
  enabled: boolean;
  updated_at: string;
};

export type AppVersionPolicyList = {
  list: AppVersionPolicy[];
};

export type AppVersionPolicyPayload = {
  min_version: string;
  latest_version?: string;
  download_url?: string;
  release_note?: string;
  enabled: boolean;
};

export type AppUpdateCheck = {
  platform: AppPlatform;
  current_version: string;
  configured: boolean;
  enabled: boolean;
  force_update: boolean;
  has_update: boolean;
  min_version: string;
  latest_version: string;
  download_url: string;
  release_note: string;
};

export const listAppVersionPolicies = () =>
  api<AppVersionPolicyList>('/api/v1/system/app-versions', { method: 'GET' });

export const updateAppVersionPolicy = (
  platform: AppPlatform,
  payload: AppVersionPolicyPayload,
) =>
  api<AppVersionPolicy>(`/api/v1/system/app-versions/${platform}`, {
    method: 'PUT',
    data: payload,
  });

export const checkAppVersion = (platform: AppPlatform, version: string) =>
  api<AppUpdateCheck>('/api/v1/app/version/check', {
    method: 'GET',
    params: { platform, version },
  });
