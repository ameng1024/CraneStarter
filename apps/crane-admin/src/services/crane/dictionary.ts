import { api } from './http';

/** 数据字典 API，对应后端 /api/v1/system/dicts 与公开的 /api/v1/dicts/:code */
const BASE = '/api/v1/system';

export type DictType = {
  id: string;
  code: string;
  name: string;
  remark: string;
  is_system: boolean;
  item_count: number;
  created_at: string;
  updated_at: string;
};

export type DictItem = {
  id: string;
  dict_code: string;
  label: string;
  value: string;
  sort: number;
  status: 'enabled' | 'disabled';
  color: string;
  remark: string;
  created_at: string;
  updated_at: string;
};

export type CreateDictTypePayload = {
  code: string;
  name: string;
  remark?: string;
};

export type UpdateDictTypePayload = {
  name?: string;
  remark?: string;
};

export type DictItemPayload = {
  label: string;
  value: string;
  sort?: number;
  status?: 'enabled' | 'disabled';
  color?: string;
  remark?: string;
};

export const listDictTypes = (keyword?: string) =>
  api<{ list: DictType[] }>(`${BASE}/dicts`, { params: { keyword } });

export const createDictType = (payload: CreateDictTypePayload) =>
  api<DictType>(`${BASE}/dicts`, { method: 'POST', data: payload });

export const updateDictType = (id: string, payload: UpdateDictTypePayload) =>
  api<DictType>(`${BASE}/dicts/${id}`, { method: 'PUT', data: payload });

export const deleteDictType = (id: string) =>
  api<null>(`${BASE}/dicts/${id}`, { method: 'DELETE' });

export const listDictItems = (code: string, params?: { keyword?: string; status?: string }) =>
  api<{ code: string; name: string; list: DictItem[] }>(
    `${BASE}/dicts/${code}/items`,
    { params },
  );

export const createDictItem = (code: string, payload: DictItemPayload) =>
  api<DictItem>(`${BASE}/dicts/${code}/items`, {
    method: 'POST',
    data: payload,
  });

export const updateDictItem = (id: string, payload: Partial<DictItemPayload>) =>
  api<DictItem>(`${BASE}/dict-items/${id}`, { method: 'PUT', data: payload });

export const deleteDictItem = (id: string) =>
  api<null>(`${BASE}/dict-items/${id}`, { method: 'DELETE' });
