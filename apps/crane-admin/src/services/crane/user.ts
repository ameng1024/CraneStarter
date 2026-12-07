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
  last_login_at: string;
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

export type UserListParams = {
  page?: number;
  pageSize?: number;
  keyword?: string;
};

export const listUsers = ({ page = 1, pageSize = 10, keyword }: UserListParams) =>
  api<UserListResult>(`${BASE}/users`, {
    method: 'GET',
    params: {
      page,
      page_size: pageSize,
      ...(keyword ? { keyword } : {}),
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
