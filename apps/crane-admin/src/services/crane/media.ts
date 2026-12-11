import { api } from './http';

/** 媒体素材库 API，对应后端 /api/v1/system/media */
const BASE = '/api/v1/system';

export type MediaAsset = {
  id: string;
  name: string;
  url: string;
  key: string;
  mime: string;
  size: number;
  kind: 'image' | 'video' | 'file';
  scope: string;
  uploader_id: string;
  uploader_name: string;
  created_at: string;
};

export type MediaStats = {
  total: number;
  today: number;
  total_size: number;
  by_kind: Record<string, number>;
};

export type MediaListParams = {
  page?: number;
  pageSize?: number;
  kind?: 'image' | 'video' | 'file';
  scope?: string;
  keyword?: string;
};

export type MediaListResult = {
  page: number;
  page_size: number;
  total: number;
  stats: MediaStats;
  list: MediaAsset[];
};

export const listMedia = ({
  page,
  pageSize,
  kind,
  scope,
  keyword,
}: MediaListParams) =>
  api<MediaListResult>(`${BASE}/media`, {
    params: { page, page_size: pageSize, kind, scope, keyword },
  });

export const deleteMedia = (id: string) =>
  api<null>(`${BASE}/media/${id}`, { method: 'DELETE' });
