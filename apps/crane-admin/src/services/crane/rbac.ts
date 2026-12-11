import { api } from './http';

/** 角色权限 API，对应后端 /api/v1/system/roles 与 /system/permissions */
const BASE = '/api/v1/system';

export type Role = {
  id: string;
  code: string;
  name: string;
  description: string;
  is_system: boolean;
  member_count: number;
  permissions: string[];
  created_at: string;
  updated_at: string;
};

export type PermissionItem = {
  code: string;
  name: string;
};

export type PermissionGroup = {
  key: string;
  name: string;
  permissions: PermissionItem[];
};

export type RoleListResult = {
  total: number;
  list: Role[];
};

export type PermissionCatalog = {
  groups: PermissionGroup[];
  roles: Role[];
};

export type MyPermissions = {
  role: string;
  role_name: string;
  is_super: boolean;
  permissions: string[];
};

export type CreateRolePayload = {
  code: string;
  name: string;
  description?: string;
  permissions?: string[];
};

export type UpdateRolePayload = {
  name?: string;
  description?: string;
};

export const listRoles = () => api<RoleListResult>(`${BASE}/roles`);

export const getPermissionCatalog = () =>
  api<PermissionCatalog>(`${BASE}/permissions`);

export const createRole = (payload: CreateRolePayload) =>
  api<Role>(`${BASE}/roles`, { method: 'POST', data: payload });

export const updateRole = (id: string, payload: UpdateRolePayload) =>
  api<Role>(`${BASE}/roles/${id}`, { method: 'PUT', data: payload });

export const deleteRole = (id: string) =>
  api<null>(`${BASE}/roles/${id}`, { method: 'DELETE' });

export const setRolePermissions = (id: string, permissions: string[]) =>
  api<Role>(`${BASE}/roles/${id}/permissions`, {
    method: 'PUT',
    data: { permissions },
  });

export const getMyPermissions = () =>
  api<MyPermissions>(`${BASE}/me/permissions`);
