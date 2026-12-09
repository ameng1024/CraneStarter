import { api } from './http';
import type { AccountRole } from './types';

const BASE = '/api/v1';

export type ManagedUser = {
  id: string;
  username: string;
  nickname: string;
  email: string;
  avatar: string;
  role: AccountRole;
  age: number;
  disabled: boolean;
  last_login_at: string;
  last_login_ip: string;
  created_at: string;
  updated_at: string;
};

export type UserListResult = {
  page: number;
  page_size: number;
  total: number;
  system_count: number;
  normal_count: number;
  list: ManagedUser[];
};

export type UserSortField = 'created_at' | 'last_login_at' | 'username';

export type UserListParams = {
  page?: number;
  pageSize?: number;
  keyword?: string;
  role?: AccountRole;
  sort?: UserSortField;
  order?: 'asc' | 'desc';
};

export const listUsers = ({
  page = 1,
  pageSize = 10,
  keyword,
  role,
  sort,
  order,
}: UserListParams) =>
  api<UserListResult>(`${BASE}/users`, {
    method: 'GET',
    params: {
      page,
      page_size: pageSize,
      ...(keyword ? { keyword } : {}),
      ...(role ? { role } : {}),
      ...(sort ? { sort, order } : {}),
    },
  });

export type CreateUserPayload = {
  username: string;
  email: string;
  password: string;
  role: AccountRole;
};

export const createUser = (payload: CreateUserPayload) =>
  api<ManagedUser>(`${BASE}/users`, {
    method: 'POST',
    data: payload,
  });

export type UpdateUserPayload = {
  username?: string;
  email?: string;
  role?: AccountRole;
};

export const updateUser = (id: string, payload: UpdateUserPayload) =>
  api<ManagedUser>(`${BASE}/users/${id}`, {
    method: 'PUT',
    data: payload,
  });

export const deleteUser = (id: string) =>
  api<null>(`${BASE}/users/${id}`, {
    method: 'DELETE',
  });

/** 管理员重置密码：重置后该用户所有登录态立即失效 */
export const resetUserPassword = (id: string, password: string) =>
  api<null>(`${BASE}/users/${id}/password`, {
    method: 'POST',
    data: { password },
  });

/** 启用 / 禁用账号；禁用会让该用户已登录的设备立刻掉线 */
export const setUserStatus = (id: string, disabled: boolean) =>
  api<null>(`${BASE}/users/${id}/status`, {
    method: 'PATCH',
    data: { disabled },
  });

/** 强制下线：该用户所有设备上的登录态立即失效 */
export const logoutUserEverywhere = (id: string) =>
  api<null>(`${BASE}/users/${id}/logout-all`, {
    method: 'POST',
  });
